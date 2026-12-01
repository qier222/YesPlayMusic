// Audio tap for the spectrum visualizer.
//
// libmpv has no PCM callback, and the trimmed ffmpeg bundled on macOS and
// Windows only has the equalizer filter, so the samples are taken from the
// system audio path instead. Each platform writes mono samples into one ring
// buffer; the Flutter bars (FFI) and the Dynamic Island (dlsym) read the
// newest samples with ypm_tap_read(), or (the usual way) ask for the six
// analyzed bands with ypm_tap_bands(): the analysis runs once per frame here
// however many bars ask, so every bar shows the same wave.
//
// macOS: mpv's coreaudio output is an AudioUnit. We rebind the
//   AudioOutputUnitStart import inside Mpv.framework (the same pointer rewrite
//   fishhook does), and when mpv starts its unit we attach a render notify that
//   copies each rendered buffer. That is exactly what is being played: no
//   extra latency, no permission prompt, nothing runs while paused (mpv stops
//   the unit).
// Windows: WASAPI loopback capture of the default output device, running only
//   while the app plays (ypm_tap_active). Official API and no permission, but
//   it hears the whole device mix, so other apps' sound is included.
// Linux: not here. The system ffmpeg is complete, so the app measures the
//   bands with an mpv lavfi filter instead (lib/music/live_spectrum.dart).

#include <stdint.h>
#include <string.h>

#include "spectrum.h"

#if defined(_WIN32)
#define YPM_EXPORT __declspec(dllexport)
#else
#define YPM_EXPORT __attribute__((visibility("default")))
#endif

#if defined(__APPLE__)
#include <TargetConditionals.h>
#endif

#if (defined(__APPLE__) && !TARGET_OS_IPHONE) || defined(_WIN32)
#include <stdatomic.h>

// ───── Ring buffer (one producer: the capture callback/thread) ─────

#define RING 8192 // power of two

static float ring[RING];
static _Atomic uint64_t written;       // total mono frames ever written
static _Atomic uint64_t floor_written; // samples before this belong to an older track
static _Atomic uint64_t rate_bits;     // sample rate (double bits)
static _Atomic uint32_t gain_bits = 0x3f800000u; // read gain (float bits), 1.0

static void set_rate(double r) {
  uint64_t b;
  memcpy(&b, &r, sizeof b);
  atomic_store(&rate_bits, b);
}

/// Mixes the first two channels of `frames` frames to mono and appends them.
/// `chans` is the data per channel (planar) or a single interleaved buffer.
static void push(const void *const *chans, int planar, uint32_t ch, int is_float,
                 uint32_t bits, uint32_t frames) {
  if (ch == 0 || frames == 0) return;
  if (!(is_float && bits == 32) && !(!is_float && (bits == 16 || bits == 32)))
    return;
  // Only mix the first two channels: the visualizer doesn't need surround.
  const uint32_t mix = ch < 2 ? ch : 2;
  for (uint32_t c = 0; c < (planar ? mix : 1); c++)
    if (!chans[c]) return;
  uint64_t w = atomic_load_explicit(&written, memory_order_relaxed);
  for (uint32_t i = 0; i < frames; i++) {
    float sum = 0;
    for (uint32_t c = 0; c < mix; c++) {
      const void *data = planar ? chans[c] : chans[0];
      const uint32_t idx = planar ? i : i * ch + c;
      if (is_float)
        sum += ((const float *)data)[idx];
      else if (bits == 16)
        sum += ((const int16_t *)data)[idx] / 32768.0f;
      else
        sum += ((const int32_t *)data)[idx] / 2147483648.0f;
    }
    ring[(w + i) & (RING - 1)] = sum / (float)mix;
  }
  atomic_store_explicit(&written, w + frames, memory_order_release);
}

