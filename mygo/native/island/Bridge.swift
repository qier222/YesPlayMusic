// The C interface of the island, for internal/platform/island_darwin.go. All of
// it is called on the main thread, and calls back there.

import Cocoa

/// What the island asks of the app. The numbers are those of IslandCommand in Go.
private let commands = ["toggle": 0, "next": 1, "previous": 2, "seek": 3, "openNowPlaying": 4]

/// Sets up the island, which stays hidden. `command` gets what a button asks and,
/// for a seek, the second to go to. `levels` is ypm_tap_bands.
@_cdecl("ypm_island_open")
public func islandOpen(
  _ command: @convention(c) (Int32, Double) -> Void,
  _ levels: @convention(c) (UnsafeMutablePointer<Double>?) -> Int32,
  _ offscreen: Int32
) {
  let island = DynamicIsland.shared
  island.offscreen = offscreen != 0
  island.send = { name, arg in
    if let n = commands[name] { command(Int32(n), arg as? Double ?? 0) }
  }
  LiveSpectrumTap.shared.fn = levels
}

/// Takes the panel and the mouse monitors away, and calls back no more.
@_cdecl("ypm_island_close")
public func islandClose() {
  DynamicIsland.shared.setEnabled(false)
  DynamicIsland.shared.send = nil
  LiveSpectrumTap.shared.fn = nil
}

@_cdecl("ypm_island_set_primary")
public func islandSetPrimary(_ on: Int32) { DynamicIsland.shared.primaryDisplay = on != 0 }

@_cdecl("ypm_island_set_enabled")
public func islandSetEnabled(_ on: Int32) { DynamicIsland.shared.setEnabled(on != 0) }

/// Times are in seconds. The texts are copied.
@_cdecl("ypm_island_update")
public func islandUpdate(
  _ title: UnsafePointer<CChar>, _ artist: UnsafePointer<CChar>, _ duration: Double, _ position: Double,
  _ playing: Int32
) {
  DynamicIsland.shared.update(
    title: String(cString: title), artist: String(cString: artist), duration: duration, position: position,
    playing: playing != 0)
}

/// `bytes` is an image file, which is copied; nil takes the cover away.
@_cdecl("ypm_island_set_art")
public func islandSetArt(_ bytes: UnsafePointer<UInt8>?, _ count: Int) {
  DynamicIsland.shared.setArt(bytes.flatMap { NSImage(data: Data(bytes: $0, count: count)) })
}
