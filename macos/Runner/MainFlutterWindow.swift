import Carbon.HIToolbox
import Cocoa
import FlutterMacOS
import MediaPlayer
import UserNotifications
import WebKit

class MainFlutterWindow: NSWindow {
  /// Settings → "keep running after closing the window", sent by Dart (prefs).
  /// On, closing (red button, ⌘W) only hides the window; clicking the Dock icon brings it back.
  static var keepRunning = true

  override func close() {
    guard MainFlutterWindow.keepRunning else { return super.close() }
    guard styleMask.contains(.fullScreen) else { return orderOut(nil) }
    // Hiding a full-screen window would leave an empty Space behind: leave full screen first.
    hideAfterFullScreen = true
    toggleFullScreen(nil)
  }

  private var hideAfterFullScreen = false

  @objc private func didExitFullScreen(_ note: Notification) {
    guard hideAfterFullScreen else { return }
    hideAfterFullScreen = false
    orderOut(nil)
  }

  private let frameStore = WindowFrameStore()
  private var pendingSave: DispatchWorkItem?

  /// Moving or resizing sends a stream of these; write once it settles.
  @objc private func frameDidChange(_ note: Notification) {
    pendingSave?.cancel()
    let work = DispatchWorkItem { [weak self] in self?.persistFrame() }
    pendingSave = work
    DispatchQueue.main.asyncAfter(deadline: .now() + 0.5, execute: work)
  }

  /// Writes the frame now; also called by AppDelegate on quit.
  func persistFrame() {
    pendingSave?.cancel()
    pendingSave = nil
    frameStore.save(self)
  }