#if defined(_WIN32)
/// Appends `frames` frames of silence (WASAPI marks silent packets).
static void push_silence(uint32_t frames) {
  uint64_t w = atomic_load_explicit(&written, memory_order_relaxed);
  for (uint32_t i = 0; i < frames; i++) ring[(w + i) & (RING - 1)] = 0;
  atomic_store_explicit(&written, w + frames, memory_order_release);
}
#endif

/// Gain applied to what ypm_tap_read returns. The tap sits after mpv's
/// software volume; the app sets this to undo the volume slider so the bars
/// don't shrink with it.
YPM_EXPORT void ypm_tap_set_gain(double gain) {
  float g = (float)gain;
  uint32_t b;
  memcpy(&b, &g, sizeof b);
  atomic_store(&gain_bits, b);
}

/// Copies the newest [n] mono samples (oldest first) into [out]; returns the
/// total frames written so far, so the caller can tell whether audio is flowing.
YPM_EXPORT int64_t ypm_tap_read(float *out, int32_t n) {
  if (n > RING) n = RING;
  const uint64_t w = atomic_load_explicit(&written, memory_order_acquire);
  const uint64_t fl = atomic_load_explicit(&floor_written, memory_order_acquire);
  const uint64_t avail = w > fl ? w - fl : 0;
  const uint32_t gb = atomic_load(&gain_bits);
  float g;
  memcpy(&g, &gb, sizeof g);
  for (int32_t i = 0; i < n; i++) {
    // Sample i is the (n - i)th newest; before that many were written it's silence.
    const uint64_t back = (uint64_t)(n - i);
    out[i] = avail >= back ? ring[(w - back) & (RING - 1)] * g : 0;
  }
  return (int64_t)w;
}

/// Sample rate of the audio in the ring (0 before anything played).
YPM_EXPORT double ypm_tap_rate(void) {
  const uint64_t b = atomic_load(&rate_bits);
  double r;
  memcpy(&r, &b, sizeof r);
  return r;
}

// ───── Shared band analysis ─────
//
// Every consumer (the island, the bars in the Flutter window, Dart on
// Windows) calls ypm_tap_bands() once per frame. Calls within kSameFrame of
// the last analysis reuse it, so the FFT runs once per frame and every bar
// shows the same wave.

#if defined(_WIN32)
#ifndef COBJMACROS
#define COBJMACROS // before windows.h: the WASAPI code below uses the C macros
#endif
#include <windows.h>
static double now_seconds(void) {
  static LARGE_INTEGER freq;
  LARGE_INTEGER t;
  if (!freq.QuadPart) QueryPerformanceFrequency(&freq);
  QueryPerformanceCounter(&t);
  return (double)t.QuadPart / (double)freq.QuadPart;
}
#else
#include <time.h>
static double now_seconds(void) {
  return (double)clock_gettime_nsec_np(CLOCK_UPTIME_RAW) / 1e9;
}
#endif

static const double kSameFrame = 0.004; // s; a 240 Hz frame is 4.2 ms
static const double kStale = 0.15;      // s without new audio → let the bars fall

static ypm_spectrum spec;
static float pcm[YPM_WINDOW];
static atomic_flag spec_lock = ATOMIC_FLAG_INIT;
static double last_frame = -1;    // time of the last analysis
static double last_audio = -1;    // when new samples last arrived
static uint64_t last_written = 0; // `written` at the last analysis
static _Atomic uint32_t reset_gen, seen_gen;
static _Atomic int32_t held;

/// Discards buffered samples from the previous track without mutating the ring
/// (lock-free with the audio callback) and zeroes the band analysis.
/// Subsequent reads return silence until new samples are written.
YPM_EXPORT void ypm_tap_clear(void) {
  const uint64_t w = atomic_load_explicit(&written, memory_order_acquire);
  atomic_store_explicit(&floor_written, w, memory_order_release);
  atomic_fetch_add(&reset_gen, 1);
}

/// While on, ypm_tap_bands() reports zeros (a track is stopping or opening:
/// late buffers of the old track must not show). Turning it off clears again.
YPM_EXPORT void ypm_tap_hold(int32_t on) {
  ypm_tap_clear();
  atomic_store(&held, on ? 1 : 0);
}

