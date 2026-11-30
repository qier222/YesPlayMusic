// The Dynamic Island's capsule bars (the Flutter window paints its own, see
// PlayingBars in lib/pages/common.dart).
//
// The analysis itself (a port of apple-like-waves,
// https://github.com/kmgcc/apple-like-waves, MIT License,
// Copyright (c) 2026 apple-like-waves contributors) runs in C next to the audio
// tap (native/spectrum.c, ypm_tap_bands): once per frame for every consumer,
// so all bars show the same wave. Here the view only runs its springs and
// moves six CALayers from a display link: no SwiftUI frame per tick.

import AppKit
import QuartzCore

/// One damped spring per bar, solved in closed form (stable at any frame rate).
final class CapsuleSprings {
  typealias Spring = (duration: Double, damping: Double)
  /// While playing: ~0.325s settle, ζ = 0.83 (about 1% overshoot).
  static let play: Spring = (0.325, 0.83)
  /// Collapsing on pause: slower and critically damped.
  static let pause: Spring = (0.6, 1.0)

  private(set) var positions: [Double]
  private var velocities: [Double]

  init(count: Int, initial: [Double]? = nil) {
    positions = initial ?? [Double](repeating: 0, count: count)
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

/// The shared band analysis in native/audio_tap.c. It lives in the Flutter
/// native-asset library, loaded globally once the player starts, so it's found
/// with dlsym. Until then (or if it's missing) `targets` returns nil.
final class LiveSpectrumTap {
  static let shared = LiveSpectrumTap()
  static let bands = 6

  private typealias BandsFn = @convention(c) (UnsafeMutablePointer<Double>?) -> Int32
  private var fn: BandsFn?
  private var out = [Double](repeating: 0, count: bands)

  private func resolve() -> Bool {
    if fn != nil { return true }
    let handle = UnsafeMutableRawPointer(bitPattern: -2) // RTLD_DEFAULT
    guard let f = dlsym(handle, "ypm_tap_bands") else { return false }
    fn = unsafeBitCast(f, to: BandsFn.self)
    return true
  }

  /// Band targets (0–1) for this frame; the C side analyzes once per frame
  /// however many views ask. nil when the tap isn't there or no audio flowed.
  func targets() -> [Double]? {
    guard resolve(), let fn else { return nil }
    let ok = out.withUnsafeMutableBufferPointer { fn($0.baseAddress) }
    return ok == 0 ? nil : out
  }
}

/// Six capsules on CALayers, driven by a display link only while something
/// moves: playing, or collapsing after a pause. Stops when hidden, off-window
/// or occluded. Heights follow the live spectrum (or a procedural rhythm
/// without a tap) through damped springs; a bar widens slightly as it grows.
final class CapsuleBarsView: NSView {
  var playing = false { didSet { if playing != oldValue { sync() } } }
  var color: CGColor = NSColor.white.cgColor {
    didSet { for l in bars { l.backgroundColor = color } }
  }

  private let count = LiveSpectrumTap.bands
  private var bars: [CALayer] = []
  private lazy var springs = CapsuleSprings(count: count)
  private var painted: [Double]
  private var link: AnyObject? // CADisplayLink (macOS 14+) or Timer
  private var lastTick: CFTimeInterval?
  private var clock: Double = 0
  private var occluded = false

  /// Skip the layer update while every bar moved less than this (device px).
  private static let minMovePx = 0.5
  private static let beat = 0.16

  override init(frame: NSRect) {
    painted = [Double](repeating: -1, count: count)
    super.init(frame: frame)
    wantsLayer = true
    layer?.masksToBounds = false
    for _ in 0..<count {
      let l = CALayer()
      l.backgroundColor = color
      l.cornerCurve = .continuous
      l.actions = ["bounds": NSNull(), "position": NSNull(), "cornerRadius": NSNull(),
                   "backgroundColor": NSNull()]
      layer?.addSublayer(l)
      bars.append(l)
    }
  }

  required init?(coder: NSCoder) { fatalError() }

  deinit { stopLink() }

  // Decoration only: clicks and hovers go to whatever is underneath.
  override func hitTest(_ point: NSPoint) -> NSView? { nil }

  private static func waveLevel(_ i: Int, _ tick: Double) -> Double {
    let a = sin(tick * 1.7 + Double(i) * 2.1)
    let b = sin(tick * 0.9 + Double(i) * 1.3)
    return 0.28 + 0.72 * abs(a * 0.6 + b * 0.4)
  }

  private var restTargets: [Double] { [Double](repeating: 0, count: count) }

  // ───── Run state ─────

  override func viewDidMoveToWindow() {
    super.viewDidMoveToWindow()
    NotificationCenter.default.removeObserver(self, name: NSWindow.didChangeOcclusionStateNotification, object: nil)
    if let w = window {
      NotificationCenter.default.addObserver(
        self, selector: #selector(occlusionChanged), name: NSWindow.didChangeOcclusionStateNotification, object: w)
      occluded = !w.occlusionState.contains(.visible)
    }
    sync()
  }

  override func viewDidHide() { super.viewDidHide(); sync() }
  override func viewDidUnhide() { super.viewDidUnhide(); sync() }

  @objc private func occlusionChanged(_ note: Notification) {
    occluded = !(window?.occlusionState.contains(.visible) ?? false)
    sync()
  }

  private var canRun: Bool { window != nil && !isHiddenOrHasHiddenAncestor && !occluded }

  private func sync() {
    let want = canRun && (playing || !springs.settled(restTargets))
    if want { startLink() } else { stopLink() }
  }

  private func startLink() {
    guard link == nil else { return }
    lastTick = nil
    if #available(macOS 14.0, *) {
      let l = displayLink(target: self, selector: #selector(step(_:)))
      // 60 Hz is plenty for an 18 pt meter; the springs are exact at any rate
      l.preferredFrameRateRange = CAFrameRateRange(minimum: 30, maximum: 60, preferred: 60)
      l.add(to: .main, forMode: .common)
      link = l
    } else {
      let t = Timer(timeInterval: 1.0 / 60, repeats: true) { [weak self] _ in self?.step(nil) }
      RunLoop.main.add(t, forMode: .common)
      link = t
    }
  }

  private func stopLink() {
    if #available(macOS 14.0, *), let l = link as? CADisplayLink { l.invalidate() }
    (link as? Timer)?.invalidate()
    link = nil
  }

  @objc private func step(_ sender: AnyObject?) {
    let now = CACurrentMediaTime()
    let dt = lastTick.map { min(max(now - $0, 0), 0.2) } ?? 1.0 / 60
    lastTick = now
    clock += dt
    let targets: [Double]
    if !playing {
      targets = restTargets
    } else if let live = LiveSpectrumTap.shared.targets() {
      targets = live
    } else {
      let tick = floor(clock / Self.beat) + 1
      targets = (0..<count).map { Self.waveLevel($0, tick) }
    }
    springs.step(targets, dt: dt, spring: playing ? CapsuleSprings.play : CapsuleSprings.pause)
    let settled = !playing && springs.settled(targets)
    draw(force: settled)
    if settled { stopLink() }
  }

  // ───── Drawing ─────

  override func layout() {
    super.layout()
    draw(force: true)
  }

  override func viewDidChangeBackingProperties() {
    super.viewDidChangeBackingProperties()
    draw(force: true)
  }

  private func geometry() -> (barW: CGFloat, maxH: CGFloat, pitch: CGFloat, startX: CGFloat) {
    // Bars spread over the width (60% of the pitch), full height
    let pitch = bounds.width / CGFloat(count)
    let barW = pitch * 0.6
    return (barW, bounds.height, pitch, (pitch - barW) / 2)
  }

  private func draw(force: Bool) {
    let p = springs.positions
    let g = geometry()
    let scale = window?.backingScaleFactor ?? 2
    let travel = max(g.maxH - g.barW, 1)
    if !force {
      let minLevel = Self.minMovePx / (Double(travel) * Double(scale))
      var moved = false
      for i in 0..<count where abs(p[i] - painted[i]) >= minLevel { moved = true; break }
      if !moved { return }
    }
    CATransaction.begin()
    CATransaction.setDisableActions(true)
    let midY = bounds.midY
    for i in 0..<count {
      let v = CGFloat(min(max(p[i], 0), 1))
      let h = g.barW + (g.maxH - g.barW) * v
      let w = g.barW * (1 + 0.145 * v)
      let cx = g.startX + CGFloat(i) * g.pitch + g.barW / 2
      let l = bars[i]
      l.bounds = CGRect(x: 0, y: 0, width: w, height: h)
      l.position = CGPoint(x: cx, y: midY)
      l.cornerRadius = w / 2
      painted[i] = p[i]
    }
    CATransaction.commit()
  }
}
