package player

import (
	"errors"
	"runtime"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// listenIn has the meter capture what the speakers play: the libmpv beside the
// app lacks the filters to measure with. Other apps are heard as well.
func (p *Player) listenIn(*mpv) {
	p.meter.mu.Lock()
	p.meter.open = func() ear { return openLoopback(&p.meter) }
	p.meter.mu.Unlock()
}

// loopbackRetry is how long it waits to open the speakers again after they
// went away.
const loopbackRetry = 300 * time.Millisecond

// loopback hears the speakers through WASAPI.
type loopback struct {
	meter  *meter
	stream *capture // nil while there are no speakers
	tried  time.Time
	pcm    [window]float32 // the latest, oldest first, before the gain
	com    bool
}

// openLoopback must be called by the goroutine that hears and closes: COM is
// set up for its thread.
func openLoopback(m *meter) *loopback {
	runtime.LockOSThread()
	return &loopback{meter: m, com: windows.CoInitializeEx(0, windows.COINIT_MULTITHREADED) == nil}
}

func (l *loopback) close() {
	l.stream.close()
	if l.com {
		windows.CoUninitialize()
	}
	runtime.UnlockOSThread()
}

func (l *loopback) hear() (Levels, bool) {
	if l.stream == nil {
		if time.Since(l.tried) < loopbackRetry {
			return Levels{}, false
		}
		l.tried = time.Now()
		stream, err := openCapture()
		if err != nil {
			stream.close()
			return Levels{}, false
		}
		l.stream = stream
	}
	heard, err := l.stream.read(l.push)
	if err != nil {
		l.stream.close()
		l.stream = nil
		return Levels{}, false
	}
	if !heard {
		return Levels{}, false
	}
	loud := l.pcm
	l.meter.amplify(&loud)
	return bandsOf(&loud, l.stream.rate), true
}

func (l *loopback) blocks() bool { return false }
func (l *loopback) clear()       { l.pcm = [window]float32{} }

func (l *loopback) push(samples []float32) {
	samples = samples[max(len(samples)-window, 0):]
	copy(l.pcm[:], l.pcm[len(samples):])
	copy(l.pcm[window-len(samples):], samples)
}

var (
	classDeviceEnumerator = windows.GUID{Data1: 0xbcde0395, Data2: 0xe52f, Data3: 0x467c, Data4: [8]byte{0x8e, 0x3d, 0xc4, 0x57, 0x92, 0x91, 0x69, 0x2e}}
	iidDeviceEnumerator   = windows.GUID{Data1: 0xa95664d2, Data2: 0x9614, Data3: 0x4f35, Data4: [8]byte{0xa7, 0x46, 0xde, 0x8d, 0xb6, 0x36, 0x17, 0xe6}}
	iidAudioClient        = windows.GUID{Data1: 0x1cb9ad4c, Data2: 0xdbfa, Data3: 0x4c32, Data4: [8]byte{0xb1, 0x78, 0xc2, 0xf5, 0x68, 0xa7, 0x03, 0xb2}}
	iidAudioCaptureClient = windows.GUID{Data1: 0xc8adbd64, Data2: 0xe71e, Data3: 0x48a0, Data4: [8]byte{0xa4, 0xde, 0x18, 0x5c, 0x39, 0x5c, 0xd3, 0x17}}

	coCreateInstance = windows.NewLazySystemDLL("ole32.dll").NewProc("CoCreateInstance")
)

const (
	classContextAll = 0x17

	// Places in the tables of methods of the interfaces.
	comRelease               = 2
	enumDefaultAudioEndpoint = 4
	deviceActivate           = 3
	clientInitialize         = 3
	clientMixFormat          = 8
	clientStart              = 10
	clientStop               = 11
	clientService            = 14
	captureBuffer            = 3
	captureReleaseBuffer     = 4
	captureNextPacketSize    = 5

	streamLoopback  = 0x20000
	bufferSilent    = 2
	captureDuration = 2_000_000 // 200 ms, in units of 100 ns

	formatPCM        = 1
	formatIEEEFloat  = 3
	formatExtensible = 0xfffe
)

// comObject is a COM interface; nil is none.
type comObject struct{ methods *[16]uintptr }

// call runs a method. The directive keeps in place what args point to.
//
//go:uintptrescapes
func (o *comObject) call(method int, args ...uintptr) error {
	hr, _, _ := syscall.SyscallN(o.methods[method], append([]uintptr{uintptr(unsafe.Pointer(o))}, args...)...)
	if int32(hr) < 0 {
		return syscall.Errno(hr)
	}
	return nil
}

func (o *comObject) release() {
	if o != nil {
		_ = o.call(comRelease)
	}
}

// waveFormat is WAVEFORMATEXTENSIBLE, whose fields lie packed in C just as they
// do here. Those after Extra are there only in an extensible one.
type waveFormat struct {
	Tag, Channels       uint16
	Rate, BytesPerSec   uint32
	BlockAlign, Bits    uint16
	Extra, ValidBits    uint16
	ChannelMask, SubTag uint32
}

// capture is a running recording of what the default output device plays.
type capture struct {
	client, packets *comObject
	channels, bits  int
	float           bool
	rate            float64
	mono            []float32
}

// openCapture starts one. What it returns must be closed even with an error.
func openCapture() (*capture, error) {
	c := &capture{}
	var enumerator, device *comObject
	hr, _, _ := coCreateInstance.Call(uintptr(unsafe.Pointer(&classDeviceEnumerator)), 0, classContextAll,
		uintptr(unsafe.Pointer(&iidDeviceEnumerator)), uintptr(unsafe.Pointer(&enumerator)))
	if int32(hr) < 0 {
		return c, syscall.Errno(hr)
	}
	defer enumerator.release()
	// The one that plays (0) by default for all but calls (0).
	if err := enumerator.call(enumDefaultAudioEndpoint, 0, 0, uintptr(unsafe.Pointer(&device))); err != nil {
		return c, err
	}
	defer device.release()
	if err := device.call(deviceActivate, uintptr(unsafe.Pointer(&iidAudioClient)), classContextAll, 0,
		uintptr(unsafe.Pointer(&c.client))); err != nil {
		return c, err
	}
	var format *waveFormat
	if err := c.client.call(clientMixFormat, uintptr(unsafe.Pointer(&format))); err != nil {
		return c, err
	}
	defer windows.CoTaskMemFree(unsafe.Pointer(format))
	if err := c.use(format); err != nil {
		return c, err
	}
	duration := []uintptr{captureDuration, 0}
	if unsafe.Sizeof(uintptr(0)) == 4 {
		duration = []uintptr{captureDuration, 0, 0, 0}
	}
	args := append([]uintptr{0, streamLoopback}, duration...)
	if err := c.client.call(clientInitialize, append(args, uintptr(unsafe.Pointer(format)), 0)...); err != nil {
		return c, err
	}
	if err := c.client.call(clientService, uintptr(unsafe.Pointer(&iidAudioCaptureClient)),
		uintptr(unsafe.Pointer(&c.packets))); err != nil {
		return c, err
	}
	return c, c.client.call(clientStart)
}

func (c *capture) use(f *waveFormat) error {
	tag := uint32(f.Tag)
	if tag == formatExtensible {
		tag = f.SubTag
	}
	c.float, c.channels, c.bits, c.rate = tag == formatIEEEFloat, int(f.Channels), int(f.Bits), float64(f.Rate)
	known := c.float && c.bits == 32 || tag == formatPCM && (c.bits == 16 || c.bits == 32)
	if !known || c.channels == 0 {
		return errors.New("player: unknown format of the speakers")
	}
	return nil
}

func (c *capture) close() {
	if c == nil {
		return
	}
	if c.packets != nil {
		_ = c.client.call(clientStop)
	}
	c.packets.release()
	c.client.release()
}

// read hands on what was recorded since, and tells whether that was anything.
func (c *capture) read(push func([]float32)) (bool, error) {
	for heard := false; ; heard = true {
		var frames, flags uint32
		if err := c.packets.call(captureNextPacketSize, uintptr(unsafe.Pointer(&frames))); err != nil {
			return heard, err
		}
		if frames == 0 {
			return heard, nil
		}
		var data unsafe.Pointer
		if err := c.packets.call(captureBuffer, uintptr(unsafe.Pointer(&data)), uintptr(unsafe.Pointer(&frames)),
			uintptr(unsafe.Pointer(&flags)), 0, 0); err != nil {
			return heard, err
		}
		if flags&bufferSilent != 0 {
			data = nil
		}
		push(c.mix(data, int(frames)))
		if err := c.packets.call(captureReleaseBuffer, uintptr(frames)); err != nil {
			return heard, err
		}
	}
}

// mix makes one channel of the first two. Without data it is silence.
func (c *capture) mix(data unsafe.Pointer, frames int) []float32 {
	if cap(c.mono) < frames {
		c.mono = make([]float32, frames)
	}
	mono := c.mono[:frames]
	clear(mono)
	if data == nil {
		return mono
	}
	mixed := min(c.channels, 2)
	for i := range mono {
		for ch := range mixed {
			at := unsafe.Add(data, (i*c.channels+ch)*c.bits/8)
			switch {
			case c.float:
				mono[i] += *(*float32)(at)
			case c.bits == 16:
				mono[i] += float32(*(*int16)(at)) / (1 << 15)
			default:
				mono[i] += float32(*(*int32)(at)) / (1 << 31)
			}
		}
		mono[i] /= float32(mixed)
	}
	return mono
}
