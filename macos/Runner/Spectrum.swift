// Capsule spectrum for the Dynamic Island: the same pipeline as
// lib/music/spectrum.dart (a port of apple-like-waves,
// https://github.com/kmgcc/apple-like-waves, MIT License,
// Copyright (c) 2026 apple-like-waves contributors), kept in step with it.
// The island renders while the Flutter window may be hidden (no Flutter
// frames), so it reads the audio tap and runs the analysis itself.

import Foundation

/// Hann window + real FFT → 6 octave bands → gain^exponent → attack boost
/// gated by a slow follower. Stateful: call `step` once per frame.
final class CapsuleSpectrum {
  static let bands = 6
  static let window = 2048

  // Default tuning profile (apple-like-waves spec/default-tuning.json)
  private static let edges: [Double] = [20, 81, 170, 527, 1500, 4500, 10000]
  private static let gains: [Double] = [0.706, 0.706, 0.433, 0.433, 0.339, 0.300]
  private static let exponents: [Double] = [1.15, 0.85, 0.75, 0.85, 0.70, 0.75]
  private static let punch: [Double] = [3.45, 2.07, 3.45, 11.5, 1.38, 1.38]
  private static let kernel: [Double] = [0.5, 0.3, 0.2]
  private static let punchBase = 1.05
  private static let gateLow = 0.35
  private static let slowTau = 0.8
  private static let deadbandLow = 0.01
  private static let deadbandHigh = 0.06
  private static let windowCalibration: [Double] = [1.828, 1.765, 1.324, 1.351, 1.369, 1.424]

  private var hann = [Double](repeating: 0, count: window)
  private var cosT = [Double](repeating: 0, count: window)
  private var sinT = [Double](repeating: 0, count: window)
  private var bitRev = [Int](repeating: 0, count: window)
  private var re = [Double](repeating: 0, count: window)
  private var im = [Double](repeating: 0, count: window)
  private var mags = [Double](repeating: 0, count: window / 2)
  private var history = [[Double]](repeating: [Double](repeating: 0, count: bands), count: 3)
  private var slow = [Double](repeating: 0, count: bands)
  private(set) var output = [Double](repeating: 0, count: bands)

  init() {
    let n = Self.window
    var bits = 0
    while (1 << bits) < n { bits += 1 }
    for i in 0..<n {
      hann[i] = 0.5 - 0.5 * cos(2 * .pi * Double(i) / Double(n))
      let angle = -2 * Double.pi * Double(i) / Double(n)
      cosT[i] = cos(angle)
      sinT[i] = sin(angle)
      var rev = 0
      for b in 0..<bits { rev = (rev << 1) | ((i >> b) & 1) }
      bitRev[i] = rev
    }
  }

  /// Analyzes the newest `window` samples of `pcm` and advances by `dt` seconds.
  func step(_ pcm: [Float], sampleRate: Double, dt: Double) -> [Double] {
    magnitudes(pcm)
    return chain(bandsOf(binWidth: sampleRate / Double(Self.window)), dt: dt)
  }

  /// Feeds silence (paused, buffering): the envelopes decay naturally.
  func silence(dt: Double) -> [Double] {
    chain([Double](repeating: 0, count: Self.bands), dt: dt)
  }

