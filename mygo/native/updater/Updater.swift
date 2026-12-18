// The C interface of Sparkle, the macOS updater, for
// internal/platform/updater_darwin.go. All of it is called on the main thread.
//
// It does what auto_updater did for the Flutter app: Sparkle checks the feed
// once a day when allowed to, and asks before it downloads, checks the EdDSA
// signature against SUPublicEDKey in Info.plist, installs and relaunches.

import Cocoa
import Sparkle

private final class Feed: NSObject, SPUUpdaterDelegate {
  var url = ""

  // Given here rather than as SUFeedURL, so that one app knows the feed of
  // its architecture, as the Flutter app set it.
  func feedURLString(for updater: SPUUpdater) -> String? { url }
}

private let feed = Feed()
private var controller: SPUStandardUpdaterController?

private func onMain(_ fn: @escaping () -> Void) {
  if Thread.isMainThread { fn() } else { DispatchQueue.main.async(execute: fn) }
}

/// Starts Sparkle with the feed at `url`; `auto` has it check once a day,
/// the first time now. Returns 0 when Sparkle cannot start, as without
/// SUPublicEDKey.
@_cdecl("ypm_updater_start")
public func updaterStart(_ url: UnsafePointer<CChar>, _ auto: Int32) -> Int32 {
  feed.url = String(cString: url)
  let c = SPUStandardUpdaterController(startingUpdater: false, updaterDelegate: feed, userDriverDelegate: nil)
  c.updater.updateCheckInterval = 86400
  c.updater.automaticallyChecksForUpdates = auto != 0
  do {
    try c.updater.start()
  } catch {
    NSLog("YesPlayMusic: Sparkle: %@", error.localizedDescription)
    return 0
  }
  controller = c
  if auto != 0 { c.updater.checkForUpdatesInBackground() }
  return 1
}

/// Checks now: by hand with Sparkle's windows, even to say there is nothing
/// new, or else in the background.
@_cdecl("ypm_updater_check")
public func updaterCheck(_ manual: Int32) {
  onMain {
    guard let c = controller else { return }
    if manual != 0 {
      NSApp.activate(ignoringOtherApps: true)
      c.checkForUpdates(nil)
    } else {
      c.updater.checkForUpdatesInBackground()
    }
  }
}

/// Turns the daily checks on or off.
@_cdecl("ypm_updater_set_auto")
public func updaterSetAuto(_ on: Int32) {
  onMain { controller?.updater.automaticallyChecksForUpdates = on != 0 }
}
