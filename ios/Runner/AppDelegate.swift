import AVFoundation
import Flutter
import MediaPlayer
import UIKit
import WebKit

@main
@objc class AppDelegate: FlutterAppDelegate, FlutterImplicitEngineDelegate {
  override func application(
    _ application: UIApplication,
    didFinishLaunchingWithOptions launchOptions: [UIApplication.LaunchOptionsKey: Any]?
  ) -> Bool {
    do {
      let session = AVAudioSession.sharedInstance()
      try session.setCategory(.playback, mode: .default)
      try session.setActive(true)
    } catch {
      NSLog("AVAudioSession setup failed: \(error)")
    }
    return super.application(application, didFinishLaunchingWithOptions: launchOptions)
  }

  func didInitializeImplicitFlutterEngine(_ engineBridge: FlutterImplicitEngineBridge) {
    GeneratedPluginRegistrant.register(with: engineBridge.pluginRegistry)

    let messenger = engineBridge.applicationRegistrar.messenger()

    let systemChannel = FlutterMethodChannel(
      name: "yesplaymusic/system",
      binaryMessenger: messenger
    )
    systemChannel.setMethodCallHandler { call, result in
      if call.method == "openExternal",
         let target = call.arguments as? String,
         let url = URL(string: target) {
        DispatchQueue.main.async {
          UIApplication.shared.open(url, options: [:], completionHandler: nil)
        }
        result(nil)
      } else {
        result(FlutterMethodNotImplemented)
      }
    }

    IOSMediaSession.shared.attach(
      FlutterMethodChannel(name: "yesplaymusic/media", binaryMessenger: messenger)
    )

    let signInChannel = FlutterMethodChannel(
      name: "yesplaymusic/websignin",
      binaryMessenger: messenger
    )
    signInChannel.setMethodCallHandler { call, result in
      guard call.method == "open",
            let a = call.arguments as? [String: Any],
            let url = URL(string: a["url"] as? String ?? ""),
            let of = URL(string: a["cookiesOf"] as? String ?? ""),
            let until = a["until"] as? [String], !until.isEmpty
      else {
        result(FlutterMethodNotImplemented)
        return
      }
      DispatchQueue.main.async {
        IOSWebSignIn.present(
          url: url,
          cookiesOf: of,
          until: Set(until),
          userAgent: a["userAgent"] as? String,
          title: a["title"] as? String ?? "",
          result: result
        )
      }
    }
  }
}

private final class IOSMediaSession {
  static let shared = IOSMediaSession()

  private var channel: FlutterMethodChannel?
  private var attachedCommands = false
  private var currentArtKey: String = ""
  private var currentArtwork: MPMediaItemArtwork?

  func attach(_ channel: FlutterMethodChannel) {
    self.channel = channel
    setupRemoteCommands()
    channel.setMethodCallHandler { [weak self] call, result in
      guard let self = self else { return result(nil) }
      if call.method == "update", let args = call.arguments as? [String: Any] {
        self.update(args)
        result(nil)
      } else {
        result(FlutterMethodNotImplemented)
      }
    }
  }

  private func setupRemoteCommands() {
    guard !attachedCommands else { return }
    attachedCommands = true
    let center = MPRemoteCommandCenter.shared()
    center.playCommand.addTarget { [weak self] _ in
      self?.channel?.invokeMethod("play", arguments: nil)
      return .success
    }
    center.pauseCommand.addTarget { [weak self] _ in
      self?.channel?.invokeMethod("pause", arguments: nil)
      return .success
    }
    center.togglePlayPauseCommand.addTarget { [weak self] _ in
      self?.channel?.invokeMethod("toggle", arguments: nil)
      return .success
    }
    center.nextTrackCommand.addTarget { [weak self] _ in
      self?.channel?.invokeMethod("next", arguments: nil)
      return .success
    }
    center.previousTrackCommand.addTarget { [weak self] _ in
      self?.channel?.invokeMethod("previous", arguments: nil)
      return .success
    }
    center.changePlaybackPositionCommand.addTarget { [weak self] event in
      guard let e = event as? MPChangePlaybackPositionCommandEvent else { return .commandFailed }
      self?.channel?.invokeMethod("seek", arguments: e.positionTime)
      return .success
    }
  }

  private func update(_ args: [String: Any]) {
    var info: [String: Any] = [
      MPMediaItemPropertyTitle: args["title"] as? String ?? "",
      MPMediaItemPropertyArtist: args["artist"] as? String ?? "",
      MPMediaItemPropertyAlbumTitle: args["album"] as? String ?? "",
      MPMediaItemPropertyPlaybackDuration: args["duration"] as? Double ?? 0,
      MPNowPlayingInfoPropertyElapsedPlaybackTime: args["position"] as? Double ?? 0,
      MPNowPlayingInfoPropertyPlaybackRate: (args["playing"] as? Bool ?? false) ? 1.0 : 0.0,
    ]

    if let art = args["art"] as? String, !art.isEmpty {
      if art != currentArtKey {
        currentArtKey = art
        currentArtwork = nil
        loadArtwork(art)
      }
    }
    if let artwork = currentArtwork {
      info[MPMediaItemPropertyArtwork] = artwork
    }
    MPNowPlayingInfoCenter.default().nowPlayingInfo = info
  }

