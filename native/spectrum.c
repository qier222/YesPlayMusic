// See spectrum.h. Kept in step with lib/music/spectrum.dart (the golden
// vectors in test/music/spectrum_test.dart cover both; see
// test/music/native_spectrum_test.dart).

#include "spectrum.h"

#include <math.h>
#include <string.h>

#if defined(_WIN32)
#define YPM_EXPORT __declspec(dllexport)
#else
#define YPM_EXPORT __attribute__((visibility("default")))
#endif

#ifndef M_PI
#define M_PI 3.14159265358979323846
#endif

// ───── Default tuning profile (spec/default-tuning.json) ─────
static const double edges[YPM_BANDS + 1] = {20, 81, 170, 527, 1500, 4500, 10000};
static const double gains[YPM_BANDS] = {0.706, 0.706, 0.433, 0.433, 0.339, 0.300};
static const double exponents[YPM_BANDS] = {1.15, 0.85, 0.75, 0.85, 0.70, 0.75};
static const double punch[YPM_BANDS] = {3.45, 2.07, 3.45, 11.5, 1.38, 1.38};
static const double kernel[3] = {0.5, 0.3, 0.2};
static const double punch_base = 1.05;
static const double gate_low = 0.35;
static const double slow_tau = 0.8;
static const double deadband_low = 0.01;
static const double deadband_high = 0.06;
static const double calibration[YPM_BANDS] = {1.828, 1.765, 1.324,
                                              1.351, 1.369, 1.424};

// Shared, read-only after init (window, twiddles, bit reversal).
static double hann[YPM_WINDOW], cos_t[YPM_WINDOW], sin_t[YPM_WINDOW];
static int32_t bit_rev[YPM_WINDOW];
static int tables_ready;

static void init_tables(void) {
  if (tables_ready) return;
  const int n = YPM_WINDOW;
  int bits = 0;
  while ((1 << bits) < n) bits++;
  for (int i = 0; i < n; i++) {
    hann[i] = 0.5 - 0.5 * cos(2 * M_PI * i / n);
    const double angle = -2 * M_PI * i / n;
    cos_t[i] = cos(angle);
    sin_t[i] = sin(angle);
    int rev = 0;
    for (int b = 0; b < bits; b++) rev = (rev << 1) | ((i >> b) & 1);
    bit_rev[i] = rev;
  }
  tables_ready = 1;
}

static double clamp01(double v) { return v < 0 ? 0 : (v > 1 ? 1 : v); }

void ypm_spectrum_reset(ypm_spectrum *s) {
  memset(s->history, 0, sizeof s->history);
  memset(s->slow, 0, sizeof s->slow);
  memset(s->output, 0, sizeof s->output);
}

/// Hann window + radix-2 FFT; magnitudes scaled like vDSP (2·|X| / (N/2)).
static void magnitudes(ypm_spectrum *s, const float *pcm, int32_t len) {
  const int n = YPM_WINDOW;
  const int off = len - n;
  double *re = s->re, *im = s->im;
  for (int i = 0; i < n; i++) {
    const int j = bit_rev[i];
    re[j] = (off + i >= 0 ? pcm[off + i] : 0) * hann[i];
    im[j] = 0;
  }
  for (int m = 2; m <= n; m <<= 1) {
    const int m2 = m >> 1, stride = n / m;
    for (int j = 0; j < m2; j++) {
      const double wr = cos_t[j * stride], wi = sin_t[j * stride];
      for (int i = j; i < n; i += m) {
        const int k = i + m2;
        const double tr = wr * re[k] - wi * im[k];
        const double ti = wr * im[k] + wi * re[k];
        re[k] = re[i] - tr;
        im[k] = im[i] - ti;
        re[i] += tr;
        im[i] += ti;
      }
    }
  }
  const int half = n / 2;
  const double scale = 1.0 / half;
  s->mags[0] = 2 * sqrt(re[0] * re[0] + re[half] * re[half]) * scale;
  for (int k = 1; k < half; k++)
    s->mags[k] = 2 * sqrt(re[k] * re[k] + im[k] * im[k]) * scale;
}

/// Sums magnitudes into the 6 base bands (alwave RealFFT.bands), then divides
/// by the window calibration.
static void bands_of(const ypm_spectrum *s, double bin_width,
                     double row[YPM_BANDS]) {
  const double k = 3.265986323710904; // 2·√(8/3)
  memset(row, 0, sizeof(double) * YPM_BANDS);
  int band = 0;
  for (int i = 0; i < YPM_WINDOW / 2; i++) {
    const double f = i * bin_width;
    const double m = s->mags[i];
    const double lo = edges[band], hi = edges[band + 1];
    if (f < lo || f > hi) {
      while (band + 1 < YPM_BANDS && f >= edges[band + 1]) band++;
      // Bins outside the band spill in, weighted down by the band's width.
      row[band] += m / (hi - lo);
    } else {
      row[band] += m;
    }
  }
  for (int b = 0; b < YPM_BANDS; b++) row[b] = row[b] * k / calibration[b];
}

static void chain(ypm_spectrum *s, const double acc[YPM_BANDS], double dt) {
  double value[YPM_BANDS];
  for (int i = 0; i < YPM_BANDS; i++) {
    double raw = acc[i] * gains[i];
    if (raw < 0) raw = 0;
    value[i] = clamp01(pow(raw, exponents[i]));
  }
  const double step_dt = dt < 0.001 ? 0.001 : (dt > 0.2 ? 0.2 : dt);
  const double alpha = 1 - exp(-step_dt / slow_tau);
  for (int i = 0; i < YPM_BANDS; i++) s->slow[i] += (value[i] - s->slow[i]) * alpha;
  for (int i = 0; i < YPM_BANDS; i++) {
    double ref = 0;
    for (int t = 0; t < 3; t++) ref += kernel[t] * s->history[t][i];
    double rise = value[i] - ref;
    if (rise < 0) rise = 0;
    const double gate = clamp01(1 - s->slow[i] / gate_low);
    const double amount = punch[i] * gate + punch_base;
    const double shape =
        clamp01((rise - deadband_low) / (deadband_high - deadband_low));
    s->output[i] = clamp01(value[i] + amount * rise * shape);
  }
  memmove(s->history[1], s->history[0], sizeof(double) * YPM_BANDS * 2);
  memcpy(s->history[0], value, sizeof value);
}

void ypm_spectrum_step(ypm_spectrum *s, const float *pcm, int32_t n,
                       double rate, double dt) {
  init_tables();
  magnitudes(s, pcm, n);
  double row[YPM_BANDS];
  bands_of(s, rate / YPM_WINDOW, row);
  chain(s, row, dt);
}

void ypm_spectrum_silence(ypm_spectrum *s, double dt) {
  const double zero[YPM_BANDS] = {0};
  chain(s, zero, dt);
}

// ───── Test entry points (test/music/native_spectrum_test.dart) ─────

static ypm_spectrum test_spectrum;

YPM_EXPORT void ypm_spectrum_test_reset(void) {
  ypm_spectrum_reset(&test_spectrum);
}

/// One analyzer step on a private instance; writes the six targets to [out].
YPM_EXPORT void ypm_spectrum_test_step(const float *pcm, int32_t n, double rate,
                                       double dt, double *out) {
  if (pcm)
    ypm_spectrum_step(&test_spectrum, pcm, n, rate, dt);
  else
    ypm_spectrum_silence(&test_spectrum, dt);
  memcpy(out, test_spectrum.output, sizeof test_spectrum.output);
}
