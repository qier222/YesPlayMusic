package player

import (
	"testing"
	"unsafe"
)

func TestCaptureMixesTheFirstTwoChannels(t *testing.T) {
	floats := []float32{0.5, 0.25, 9, -1, 0, 9}
	c := capture{}
	if err := c.use(&waveFormat{Tag: formatExtensible, Channels: 3, Rate: 48000, Bits: 32, SubTag: formatIEEEFloat}); err != nil {
		t.Fatal(err)
	}
	if got := c.mix(unsafe.Pointer(&floats[0]), 2); got[0] != 0.375 || got[1] != -0.5 {
		t.Errorf("floats mix to %v", got)
	}
	if got := c.mix(nil, 2); got[0] != 0 || got[1] != 0 {
		t.Errorf("silence mixes to %v", got)
	}
	ints := []int16{-1 << 15, 1 << 14}
	if err := c.use(&waveFormat{Tag: formatPCM, Channels: 1, Rate: 44100, Bits: 16}); err != nil {
		t.Fatal(err)
	}
	if got := c.mix(unsafe.Pointer(&ints[0]), 2); got[0] != -1 || got[1] != 0.5 {
		t.Errorf("integers mix to %v", got)
	}
	if c.use(&waveFormat{Tag: formatPCM, Channels: 2, Bits: 24}) == nil {
		t.Error("took a format it cannot read")
	}
}

// Nothing is played: it only opens and closes the recording, over and over.
func TestLoopbackOpensAndCloses(t *testing.T) {
	p := &Player{}
	p.listenIn(nil)
	for range 5 {
		e := p.meter.open()
		e.hear()
		if e.(*loopback).stream == nil {
			e.close()
			t.Skip("no speakers here")
		}
		if _, err := e.(*loopback).stream.read(e.(*loopback).push); err != nil {
			t.Error(err)
		}
		e.close()
	}
}