  private func magnitudes(_ pcm: [Float]) {
    let n = Self.window
    let off = pcm.count - n
    // Raw buffers in the hot loops: class-property arrays cost an exclusivity
    // and bounds check per access, about 8× slower.
    re.withUnsafeMutableBufferPointer { re in
      im.withUnsafeMutableBufferPointer { im in
        hann.withUnsafeBufferPointer { hann in
          bitRev.withUnsafeBufferPointer { bitRev in
            pcm.withUnsafeBufferPointer { pcm in
              for i in 0..<n {
                let j = bitRev[i]
                re[j] = (off + i >= 0 ? Double(pcm[off + i]) : 0) * hann[i]
                im[j] = 0
              }
            }
          }
        }
        cosT.withUnsafeBufferPointer { cosT in
          sinT.withUnsafeBufferPointer { sinT in
            var m = 2
            while m <= n {
              let m2 = m >> 1
              let stride = n / m
              for j in 0..<m2 {
                let wr = cosT[j * stride], wi = sinT[j * stride]
                var i = j
                while i < n {
                  let k = i + m2
                  let tr = wr * re[k] - wi * im[k]
                  let ti = wr * im[k] + wi * re[k]
                  re[k] = re[i] - tr
                  im[k] = im[i] - ti
                  re[i] += tr
                  im[i] += ti
                  i += m
                }
              }
              m <<= 1
            }
          }
        }
        mags.withUnsafeMutableBufferPointer { mags in
          let half = n / 2
          let scale = 1.0 / Double(half)
          mags[0] = 2 * (re[0] * re[0] + re[half] * re[half]).squareRoot() * scale
          for k in 1..<half {
            mags[k] = 2 * (re[k] * re[k] + im[k] * im[k]).squareRoot() * scale
          }
        }
      }
    }
  }

  private func bandsOf(binWidth: Double) -> [Double] {
    let k = 3.265986323710904 // 2·√(8/3)
    let e = Self.edges
    var row = [Double](repeating: 0, count: Self.bands)
    var band = 0
    mags.withUnsafeBufferPointer { mags in
      for i in 0..<mags.count {
        let f = Double(i) * binWidth
        let lo = e[band], hi = e[band + 1]
        if f < lo || f > hi {
          while band + 1 < Self.bands && f >= e[band + 1] { band += 1 }
          // Bins outside the band spill in, weighted down by the band's width.
          row[band] += mags[i] / (hi - lo)
        } else {
          row[band] += mags[i]
        }
      }
    }
    for b in 0..<Self.bands { row[b] = row[b] * k / Self.windowCalibration[b] }
    return row
  }

  private func chain(_ acc: [Double], dt: Double) -> [Double] {
    let n = Self.bands
    var value = [Double](repeating: 0, count: n)
    for i in 0..<n {
      let raw = max(0, acc[i] * Self.gains[i])
      value[i] = min(1, max(0, pow(raw, Self.exponents[i])))
    }
    let stepDt = min(0.2, max(0.001, dt))
    let alpha = 1 - exp(-stepDt / Self.slowTau)
    for i in 0..<n { slow[i] += (value[i] - slow[i]) * alpha }
    for i in 0..<n {
      var ref = 0.0
      for t in 0..<Self.kernel.count { ref += Self.kernel[t] * history[t][i] }
      let rise = max(0, value[i] - ref)
      let gate = min(1, max(0, 1 - slow[i] / Self.gateLow))
      let amount = Self.punch[i] * gate + Self.punchBase
      let shape = min(1, max(0, (rise - Self.deadbandLow) / (Self.deadbandHigh - Self.deadbandLow)))
      output[i] = min(1, max(0, value[i] + amount * rise * shape))
    }
    history.removeLast()
    history.insert(value, at: 0)
    return output
  }
}

/// One damped spring per bar, solved in closed form (stable at any frame rate).
final class CapsuleSprings {
  typealias Spring = (duration: Double, damping: Double)
  /// While playing: ~0.325s settle, ζ = 0.83 (about 1% overshoot).
  static let play: Spring = (0.325, 0.83)
  /// Collapsing on pause: slower and critically damped.
  static let pause: Spring = (0.6, 1.0)

  private(set) var positions: [Double]
  private var velocities: [Double]

  init(count: Int) {
    positions = [Double](repeating: 0, count: count)
    velocities = [Double](repeating: 0, count: count)
  }

  /// Advances toward `targets` by `dt` seconds (clamped to 1/30, sub-stepped at 120 Hz).
  func step(_ targets: [Double], dt rawDt: Double, spring: Spring = play) {
    let dt = min(max(rawDt, 0), 1.0 / 30)
    guard dt > 0 else { return }
    let omega = 8.95 / max(0.01, spring.duration)
    let zeta = spring.damping
    var remaining = dt
    while remaining > 1e-9 {
      let h = min(remaining, 1.0 / 120)
      for i in 0..<min(positions.count, targets.count) {
        solve(i, targets[i], omega, zeta, h)
      }
      remaining -= h
    }
  }

