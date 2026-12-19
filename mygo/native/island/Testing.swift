// What the tests of the island use beside Bridge.swift. It needs the island to
// be open offscreen.

import Cocoa
import SwiftUI

/// Where the island is drawn and what it shows; the screens of the Mac the test
/// runs on do not matter. `notch` is the width of the notch, 0 without one.
func stage(_ model: IslandModel, notch: Double, expanded: Bool) {
  model.hasNotch = notch > 0
  model.notch = NSSize(width: notch > 0 ? notch : 180, height: 32)
  model.expanded = expanded
}

/// Draws a view that no screen shows, with its bars where the levels have them.
func snapshot(_ view: NSView, to path: String) -> Bool {
  // SwiftUI brings the view up to date, and its animations to their end.
  for _ in 0..<30 {
    view.layoutSubtreeIfNeeded()
    RunLoop.main.run(until: Date().addingTimeInterval(0.03))
    for bars in barsIn(view) { _ = bars.perform(Selector(("step:")), with: nil) }
  }
  let scale = 2
  let size = view.bounds.size
  guard
    let bitmap = NSBitmapImageRep(
      bitmapDataPlanes: nil, pixelsWide: Int(size.width) * scale, pixelsHigh: Int(size.height) * scale,
      bitsPerSample: 8, samplesPerPixel: 4, hasAlpha: true, isPlanar: false, colorSpaceName: .deviceRGB,
      bytesPerRow: 0, bitsPerPixel: 0)
  else { return false }
  bitmap.size = size
  view.cacheDisplay(in: view.bounds, to: bitmap)
  guard let png = bitmap.representation(using: .png, properties: [:]) else { return false }
  return (try? png.write(to: URL(fileURLWithPath: path))) != nil
}

private func barsIn(_ view: NSView) -> [CapsuleBarsView] {
  view.subviews.flatMap { ($0 as? CapsuleBarsView).map { [$0] } ?? barsIn($0) }
}

/// Draws the panel into a PNG file; 0 when it could not.
@_cdecl("ypm_island_test_snapshot")
public func islandTestSnapshot(_ notch: Double, _ expanded: Int32, _ path: UnsafePointer<CChar>) -> Int32 {
  let island = DynamicIsland.shared
  guard island.offscreen, let view = island.panel?.contentView else { return 0 }
  stage(island.model, notch: notch, expanded: expanded != 0)
  return snapshot(view, to: String(cString: path)) ? 1 : 0
}

/// Does what a button does when pressed. A panel that never showed takes no
/// clicks, not even made-up ones.
@_cdecl("ypm_island_test_press")
public func islandTestPress(_ button: UnsafePointer<CChar>, _ seconds: Double) {
  let island = DynamicIsland.shared
  switch String(cString: button) {
  case "title": island.openApp()
  case "progress": island.send?("seek", seconds)
  case let name: island.send?(name, nil)
  }
}

/// Whether the panel is there, and whether it is on a screen or watches the
/// mouse, which it must not here: 0 without one, 1 hidden, 2 otherwise.
@_cdecl("ypm_island_test_panel")
public func islandTestPanel() -> Int32 {
  guard let panel = DynamicIsland.shared.panel else { return 0 }
  return panel.isVisible || DynamicIsland.shared.watching ? 2 : 1
}

private weak var lastPanel: NSPanel?

/// Whether the panel of an earlier call is gone from memory; remembers the one
/// there now.
@_cdecl("ypm_island_test_released")
public func islandTestReleased() -> Int32 {
  let gone = lastPanel == nil
  lastPanel = DynamicIsland.shared.panel
  return gone ? 1 : 0
}

// The input is a synthetic AppKit-ordered screen inventory, not the CI host's displays.
@_cdecl("ypm_island_test_screen")
public func islandTestScreen(_ count: Int32, _ notch: Int32) -> Int32 {
  DynamicIsland.selectScreen(Array(0..<count), primary: DynamicIsland.shared.primaryDisplay) { $0 == notch } ?? -1
}
