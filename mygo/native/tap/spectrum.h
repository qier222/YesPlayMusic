// Capsule spectrum analyzer: PCM → six bar targets. A C port of
// lib/music/spectrum.dart (itself a port of apple-like-waves,
// https://github.com/kmgcc/apple-like-waves, MIT License,
// Copyright (c) 2026 apple-like-waves contributors). The audio tap runs it once
// per frame for every consumer (the Flutter bars and the Dynamic Island).

#ifndef YPM_SPECTRUM_H
#define YPM_SPECTRUM_H

#include <stdint.h>

#define YPM_BANDS 6
#define YPM_WINDOW 2048

typedef struct {
  double re[YPM_WINDOW], im[YPM_WINDOW], mags[YPM_WINDOW / 2];
  double history[3][YPM_BANDS];
  double slow[YPM_BANDS];
  double output[YPM_BANDS];
} ypm_spectrum;

/// Clears the envelopes and the output (a track switch).
void ypm_spectrum_reset(ypm_spectrum *s);

/// Analyzes the newest YPM_WINDOW samples of [pcm] ([n] samples) and advances
/// the envelopes by [dt] seconds; the result is in s->output.
void ypm_spectrum_step(ypm_spectrum *s, const float *pcm, int32_t n,
                       double rate, double dt);

/// Feeds silence (paused, stalled): the envelopes decay naturally.
void ypm_spectrum_silence(ypm_spectrum *s, double dt);

#endif