  func settled(_ targets: [Double]) -> Bool {
    for i in 0..<min(positions.count, targets.count) {
      if abs(targets[i] - positions[i]) > 0.0008 || abs(velocities[i]) > 0.0016 { return false }
    }
    return true
  }

  private func solve(_ i: Int, _ target: Double, _ omega: Double, _ zeta: Double, _ dt: Double) {
    let d0 = positions[i] - target
    let v0 = velocities[i]
    var d: Double, v: Double
    if zeta < 1 - 1e-4 {
      let wd = omega * (1 - zeta * zeta).squareRoot()
      let e = exp(-zeta * omega * dt)
      let c = cos(wd * dt), s = sin(wd * dt)
      let b = (v0 + zeta * omega * d0) / wd
      d = e * (d0 * c + b * s)
      v = e * (-zeta * omega * (d0 * c + b * s) + wd * (-d0 * s + b * c))
    } else if zeta <= 1 + 1e-4 {
      let e = exp(-omega * dt)
      let b = v0 + omega * d0
      d = (d0 + b * dt) * e
      v = (b - omega * (d0 + b * dt)) * e
    } else {
      let r = (zeta * zeta - 1).squareRoot()
      let r1 = -omega * (zeta - r), r2 = -omega * (zeta + r)
      let c2 = (v0 - r1 * d0) / (r2 - r1)
      let c1 = d0 - c2
      let e1 = exp(r1 * dt), e2 = exp(r2 * dt)
      d = c1 * e1 + c2 * e2
      v = c1 * r1 * e1 + c2 * r2 * e2
    }
    positions[i] = target + d
    velocities[i] = v
  }
}

/// The audio tap in native/audio_tap.c. It lives in the Flutter native-asset
/// library, loaded globally once the player starts, so it's found with dlsym.
/// Until then (or if it's missing) `targets` returns nil.
final class LiveSpectrumTap {
  static let shared = LiveSpectrumTap()

  private typealias ReadFn = @convention(c) (UnsafeMutablePointer<Float>?, Int32) -> Int64
  private typealias RateFn = @convention(c) () -> Double
  private var read: ReadFn?
  private var rate: RateFn?

  private let analyzer = CapsuleSpectrum()
  private var pcm = [Float](repeating: 0, count: CapsuleSpectrum.window)
  private var frame: Date?
  private var written: Int64 = -1
  private var lastAudio = Date.distantPast

  private func resolve() -> Bool {
    if read != nil { return true }
    let handle = UnsafeMutableRawPointer(bitPattern: -2) // RTLD_DEFAULT
    guard let r = dlsym(handle, "ypm_tap_read"), let s = dlsym(handle, "ypm_tap_rate") else {
      return false
    }
    read = unsafeBitCast(r, to: ReadFn.self)
    rate = unsafeBitCast(s, to: RateFn.self)
    return true
  }

  /// Band targets (0–1) for the frame at `now`, computed once per frame.
  /// nil when the tap isn't there or no audio has flowed yet.
  func targets(at now: Date) -> [Double]? {
    guard resolve(), let read, let rate else { return nil }
    if now == frame { return analyzer.output }
    let dt = frame.map { min(max(now.timeIntervalSince($0), 0), 0.2) } ?? 1.0 / 60
    frame = now
    let w = pcm.withUnsafeMutableBufferPointer { read($0.baseAddress, Int32(CapsuleSpectrum.window)) }
    if w == 0 { return nil }
    if w != written { lastAudio = now }
    written = w
    // No new audio for a while (stopped, buffering): let the bars fall.
    if now.timeIntervalSince(lastAudio) > 0.15 { return analyzer.silence(dt: dt) }
    return analyzer.step(pcm, sampleRate: rate(), dt: dt)
  }
}