  private func loadArtwork(_ art: String) {
    let applyImage: (UIImage?) -> Void = { [weak self] image in
      guard let self = self, let image = image, self.currentArtKey == art else { return }
      let artwork = MPMediaItemArtwork(boundsSize: image.size) { _ in image }
      DispatchQueue.main.async {
        guard self.currentArtKey == art else { return }
        self.currentArtwork = artwork
        var info = MPNowPlayingInfoCenter.default().nowPlayingInfo ?? [:]
        info[MPMediaItemPropertyArtwork] = artwork
        MPNowPlayingInfoCenter.default().nowPlayingInfo = info
      }
    }

    if art.hasPrefix("/") {
      DispatchQueue.global(qos: .utility).async {
        applyImage(UIImage(contentsOfFile: art))
      }
    } else if let url = URL(string: art) {
      URLSession.shared.dataTask(with: url) { data, _, _ in
        applyImage(data.flatMap { UIImage(data: $0) })
      }.resume()
    }
  }
}

private final class IOSWebSignIn: UIViewController, WKHTTPCookieStoreObserver,
  UIAdaptivePresentationControllerDelegate
{
  private static weak var current: IOSWebSignIn?

  private let target: URL
  private let until: Set<String>
  private let webView: WKWebView
  private var result: FlutterResult?

  static func present(
    url: URL,
    cookiesOf: URL,
    until: Set<String>,
    userAgent: String?,
    title: String,
    result: @escaping FlutterResult
  ) {
    if current != nil {
      result(FlutterError(code: "busy", message: "another sign-in window is open", details: nil))
      return
    }
    guard let root = topViewController() else {
      result(FlutterError(code: "unavailable", message: "no root view controller", details: nil))
      return
    }
    let vc = IOSWebSignIn(
      url: url, cookiesOf: cookiesOf, until: until, userAgent: userAgent, title: title,
      result: result
    )
    current = vc
    let nav = UINavigationController(rootViewController: vc)
    nav.presentationController?.delegate = vc
    root.present(nav, animated: true)
  }

  private static func topViewController() -> UIViewController? {
    let scenes = UIApplication.shared.connectedScenes.compactMap { $0 as? UIWindowScene }
    let window = scenes.flatMap { $0.windows }.first(where: { $0.isKeyWindow })
      ?? scenes.flatMap { $0.windows }.first
    var top = window?.rootViewController
    while let presented = top?.presentedViewController {
      top = presented
    }
    return top
  }

  init(
    url: URL,
    cookiesOf: URL,
    until: Set<String>,
    userAgent: String?,
    title: String,
    result: @escaping FlutterResult
  ) {
    self.target = cookiesOf
    self.until = until
    self.result = result
    let config = WKWebViewConfiguration()
    config.websiteDataStore = .nonPersistent()
    self.webView = WKWebView(frame: .zero, configuration: config)
    if let ua = userAgent, !ua.isEmpty {
      self.webView.customUserAgent = ua
    }
    super.init(nibName: nil, bundle: nil)
    self.title = title
    config.websiteDataStore.httpCookieStore.add(self)
    webView.load(URLRequest(url: url))
  }

  @available(*, unavailable)
  required init?(coder: NSCoder) {
    fatalError("init(coder:) has not been implemented")
  }

  override func viewDidLoad() {
    super.viewDidLoad()
    navigationItem.leftBarButtonItem = UIBarButtonItem(
      barButtonSystemItem: .cancel, target: self, action: #selector(cancelTapped)
    )
    webView.frame = view.bounds
    webView.autoresizingMask = [.flexibleWidth, .flexibleHeight]
    view.addSubview(webView)
  }

  @objc private func cancelTapped() {
    finish(error: FlutterError(code: "cancelled", message: "sign-in cancelled", details: nil))
  }

  func presentationControllerDidDismiss(_ presentationController: UIPresentationController) {
    finish(error: FlutterError(code: "cancelled", message: "sign-in cancelled", details: nil))
  }

  func cookiesDidChange(in cookieStore: WKHTTPCookieStore) {
    cookieStore.getAllCookies { [weak self] cookies in
      guard let self = self, self.result != nil else { return }
      let host = self.target.host?.lowercased() ?? ""
      let matching = cookies.filter { cookie in
        let domain = cookie.domain.lowercased().trimmingCharacters(in: CharacterSet(charactersIn: "."))
        return host == domain || host.hasSuffix("." + domain)
      }
      let names = Set(matching.map { $0.name })
      guard self.until.isSubset(of: names) else { return }
      let header = matching.map { "\($0.name)=\($0.value)" }.joined(separator: "; ")
      self.finish(cookie: header)
    }
  }

  private func finish(cookie: String? = nil, error: FlutterError? = nil) {
    guard let cb = result else { return }
    result = nil
    webView.configuration.websiteDataStore.httpCookieStore.remove(self)
    DispatchQueue.main.async {
      if self.presentingViewController != nil {
        self.dismiss(animated: true)
      }
      if let error = error {
        cb(error)
      } else {
        cb(cookie ?? "")
      }
    }
  }
}