  override func awakeFromNib() {
    let flutterViewController = FlutterViewController()
    flutterViewController.backgroundColor = NSColor(red: 0x0B / 255.0, green: 0x0B / 255.0, blue: 0x0D / 255.0, alpha: 1)
    self.contentViewController = flutterViewController

    // 设计稿是 1440 × 900，标题栏隐藏，红绿灯盖在左侧图标栏顶部。
    self.titleVisibility = .hidden
    self.titlebarAppearsTransparent = true
    self.styleMask.insert(.fullSizeContentView)
    self.isMovableByWindowBackground = false
    self.minSize = NSSize(width: CGFloat(YPM_WINDOW_MIN_WIDTH), height: CGFloat(YPM_WINDOW_MIN_HEIGHT))
    // Where it was last time, fitted to the screens there are now; set before
    // the window is first shown so it doesn't jump. AppKit's own state
    // restoration would put back its frame afterwards, unchecked: off.
    self.isRestorable = false
    if let frame = frameStore.initialFrame() {
      self.setFrame(frame, display: true)
    } else {
      self.center()
    }
    for name in [NSWindow.didMoveNotification, NSWindow.didResizeNotification] {
      NotificationCenter.default.addObserver(
        self, selector: #selector(frameDidChange(_:)), name: name, object: self)
    }

    RegisterGeneratedPlugins(registry: flutterViewController)

    NotificationCenter.default.addObserver(
      self, selector: #selector(didExitFullScreen(_:)),
      name: NSWindow.didExitFullScreenNotification, object: self)

    let channel = FlutterMethodChannel(
      name: "yesplaymusic/window", binaryMessenger: flutterViewController.engine.binaryMessenger)
    channel.setMethodCallHandler { [weak self] call, result in
      guard let self = self else { return result(nil) }
      switch call.method {
      case "startDrag":
        if let event = self.currentEvent ?? NSApp.currentEvent {
          self.performDrag(with: event)
        }
        result(nil)
      case "zoom":
        self.zoom(nil)
        result(nil)
      case "close":
        // ⌘W over the same channel as the Windows close button: native
        // File > Close semantics, performClose on the key window. A
        // frontmost sign-in window closes itself (cancelling its sign-in);
        // a non-closable key panel beeps and stays; the main window takes
        // the red button's close() path (hides when keep-running is on).
        (NSApp.keyWindow ?? self).performClose(nil)
        result(nil)
      case "prefs":
        let a = call.arguments as? [String: Any]
        MainFlutterWindow.keepRunning = a?["keepRunning"] as? Bool ?? false
        result(nil)
      default:
        result(FlutterMethodNotImplemented)
      }
    }

    // 系统的「正在播放」和媒体键：见 MediaSession。
    MediaSession.shared.attach(
      FlutterMethodChannel(
        name: "yesplaymusic/media", binaryMessenger: flutterViewController.engine.binaryMessenger))
    DynamicIsland.shared.mainWindow = self

    // 全局快捷键：见 GlobalHotkeys。
    GlobalHotkeys.shared.mainWindow = self
    GlobalHotkeys.shared.attach(
      FlutterMethodChannel(
        name: "yesplaymusic/hotkeys", binaryMessenger: flutterViewController.engine.binaryMessenger))

    // Track change system notifications: see TrackNotifications.
    TrackNotifications.shared.mainWindow = self
    TrackNotifications.shared.attach(
      FlutterMethodChannel(
        name: "yesplaymusic/notifications",
        binaryMessenger: flutterViewController.engine.binaryMessenger))

    // 插件的网页登录（host.webSignIn）：见 WebSignIn。
    let signIn = FlutterMethodChannel(
      name: "yesplaymusic/websignin", binaryMessenger: flutterViewController.engine.binaryMessenger)
    signIn.setMethodCallHandler { [weak self] call, result in
      guard call.method == "open", let a = call.arguments as? [String: Any],
        let url = URL(string: a["url"] as? String ?? ""),
        let of = URL(string: a["cookiesOf"] as? String ?? ""),
        let until = a["until"] as? [String], !until.isEmpty
      else { return result(FlutterMethodNotImplemented) }
      if let open = WebSignIn.current {
        open.window.makeKeyAndOrderFront(nil)
        return result(FlutterError(code: "busy", message: "another sign-in window is open", details: nil))
      }
      WebSignIn.current = WebSignIn(
        url: url, cookiesOf: of, until: Set(until), userAgent: a["userAgent"] as? String,
        title: a["title"] as? String ?? "", over: self, result: result)
    }

    super.awakeFromNib()
  }
}

/// Remembers the main window's frame across launches (issue #2526) in
/// window.json in the app's support folder (AppState.supportDir on the Dart
/// side). The rules for fitting it to the screens are shared with the Windows
/// and Linux runners: native/window_placement.h.
final class WindowFrameStore {
  /// YPM_DEV is an SWIFT_ACTIVE_COMPILATION_CONDITION in the Debug and
  /// Profile Xcode configurations (matching AppState._appDirName on the Dart
  /// side), so a dev binary keeps its window state out of the release folder.
  #if YPM_DEV
    private static let appDirName = "YesPlayMusic-dev"
  #else
    private static let appDirName = "YesPlayMusic"
  #endif

  private let url = URL(
    fileURLWithPath: ProcessInfo.processInfo.environment["HOME"] ?? NSHomeDirectory()
  ).appendingPathComponent("Library/Application Support/\(WindowFrameStore.appDirName)/window.json")

  /// Cocoa's y axis points up from the bottom of the primary screen; the
  /// shared code works top-down. This is the line both are measured from.
  private var top: CGFloat? { NSScreen.screens.first?.frame.maxY }

  /// The saved frame fitted to today's screens, or the design size centered on
  /// the primary screen. Nil without any screen.
  func initialFrame() -> NSRect? {
    guard let top = top else { return nil }
    let screens = NSScreen.screens.map { s -> ypm_screen in
      let v = s.visibleFrame  // without the menu bar and the Dock
      return ypm_screen(
        work: ypm_rect(x: v.minX, y: top - v.maxY, width: v.width, height: v.height), scale: 1)
    }
    var saved = ypm_rect()
    var flags: Int32 = 0
    if let text = try? String(contentsOf: url, encoding: .utf8) {
      flags = text.withCString { ypm_window_parse($0, &saved) }
    }
    var limits = ypm_window_default_limits()
    var out = ypm_rect()
    let placed = ypm_window_place(
      &saved, flags, screens, Int32(screens.count), 0, &limits, &out)
    guard placed >= 0 else { return nil }
    return NSRect(x: out.x, y: top - out.y - out.height, width: out.width, height: out.height)
  }