/// Writes the six bar targets (0–1) for this frame to [out]. Returns 0 when
/// no audio has ever flowed (the caller falls back to its own motion), else 1.
YPM_EXPORT int32_t ypm_tap_bands(double *out) {
  const uint64_t w = atomic_load_explicit(&written, memory_order_acquire);
  if (w == 0) {
    memset(out, 0, sizeof(double) * YPM_BANDS);
    return 0;
  }
  // One analysis at a time; a concurrent caller just reuses the last output.
  if (atomic_flag_test_and_set_explicit(&spec_lock, memory_order_acquire)) {
    memcpy(out, spec.output, sizeof spec.output);
    return 1;
  }
  const double now = now_seconds();
  const uint32_t gen = atomic_load(&reset_gen);
  if (gen != atomic_load(&seen_gen)) {
    atomic_store(&seen_gen, gen);
    ypm_spectrum_reset(&spec);
    last_frame = -1;
    last_audio = -1;
    last_written = w;
  }
  if (atomic_load(&held)) {
    ypm_spectrum_reset(&spec);
  } else if (last_frame < 0 || now - last_frame >= kSameFrame) {
    double dt = last_frame < 0 ? 1.0 / 60 : now - last_frame;
    if (dt > 0.2) dt = 0.2;
    last_frame = now;
    if (w != last_written) last_audio = now;
    last_written = w;
    if (last_audio < 0 || now - last_audio > kStale) {
      ypm_spectrum_silence(&spec, dt);
    } else {
      ypm_tap_read(pcm, YPM_WINDOW);
      ypm_spectrum_step(&spec, pcm, YPM_WINDOW, ypm_tap_rate(), dt);
    }
  }
  memcpy(out, spec.output, sizeof spec.output);
  atomic_flag_clear_explicit(&spec_lock, memory_order_release);
  return 1;
}
#endif

#if defined(__APPLE__) && !TARGET_OS_IPHONE
// ───── macOS: render notify on mpv's AudioUnit ─────

#include <AudioToolbox/AudioToolbox.h>
#include <mach-o/dyld.h>
#include <mach-o/loader.h>
#include <mach-o/nlist.h>
#include <mach/mach.h>

// Format of the unit mpv started last; mpv has one output at a time.
static AudioStreamBasicDescription fmt;

static OSStatus on_render(void *ref, AudioUnitRenderActionFlags *flags,
                          const AudioTimeStamp *ts, UInt32 bus, UInt32 frames,
                          AudioBufferList *io) {
  (void)ref;
  (void)ts;
  if (!(*flags & kAudioUnitRenderAction_PostRender) || bus != 0 || !io ||
      fmt.mFormatID != kAudioFormatLinearPCM)
    return noErr;
  const int planar = (fmt.mFormatFlags & kAudioFormatFlagIsNonInterleaved) != 0;
  const UInt32 ch = planar ? io->mNumberBuffers : fmt.mChannelsPerFrame;
  const void *chans[2] = {0, 0};
  for (UInt32 c = 0; c < 2 && c < (planar ? ch : 1); c++)
    chans[c] = io->mBuffers[c].mData;
  push(chans, planar, ch, (fmt.mFormatFlags & kAudioFormatFlagIsFloat) != 0,
       fmt.mBitsPerChannel, frames);
  return noErr;
}

static void attach(AudioUnit unit) {
  AudioStreamBasicDescription d;
  UInt32 size = sizeof d;
  if (AudioUnitGetProperty(unit, kAudioUnitProperty_StreamFormat,
                           kAudioUnitScope_Input, 0, &d, &size) != noErr)
    return;
  fmt = d;
  set_rate(d.mSampleRate);
  // Start is called again on every resume; refcon = unit keeps it to one notify.
  AudioUnitRemoveRenderNotify(unit, on_render, unit);
  AudioUnitAddRenderNotify(unit, on_render, unit);
}