  /// Writes the window's frame, unless it's full screen, zoomed or minimized:
  /// then the last normal frame stays on disk.
  func save(_ window: NSWindow) {
    guard let top = top else { return }
    var state: Int32 = 0
    if window.styleMask.contains(.fullScreen) { state |= YPM_WINDOW_FULLSCREEN }
    if window.isZoomed { state |= YPM_WINDOW_MAXIMIZED }
    if window.isMiniaturized { state |= YPM_WINDOW_MINIMIZED }
    let f = window.frame
    var buf = [CChar](repeating: 0, count: 256)
    let n = ypm_window_save_json(
      ypm_rect(x: f.minX, y: top - f.maxY, width: f.width, height: f.height), 1, state, 1,
      &buf, buf.count)
    guard n > 0 else { return }
    let data = buf.withUnsafeBytes { Data($0.prefix(Int(n))) }
    try? FileManager.default.createDirectory(
      at: url.deletingLastPathComponent(), withIntermediateDirectories: true)
    try? data.write(to: url, options: .atomic)
  }
}

/// The app's menu bar replaces the system Edit menu, so key equivalents never
/// reach this standalone web view. Turn the standard editing shortcuts back
/// into the responder-chain actions they normally trigger.
final class WebSignInView: WKWebView {
  override func performKeyEquivalent(with event: NSEvent) -> Bool {
    let modifiers = event.modifierFlags.intersection([.command, .shift, .control, .option])
    guard modifiers == .command, let key = event.charactersIgnoringModifiers?.lowercased()
    else { return super.performKeyEquivalent(with: event) }

    let action: Selector
    switch key {
    case "v": action = #selector(NSText.paste(_:))
    case "c": action = #selector(NSText.copy(_:))
    case "x": action = #selector(NSText.cut(_:))
    case "a": action = #selector(NSText.selectAll(_:))
    default: return super.performKeyEquivalent(with: event)
    }
    return NSApp.sendAction(action, to: nil, from: self) || super.performKeyEquivalent(with: event)
  }
}

/// 在单独的小窗口里打开服务自己的登录页。窗口用不落盘的独立存储，和其他网页、
/// 下一次登录都不共享；[until] 里的 Cookie 都出现后关窗，把访问 [cookiesOf]
/// 时会带的 Cookie 请求头交回去。用户关掉窗口就算取消。
final class WebSignIn: NSObject, WKHTTPCookieStoreObserver, NSWindowDelegate {
  static var current: WebSignIn?

  let window: NSWindow
  private let web: WKWebView
  private let target: URL
  private let until: Set<String>
  private var result: FlutterResult?

  init(
    url: URL, cookiesOf: URL, until: Set<String>, userAgent: String?, title: String,
    over parent: NSWindow?, result: @escaping FlutterResult
  ) {
    target = cookiesOf
    self.until = until
    self.result = result
    let config = WKWebViewConfiguration()
    config.websiteDataStore = .nonPersistent()
    web = WebSignInView(frame: NSRect(x: 0, y: 0, width: 480, height: 700), configuration: config)
    if let ua = userAgent, !ua.isEmpty { web.customUserAgent = ua }
    window = NSWindow(
      contentRect: NSRect(x: 0, y: 0, width: 480, height: 700),
      styleMask: [.titled, .closable, .resizable], backing: .buffered, defer: false)
    super.init()
    window.title = title.isEmpty ? "登录" : "登录 \(title)"
    window.isReleasedWhenClosed = false
    window.contentView = web
    window.delegate = self
    if let p = parent {
      window.setFrameOrigin(
        NSPoint(x: p.frame.midX - 240, y: p.frame.midY - 350))
    } else {
      window.center()
    }
    config.websiteDataStore.httpCookieStore.add(self)
    web.load(URLRequest(url: url))
    window.makeKeyAndOrderFront(nil)
  }