static OSStatus hooked_start(AudioUnit unit) {
  if (unit) attach(unit);
  return AudioOutputUnitStart(unit);
}

// Rewrites the AudioOutputUnitStart symbol pointers of one 64-bit image.
static int rebind_image(const struct mach_header_64 *mh, intptr_t slide) {
  const struct segment_command_64 *linkedit = NULL;
  const struct symtab_command *symtab = NULL;
  const struct dysymtab_command *dysymtab = NULL;
  const uint8_t *p = (const uint8_t *)(mh + 1);
  for (uint32_t i = 0; i < mh->ncmds; i++) {
    const struct load_command *lc = (const struct load_command *)p;
    if (lc->cmd == LC_SEGMENT_64 &&
        strcmp(((const struct segment_command_64 *)lc)->segname,
               SEG_LINKEDIT) == 0)
      linkedit = (const struct segment_command_64 *)lc;
    else if (lc->cmd == LC_SYMTAB)
      symtab = (const struct symtab_command *)lc;
    else if (lc->cmd == LC_DYSYMTAB)
      dysymtab = (const struct dysymtab_command *)lc;
    p += lc->cmdsize;
  }
  if (!linkedit || !symtab || !dysymtab || !dysymtab->nindirectsyms) return 0;
  const uintptr_t base = (uintptr_t)slide + linkedit->vmaddr - linkedit->fileoff;
  const struct nlist_64 *syms = (const struct nlist_64 *)(base + symtab->symoff);
  const char *strs = (const char *)(base + symtab->stroff);
  const uint32_t *indirect = (const uint32_t *)(base + dysymtab->indirectsymoff);

  int hits = 0;
  p = (const uint8_t *)(mh + 1);
  for (uint32_t i = 0; i < mh->ncmds; i++) {
    const struct load_command *lc = (const struct load_command *)p;
    p += lc->cmdsize;
    if (lc->cmd != LC_SEGMENT_64) continue;
    const struct segment_command_64 *seg = (const struct segment_command_64 *)lc;
    if (strncmp(seg->segname, "__DATA", 6) != 0) continue; // __DATA, __DATA_CONST
    const struct section_64 *sect = (const struct section_64 *)(seg + 1);
    for (uint32_t s = 0; s < seg->nsects; s++, sect++) {
      const uint32_t type = sect->flags & SECTION_TYPE;
      if (type != S_LAZY_SYMBOL_POINTERS && type != S_NON_LAZY_SYMBOL_POINTERS)
        continue;
      const uint32_t *ind = indirect + sect->reserved1;
      void **ptrs = (void **)((uintptr_t)slide + sect->addr);
      const uint64_t n = sect->size / sizeof(void *);
      for (uint64_t k = 0; k < n; k++) {
        const uint32_t si = ind[k];
        if (si == INDIRECT_SYMBOL_ABS || si == INDIRECT_SYMBOL_LOCAL ||
            si == (INDIRECT_SYMBOL_LOCAL | INDIRECT_SYMBOL_ABS) ||
            si >= symtab->nsyms)
          continue;
        if (strcmp(strs + syms[si].n_un.n_strx, "_AudioOutputUnitStart") != 0)
          continue;
        // __DATA_CONST is read-only after binding: open the page up first.
        vm_address_t page = (vm_address_t)&ptrs[k] & ~(vm_page_size - 1);
        vm_protect(mach_task_self(), page, vm_page_size, 0,
                   VM_PROT_READ | VM_PROT_WRITE | VM_PROT_COPY);
        ptrs[k] = (void *)hooked_start;
        hits++;
      }
    }
  }
  return hits;
}

static _Atomic int installed;