  func cookiesDidChange(in store: WKHTTPCookieStore) {
    store.getAllCookies { [weak self] all in
      guard let self = self, self.result != nil else { return }
      let fit = all.filter(self.sentTo)
      guard self.until.isSubset(of: Set(fit.map(\.name))) else { return }
      let header = HTTPCookie.requestHeaderFields(with: fit)["Cookie"] ?? ""
      self.finish(header, nil)
    }
  }

  /// 访问 target 时浏览器会不会带上这个 Cookie。
  private func sentTo(_ c: HTTPCookie) -> Bool {
    let host = (target.host ?? "").lowercased()
    var domain = c.domain.lowercased()
    if domain.hasPrefix(".") { domain.removeFirst() }
    guard host == domain || host.hasSuffix("." + domain) else { return false }
    let path = target.path.isEmpty ? "/" : target.path
    guard path.hasPrefix(c.path) else { return false }
    if c.isSecure && target.scheme != "https" { return false }
    if let exp = c.expiresDate, exp < Date() { return false }
    return true
  }

  private func finish(_ cookie: String?, _ error: FlutterError?) {
    guard let r = result else { return }
    result = nil
    web.configuration.websiteDataStore.httpCookieStore.remove(self)
    r(error ?? cookie)
    if WebSignIn.current === self { WebSignIn.current = nil }
    window.delegate = nil
    window.close()
    web.stopLoading()
  }

  func windowWillClose(_ notification: Notification) {
    finish(nil, FlutterError(code: "cancelled", message: "the sign-in window was closed", details: nil))
  }
}

/// 系统的「正在播放」（控制中心、锁屏）和媒体键、耳机按键。Dart 端在
/// lib/media_session.dart：update 传歌曲信息过来，命令通过 invokeMethod 传回去。
final class MediaSession {
  static let shared = MediaSession()
  private var channel: FlutterMethodChannel?
  private var info: [String: Any] = [:]
  private var artURL = ""
  /// Dock-icon album art: enabled state comes from Dart in each update
  /// ("dockArt", like the Dynamic Island's "island"); [dockImage] is the
  /// artwork for the current artURL, nil until it loads and for covers that
  /// fail or don't exist.
  private var dockArtEnabled = true
  private var dockImage: NSImage?
  private var playingNow = false

  /// The Dock icon is the artwork only while actually playing with the
  /// setting on and art loaded; nil restores the app icon in every other
  /// state. Runtime-only, the bundle icon is never touched.
  private func refreshDockIcon() {
    NSApp.applicationIconImage = playingNow && dockArtEnabled ? dockImage : nil
  }

  func attach(_ channel: FlutterMethodChannel) {
    self.channel = channel
    // 灵动岛的按钮也走这条通道
    DynamicIsland.shared.send = { [weak self] name, arg in
      self?.channel?.invokeMethod(name, arguments: arg)
    }
    channel.setMethodCallHandler { [weak self] call, result in
      guard call.method == "update", let a = call.arguments as? [String: Any] else {
        return result(FlutterMethodNotImplemented)
      }
      self?.update(a)
      result(nil)
    }
    let c = MPRemoteCommandCenter.shared()
    func on(_ cmd: MPRemoteCommand, _ name: String) {
      cmd.isEnabled = true
      cmd.addTarget { [weak self] _ in
        self?.channel?.invokeMethod(name, arguments: nil)
        return .success
      }
    }
    on(c.playCommand, "play")
    on(c.pauseCommand, "pause")
    on(c.togglePlayPauseCommand, "toggle")
    on(c.nextTrackCommand, "next")
    on(c.previousTrackCommand, "previous")
    c.changePlaybackPositionCommand.isEnabled = true
    c.changePlaybackPositionCommand.addTarget { [weak self] e in
      guard let e = e as? MPChangePlaybackPositionCommandEvent else { return .commandFailed }
      self?.channel?.invokeMethod("seek", arguments: e.positionTime)
      return .success
    }
  }

  private func update(_ a: [String: Any]) {
    let playing = a["playing"] as? Bool ?? false
    playingNow = playing
    info[MPMediaItemPropertyTitle] = a["title"] as? String ?? ""
    info[MPMediaItemPropertyArtist] = a["artist"] as? String ?? ""
    info[MPMediaItemPropertyAlbumTitle] = a["album"] as? String ?? ""
    info[MPMediaItemPropertyPlaybackDuration] = a["duration"] as? Double ?? 0
    info[MPNowPlayingInfoPropertyElapsedPlaybackTime] = a["position"] as? Double ?? 0
    info[MPNowPlayingInfoPropertyPlaybackRate] = playing ? 1.0 : 0.0
    if let art = a["art"] as? String, art != artURL {
      artURL = art
      info.removeValue(forKey: MPMediaItemPropertyArtwork)
      dockImage = nil
      DynamicIsland.shared.setArt(nil)
      loadArt(art)
    }
    let center = MPNowPlayingInfoCenter.default()
    center.nowPlayingInfo = info
    center.playbackState = playing ? .playing : .paused
    if let dockArt = a["dockArt"] as? Bool { dockArtEnabled = dockArt }
    refreshDockIcon()
    let island = DynamicIsland.shared
    if let on = a["island"] as? Bool { island.setEnabled(on) }
    island.update(
      title: a["title"] as? String ?? "", artist: a["artist"] as? String ?? "",
      duration: a["duration"] as? Double ?? 0, position: a["position"] as? Double ?? 0,
      playing: playing)
  }

  private func loadArt(_ s: String) {
    let url = s.hasPrefix("/") ? URL(fileURLWithPath: s) : URL(string: s)
    guard let url = url else { return }
    DispatchQueue.global(qos: .utility).async { [weak self] in
      guard let image = NSImage(contentsOf: url) else { return }
      let dockArt = DockArt.makeImage(artwork: image)
      DispatchQueue.main.async {
        guard let self = self, self.artURL == s else { return }
        self.info[MPMediaItemPropertyArtwork] = MPMediaItemArtwork(boundsSize: image.size) { _ in image }
        DynamicIsland.shared.setArt(image)
        self.dockImage = dockArt
        self.refreshDockIcon()
        MPNowPlayingInfoCenter.default().nowPlayingInfo = self.info
      }
    }
  }
}

/// Cuts album art into the macOS app-icon shape for the Dock. The mask is
/// the bundled app icon itself — compiled from Assets.xcassets into
/// AppIcon.icns — so the artwork gets exactly the squircle silhouette,
/// anti-aliased edge and canvas size of the real icon instead of an
/// independently guessed rounded rectangle. The mask is loaded once and
/// reused; the artwork render runs once per cover, on the same background
/// queue that fetches it.
enum DockArt {
  /// Matches the icon's largest representation; the Dock scales down.
  static let canvasSize = 1024

  private static let maskLock = NSLock()
  private static var mask: CGImage?
  private static var maskTried = false

  /// The app icon's best representation at canvas size, loaded once. Nil
  /// when the bundle has no loadable icon.
  private static func iconMask() -> CGImage? {
    maskLock.lock()
    defer { maskLock.unlock() }
    if !maskTried {
      maskTried = true
      var image: NSImage?
      // The compiled bundle icon, not NSApp.applicationIconImage or the
      // applicationIconName image, both of which the Dock artwork itself
      // overrides while playing.
      let iconName =
        (Bundle.main.object(forInfoDictionaryKey: "CFBundleIconFile") as? String)
        .flatMap { $0.isEmpty ? nil : $0 } ?? "AppIcon"
      if let path = Bundle.main.path(forResource: iconName, ofType: "icns") {
        image = NSImage(contentsOfFile: path)
      }
      if let image = image {
        var rect = CGRect(origin: .zero, size: CGSize(width: canvasSize, height: canvasSize))
        mask = image.cgImage(forProposedRect: &rect, context: nil, hints: nil)
      }
    }
    return mask
  }