/// Hooks mpv's audio output. Call before the first track plays (mpv starts
/// its unit on the first play). 1 = mpv found and hooked; 0 = not available.
YPM_EXPORT int32_t ypm_tap_install(void) {
  if (atomic_load(&installed)) return 1;
  int hits = 0;
  const uint32_t n = _dyld_image_count();
  for (uint32_t i = 0; i < n; i++) {
    const char *name = _dyld_get_image_name(i);
    if (!name || !strstr(name, "/Mpv.framework/")) continue;
    const struct mach_header *mh = _dyld_get_image_header(i);
    if (!mh || mh->magic != MH_MAGIC_64) continue;
    hits += rebind_image((const struct mach_header_64 *)mh,
                         _dyld_get_image_vmaddr_slide(i));
  }
  if (hits > 0) atomic_store(&installed, 1);
  return hits > 0;
}

/// Capture follows mpv's own start/stop on macOS; nothing to do.
YPM_EXPORT void ypm_tap_active(int32_t on) { (void)on; }

#elif defined(_WIN32)
// ───── Windows: WASAPI loopback of the default output device ─────

#ifndef COBJMACROS
#define COBJMACROS
#endif
#include <windows.h>
#include <objbase.h>
#include <audioclient.h>
#include <mmdeviceapi.h>

// Spelled out so no uuid/ksuser import library is needed.
static const CLSID ypm_CLSID_MMDeviceEnumerator = {
    0xbcde0395, 0xe52f, 0x467c, {0x8e, 0x3d, 0xc4, 0x57, 0x92, 0x91, 0x69, 0x2e}};
static const IID ypm_IID_IMMDeviceEnumerator = {
    0xa95664d2, 0x9614, 0x4f35, {0xa7, 0x46, 0xde, 0x8d, 0xb6, 0x36, 0x17, 0xe6}};
static const IID ypm_IID_IAudioClient = {
    0x1cb9ad4c, 0xdbfa, 0x4c32, {0xb1, 0x78, 0xc2, 0xf5, 0x68, 0xa7, 0x03, 0xb2}};
static const IID ypm_IID_IAudioCaptureClient = {
    0xc8adbd64, 0xe71e, 0x48a0, {0xa4, 0xde, 0x18, 0x5c, 0x39, 0x5c, 0xd3, 0x17}};
// KSDATAFORMAT_SUBTYPE_IEEE_FLOAT; the PCM subtype differs only in Data1 (1).
static const GUID ypm_SUBTYPE_FLOAT = {
    0x00000003, 0x0000, 0x0010, {0x80, 0x00, 0x00, 0xaa, 0x00, 0x38, 0x9b, 0x71}};

static HANDLE thread;
static volatile LONG running;

/// One capture session on the current default device. Returns when stopped
/// or when the device goes away (the caller then opens the new default).
static void capture_session(void) {
  IMMDeviceEnumerator *en = NULL;
  IMMDevice *dev = NULL;
  IAudioClient *client = NULL;
  IAudioCaptureClient *cap = NULL;
  WAVEFORMATEX *wf = NULL;

  if (FAILED(CoCreateInstance(&ypm_CLSID_MMDeviceEnumerator, NULL, CLSCTX_ALL,
                              &ypm_IID_IMMDeviceEnumerator, (void **)&en)))
    goto done;
  if (FAILED(IMMDeviceEnumerator_GetDefaultAudioEndpoint(en, eRender, eConsole,
                                                         &dev)))
    goto done;
  if (FAILED(IMMDevice_Activate(dev, &ypm_IID_IAudioClient, CLSCTX_ALL, NULL,
                                (void **)&client)))
    goto done;
  if (FAILED(IAudioClient_GetMixFormat(client, &wf))) goto done;

  int is_float = wf->wFormatTag == WAVE_FORMAT_IEEE_FLOAT;
  if (wf->wFormatTag == WAVE_FORMAT_EXTENSIBLE) {
    const WAVEFORMATEXTENSIBLE *x = (const WAVEFORMATEXTENSIBLE *)wf;
    GUID sub = x->SubFormat;
    is_float = memcmp(&sub, &ypm_SUBTYPE_FLOAT, sizeof sub) == 0;
  }
  const uint32_t ch = wf->nChannels, bits = wf->wBitsPerSample;

  // 200 ms buffer, polled every 10 ms (loopback event mode is unreliable on
  // older Windows 10 builds).
  if (FAILED(IAudioClient_Initialize(client, AUDCLNT_SHAREMODE_SHARED,
                                     AUDCLNT_STREAMFLAGS_LOOPBACK, 2000000, 0,
                                     wf, NULL)))
    goto done;
  if (FAILED(IAudioClient_GetService(client, &ypm_IID_IAudioCaptureClient,
                                     (void **)&cap)))
    goto done;
  set_rate((double)wf->nSamplesPerSec);
  if (FAILED(IAudioClient_Start(client))) goto done;

  while (running) {
    Sleep(10);
    UINT32 packet = 0;
    for (;;) {
      HRESULT hr = IAudioCaptureClient_GetNextPacketSize(cap, &packet);
      if (FAILED(hr)) goto stop; // device invalidated: reopen the default
      if (packet == 0) break;
      BYTE *data = NULL;
      UINT32 frames = 0;
      DWORD flags = 0;
      if (FAILED(IAudioCaptureClient_GetBuffer(cap, &data, &frames, &flags,
                                               NULL, NULL)))
        goto stop;
      if (flags & AUDCLNT_BUFFERFLAGS_SILENT) {
        push_silence(frames);
      } else {
        const void *chans[1] = {data};
        push(chans, 0, ch, is_float, bits, frames);
      }
      IAudioCaptureClient_ReleaseBuffer(cap, frames);
    }
  }
stop:
  IAudioClient_Stop(client);
done:
  if (cap) IAudioCaptureClient_Release(cap);
  if (wf) CoTaskMemFree(wf);
  if (client) IAudioClient_Release(client);
  if (dev) IMMDevice_Release(dev);
  if (en) IMMDeviceEnumerator_Release(en);
}

static DWORD WINAPI capture_main(LPVOID arg) {
  (void)arg;
  const HRESULT co = CoInitializeEx(NULL, COINIT_MULTITHREADED);
  while (running) {
    capture_session();
    // Device switched or unavailable: retry shortly while still playing
    if (running) Sleep(300);
  }
  if (SUCCEEDED(co)) CoUninitialize();
  return 0;
}

/// Loopback needs nothing hooked; capture starts with ypm_tap_active(1).
YPM_EXPORT int32_t ypm_tap_install(void) { return 1; }

/// Starts capture while the app plays and stops it on pause, so nothing runs
/// (or hears other apps) while the app is quiet. Called from one thread.
YPM_EXPORT void ypm_tap_active(int32_t on) {
  if (on) {
    if (thread) return;
    InterlockedExchange(&running, 1);
    thread = CreateThread(NULL, 0, capture_main, NULL, 0, NULL);
    if (!thread) InterlockedExchange(&running, 0);
  } else {
    if (!thread) return;
    InterlockedExchange(&running, 0);
    WaitForSingleObject(thread, 2000);
    CloseHandle(thread);
    thread = NULL;
  }
}

#else
// ───── Elsewhere (Linux): no native tap ─────

YPM_EXPORT int32_t ypm_tap_install(void) { return 0; }
YPM_EXPORT void ypm_tap_active(int32_t on) { (void)on; }
YPM_EXPORT void ypm_tap_set_gain(double gain) { (void)gain; }
YPM_EXPORT void ypm_tap_clear(void) {}
YPM_EXPORT void ypm_tap_hold(int32_t on) { (void)on; }
YPM_EXPORT int32_t ypm_tap_bands(double *out) {
  for (int i = 0; i < YPM_BANDS; i++) out[i] = 0;
  return 0;
}
YPM_EXPORT int64_t ypm_tap_read(float *out, int32_t n) {
  for (int32_t i = 0; i < n; i++) out[i] = 0;
  return 0;
}
YPM_EXPORT double ypm_tap_rate(void) { return 0; }

#endif