  /// Artwork aspect-filled and center-cropped onto the icon canvas, then
  /// clipped to the icon's alpha silhouette with destination-in blending.
  /// Nil when the mask or the artwork can't be rendered; callers treat that
  /// as "no Dock art" and fall back to the default icon.
  static func makeImage(artwork: NSImage) -> NSImage? {
    guard let mask = iconMask() else { return nil }
    let size = canvasSize
    var proposed = CGRect(origin: .zero, size: CGSize(width: size, height: size))
    guard let art = artwork.cgImage(forProposedRect: &proposed, context: nil, hints: nil),
      art.width > 0, art.height > 0
    else { return nil }
    guard let ctx = CGContext(
      data: nil, width: size, height: size, bitsPerComponent: 8, bytesPerRow: 0,
      space: CGColorSpaceCreateDeviceRGB(),
      bitmapInfo: CGImageAlphaInfo.premultipliedLast.rawValue)
    else { return nil }
    ctx.interpolationQuality = .high
    let scale = max(CGFloat(size) / CGFloat(art.width), CGFloat(size) / CGFloat(art.height))
    let width = CGFloat(art.width) * scale, height = CGFloat(art.height) * scale
    ctx.saveGState()
    ctx.clip(to: CGRect(x: 0, y: 0, width: size, height: size))
    ctx.draw(
      art,
      in: CGRect(
        x: (CGFloat(size) - width) / 2, y: (CGFloat(size) - height) / 2,
        width: width, height: height))
    ctx.restoreGState()
    ctx.setBlendMode(.destinationIn)
    ctx.draw(mask, in: CGRect(x: 0, y: 0, width: size, height: size))
    guard let out = ctx.makeImage() else { return nil }
    return NSImage(cgImage: out, size: NSSize(width: size, height: size))
  }
}

/// System-wide global hotkeys via Carbon RegisterEventHotKey (works in background
/// without requiring Accessibility permissions).
final class GlobalHotkeys {
  static let shared = GlobalHotkeys()
  private static let signature: OSType = 0x5950_4D48  // 'YPMH'

  weak var mainWindow: NSWindow?
  private var channel: FlutterMethodChannel?
  private var handlerRef: EventHandlerRef?
  private var hotKeyRefs: [EventHotKeyRef] = []
  private var idToAction: [UInt32: String] = [:]
  private var nextId: UInt32 = 1

  func attach(_ channel: FlutterMethodChannel) {
    self.channel = channel
    installHandlerIfNeeded()
    channel.setMethodCallHandler { [weak self] call, result in
      guard let self = self else { return result(nil) }
      switch call.method {
      case "register":
        let args = call.arguments as? [String: Any]
        let enabled = args?["enabled"] as? Bool ?? false
        let bindings = args?["bindings"] as? [[String: Any]] ?? []
        let failed = self.register(enabled: enabled, bindings: bindings)
        result(failed)
      case "unregisterAll":
        self.unregisterAll()
        result(nil)
      default:
        result(FlutterMethodNotImplemented)
      }
    }
  }

  private func installHandlerIfNeeded() {
    guard handlerRef == nil else { return }
    var spec = EventTypeSpec(
      eventClass: OSType(kEventClassKeyboard),
      eventKind: UInt32(kEventHotKeyPressed))
    InstallEventHandler(
      GetApplicationEventTarget(),
      { _, event, _ -> OSStatus in
        guard let event = event else { return OSStatus(eventNotHandledErr) }
        var hkId = EventHotKeyID()
        let status = GetEventParameter(
          event,
          EventParamName(kEventParamDirectObject),
          EventParamType(typeEventHotKeyID),
          nil,
          MemoryLayout<EventHotKeyID>.size,
          nil,
          &hkId)
        guard status == noErr, hkId.signature == GlobalHotkeys.signature else {
          return OSStatus(eventNotHandledErr)
        }
        GlobalHotkeys.shared.handlePressed(id: hkId.id)
        return noErr
      },
      1,
      &spec,
      nil,
      &handlerRef)
  }

  private func handlePressed(id: UInt32) {
    guard let action = idToAction[id] else { return }
    DispatchQueue.main.async { [weak self] in
      if action == "search" {
        NSApp.activate(ignoringOtherApps: true)
        self?.mainWindow?.makeKeyAndOrderFront(nil)
      }
      self?.channel?.invokeMethod("trigger", arguments: action)
    }
  }

  func unregisterAll() {
    for ref in hotKeyRefs {
      UnregisterEventHotKey(ref)
    }
    hotKeyRefs.removeAll()
    idToAction.removeAll()
  }

  private func register(enabled: Bool, bindings: [[String: Any]]) -> [String] {
    unregisterAll()
    guard enabled else { return [] }
    var failed: [String] = []
    for item in bindings {
      guard let actionId = item["id"] as? String,
        let keyName = item["key"] as? String,
        let vk = Self.virtualKeyCode(for: keyName)
      else {
        if let actionId = item["id"] as? String { failed.append(actionId) }
        continue
      }
      var mods: UInt32 = 0
      if item["ctrl"] as? Bool == true { mods |= UInt32(controlKey) }
      if item["alt"] as? Bool == true { mods |= UInt32(optionKey) }
      if item["shift"] as? Bool == true { mods |= UInt32(shiftKey) }
      if item["meta"] as? Bool == true { mods |= UInt32(cmdKey) }
      guard mods != 0 else {
        failed.append(actionId)
        continue
      }
      let numId = nextId
      nextId = nextId == UInt32.max ? 1 : nextId + 1
      let hkId = EventHotKeyID(signature: Self.signature, id: numId)
      var ref: EventHotKeyRef?
      let status = RegisterEventHotKey(vk, mods, hkId, GetApplicationEventTarget(), 0, &ref)
      if status == noErr, let ref = ref {
        hotKeyRefs.append(ref)
        idToAction[numId] = actionId
      } else {
        failed.append(actionId)
      }
    }
    return failed
  }

  private static func virtualKeyCode(for key: String) -> UInt32? {
    let map: [String: Int] = [
      "A": kVK_ANSI_A, "B": kVK_ANSI_B, "C": kVK_ANSI_C, "D": kVK_ANSI_D,
      "E": kVK_ANSI_E, "F": kVK_ANSI_F, "G": kVK_ANSI_G, "H": kVK_ANSI_H,
      "I": kVK_ANSI_I, "J": kVK_ANSI_J, "K": kVK_ANSI_K, "L": kVK_ANSI_L,
      "M": kVK_ANSI_M, "N": kVK_ANSI_N, "O": kVK_ANSI_O, "P": kVK_ANSI_P,
      "Q": kVK_ANSI_Q, "R": kVK_ANSI_R, "S": kVK_ANSI_S, "T": kVK_ANSI_T,
      "U": kVK_ANSI_U, "V": kVK_ANSI_V, "W": kVK_ANSI_W, "X": kVK_ANSI_X,
      "Y": kVK_ANSI_Y, "Z": kVK_ANSI_Z,
      "0": kVK_ANSI_0, "1": kVK_ANSI_1, "2": kVK_ANSI_2, "3": kVK_ANSI_3,
      "4": kVK_ANSI_4, "5": kVK_ANSI_5, "6": kVK_ANSI_6, "7": kVK_ANSI_7,
      "8": kVK_ANSI_8, "9": kVK_ANSI_9,
      "Space": kVK_Space,
      "ArrowUp": kVK_UpArrow, "ArrowDown": kVK_DownArrow,
      "ArrowLeft": kVK_LeftArrow, "ArrowRight": kVK_RightArrow,
      "F1": kVK_F1, "F2": kVK_F2, "F3": kVK_F3, "F4": kVK_F4,
      "F5": kVK_F5, "F6": kVK_F6, "F7": kVK_F7, "F8": kVK_F8,
      "F9": kVK_F9, "F10": kVK_F10, "F11": kVK_F11, "F12": kVK_F12,
      "Minus": kVK_ANSI_Minus, "Equal": kVK_ANSI_Equal,
      "BracketLeft": kVK_ANSI_LeftBracket, "BracketRight": kVK_ANSI_RightBracket,
      "Semicolon": kVK_ANSI_Semicolon, "Quote": kVK_ANSI_Quote,
      "Comma": kVK_ANSI_Comma, "Period": kVK_ANSI_Period, "Slash": kVK_ANSI_Slash,
    ]
    guard let code = map[key] else { return nil }
    return UInt32(code)
  }
}

/// System notifications for track changes via UserNotifications.
/// Silent banners using a fixed identifier so consecutive track changes
/// replace the previous notification instead of stacking.
final class TrackNotifications: NSObject, UNUserNotificationCenterDelegate {
  static let shared = TrackNotifications()

  weak var mainWindow: NSWindow?
  private var channel: FlutterMethodChannel?
  private var pending: [String: Any]?

  private var available: Bool {
    Bundle.main.bundleURL.pathExtension == "app" && Bundle.main.bundleIdentifier != nil
  }

  func attach(_ channel: FlutterMethodChannel) {
    self.channel = channel
    if available {
      UNUserNotificationCenter.current().delegate = self
    }
    channel.setMethodCallHandler { [weak self] call, result in
      guard let self = self else { return result(nil) }
      switch call.method {
      case "show":
        if let args = call.arguments as? [String: Any] {
          self.show(args)
        }
        result(nil)
      default:
        result(FlutterMethodNotImplemented)
      }
    }
  }

  private func show(_ args: [String: Any]) {
    guard available else { return }
    let title = (args["title"] as? String ?? "").trimmingCharacters(in: .whitespacesAndNewlines)
    guard !title.isEmpty else { return }

    let center = UNUserNotificationCenter.current()
    center.getNotificationSettings { [weak self] settings in
      guard let self = self else { return }
      switch settings.authorizationStatus {
      case .authorized, .provisional:
        self.deliver(args, center: center)
      case .notDetermined:
        DispatchQueue.main.async {
          self.pending = args
        }
        center.requestAuthorization(options: [.alert]) { [weak self] granted, _ in
          guard let self = self, granted else { return }
          DispatchQueue.main.async {
            guard let next = self.pending else { return }
            self.pending = nil
            self.deliver(next, center: center)
          }
        }
      default:
        break
      }
    }
  }

  private func deliver(_ args: [String: Any], center: UNUserNotificationCenter) {
    let id = (args["id"] as? String).flatMap { $0.isEmpty ? nil : $0 } ?? "yesplaymusic.track_change"
    let title = (args["title"] as? String ?? "").trimmingCharacters(in: .whitespacesAndNewlines)
    guard !title.isEmpty else { return }
    let body = (args["body"] as? String ?? "").trimmingCharacters(in: .whitespacesAndNewlines)

    let content = UNMutableNotificationContent()
    content.title = title
    if !body.isEmpty {
      content.body = body
    }
    content.sound = nil

    if let artworkPath = args["artworkPath"] as? String, !artworkPath.isEmpty {
      if let attachment = Self.makeAttachment(from: artworkPath) {
        content.attachments = [attachment]
      }
    }

    let request = UNNotificationRequest(identifier: id, content: content, trigger: nil)
    center.add(request, withCompletionHandler: nil)
  }

  /// UNNotificationAttachment moves the given file into the system store, so
  /// always copy the cover into a unique temp file first.
  private static func makeAttachment(from path: String) -> UNNotificationAttachment? {
    let source = URL(fileURLWithPath: path)
    let fm = FileManager.default
    guard fm.fileExists(atPath: source.path) else { return nil }
    let ext = source.pathExtension.isEmpty ? "jpg" : source.pathExtension
    let temp = fm.temporaryDirectory.appendingPathComponent("ypm-notif-\(UUID().uuidString).\(ext)")
    do {
      try fm.copyItem(at: source, to: temp)
      return try UNNotificationAttachment(identifier: "cover", url: temp, options: nil)
    } catch {
      try? fm.removeItem(at: temp)
      return nil
    }
  }

  func userNotificationCenter(
    _ center: UNUserNotificationCenter,
    willPresent notification: UNNotification,
    withCompletionHandler completionHandler: @escaping (UNNotificationPresentationOptions) -> Void
  ) {
    completionHandler([.banner, .list])
  }

  func userNotificationCenter(
    _ center: UNUserNotificationCenter,
    didReceive response: UNNotificationResponse,
    withCompletionHandler completionHandler: @escaping () -> Void
  ) {
    DispatchQueue.main.async { [weak self] in
      NSApp.activate(ignoringOtherApps: true)
      self?.mainWindow?.makeKeyAndOrderFront(nil)
      completionHandler()
    }
  }
}
