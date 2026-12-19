# 更新日志

格式参考 [Keep a Changelog](https://keepachangelog.com/zh-CN/1.1.0/)，版本号遵循 [语义化版本](https://semver.org/lang/zh-CN/)。

## [Unreleased]

## [3.2.0] - 未发布 / Unreleased

- 桌面应用从 Flutter 迁移到 Go，使用原生界面工具包 [MyGo](https://github.com/egoist/mygo)。首次启动从 3.0 / 3.1 自动导入设置（含音量和静音）、播放队列、搜索记录、插件及其登录状态，已缓存的歌曲在后台导入。 / The desktop app moves from Flutter to Go using the [MyGo](https://github.com/egoist/mygo) native UI toolkit. On first launch it imports settings (including volume and mute), the play queue, search history, plugins and their sign-ins from 3.0 or 3.1, then imports cached songs in the background.
- 官方 macOS、Windows 版沿用安装包命名和安装位置，可用内置更新器从 3.0 / 3.1 升级；Linux 仍在「设置 → 关于」提示新版本。 / Official macOS and Windows builds keep the package names and install locations and support upgrades from 3.0 and 3.1 through the built-in updaters. Linux continues to show updates in Settings → About.
- macOS 最低要求为 macOS 13，支持 Apple Silicon 和 Intel；macOS 12 上的 3.1 不会收到这次更新。Windows 继续支持 Windows 10 / 11（x64、ARM64）。Linux（x64、ARM64）需要 `libmpv.so.2`（Ubuntu 包名为 `libmpv2`）和 GTK 4.14 或更新版本（Ubuntu 24.04 起），插件网页登录另需 WebKitGTK 6.0。 / macOS now requires version 13 or later on Apple Silicon and Intel. The updater will skip 3.1 installations on macOS 12. Windows 10 and 11 remain supported on x64 and ARM64. Linux builds for x64 and ARM64 require `libmpv.so.2` (`libmpv2` on Ubuntu) and GTK 4.14 or later (Ubuntu 24.04 onward). Plugin web sign-in also requires WebKitGTK 6.0.
- macOS 安装包改用从锁定的上游源码构建的 libmpv 0.42.0，支持 CoreAudio 和 HTTPS。应用附带第三方许可声明，发布资产增加对应的 libmpv 源码归档（含依赖源码和构建脚本）。 / macOS packages now bundle libmpv 0.42.0 built from pinned upstream sources, with CoreAudio and HTTPS support. The app includes third-party notices, and the release assets include a matching libmpv source archive with dependency sources and build scripts. (#2706)
- 音乐库「艺人」改为圆形头像卡片，去除重复艺人并按需加载头像。本地音乐库显示全部歌曲的艺人；插件音乐源只显示已关注的艺人。 / The Library Artists tab uses cards with round portraits, deduplicates artists and loads artwork on demand. It lists artists from all local tracks in the local library and followed artists for plugin sources.
- 插件兼容性：音乐源需提供 `followedArtists` 才会显示「艺人」页签，关注按钮还需 `followArtist`。`library({kind: "artists"})` 已停止使用。 / Plugin compatibility: music sources need `followedArtists` to show the Artists tab and `followArtist` as well for follow buttons. The app no longer calls `library({kind: "artists"})`.
- 本地音乐库可在「设置 → 外观」开启「文件夹」页签，按一级文件夹浏览、播放或随机播放。 / Enable the Folders tab in Settings → Appearance to browse, play or shuffle top-level folders in the local library.
- 「设置 → 歌词」可选择主歌词字体并预览，也可选择独立的歌词插件。歌词插件可通过 `lookupLyrics` 提供 TTML、YRC、QRC、LRC / ELRC 或纯文本。 / Settings → Lyrics offers a main lyric font picker with a preview and a choice of independent lyrics provider. Providers can return TTML, YRC, QRC, LRC / ELRC or plain text through `lookupLyrics`.
- 「设置 → 通用 → 歌词」可选择仅原文、原文与译文（默认）或仅译文，适用于「正在播放」和底部播放栏。仅译文模式下，某行没有译文时显示该行原文。 / Settings → General → Lyrics lets you show the original only, original and translation (default), or translation only in Now Playing and the player bar. In translation-only mode, a line without a translation shows the original. (#2707)
- 歌曲和专辑可根据音乐源提供的内容分级显示 E 标记；「正在播放」的「更多」菜单加入歌曲操作。 / Tracks and albums can show an E badge based on the source's content rating. The Now Playing More menu now includes track actions.
- 不可播放的歌曲会置灰，新建播放队列时会过滤，播放过程中遇到也会跳过。只读音乐源的收藏按钮会提示操作不可用，收藏状态保持原样。 / Unavailable tracks are dimmed, filtered out when building queues and skipped during playback. Like buttons for read-only music sources explain that the action is unavailable and preserve the current state.
- 已开始播放的 HTTP(S) 音频渐进下载若确认响应体被截短并导致提前结束，应用可额外重开一次，从原位置恢复并保留队列及暂停或拖动进度的操作。再次失败会报告错误并停留在该曲目。 / If progressive HTTP(S) audio has started playing and ends early because the response body was confirmed to be truncated, the app can reopen it once, resume from the saved position, and preserve the queue and any pause or seek action. If recovery fails, it reports the error and stays on that track. (#2708)
- 音乐源插件可用 `expiresAt`（Unix 毫秒时间戳）声明 HTTP(S) 播放地址的过期时间。切歌时才打开带期限的地址。开播或跳转前如果地址已过期，应用可使用同一次恢复机会向插件获取新地址和请求头，并从原位置继续。HTTP 状态码本身不会触发续签，已打开的连接和完整缓存可继续播放。 / Source plugins can declare HTTP(S) stream URL expiry using `expiresAt` (Unix time in milliseconds). Time-limited URLs open at track handoff. If a URL has expired before opening or seeking, the app can use the same single recovery attempt to fetch a fresh URL and headers and resume from the saved position. HTTP status codes alone do not trigger renewal. Already-open connections and complete cached files can keep playing. (#2710)
- 音量滚轮每个滚动事件固定调整 5%，触控板仍可连续调节。插件可通过 `playEnded` 获取每次播放结束时的实际收听时长，拖动进度不会计入。 / Volume changes by five percentage points per mouse-wheel event, while touchpad adjustments remain continuous. Plugins can use `playEnded` to receive the final listening time for each play, excluding seeks.
- 新增「显示主窗口」全局快捷键，可在设置中分配；macOS 灵动岛可选择跟随主显示器或优先显示在刘海屏上。 / A global Show Main Window shortcut can be assigned in Settings. On macOS, the Dynamic Island can follow the primary display or prefer a notched display.
- macOS 的 ⌘W 和 Windows / Linux 的 Ctrl+W 与窗口关闭按钮行为一致，遵循后台运行设置；macOS 优先关闭最前方的登录窗口。主窗口会调整到屏幕工作区内，避免标题栏移出屏幕。 / The close shortcut (⌘W on macOS, Ctrl+W on Windows and Linux) behaves like the window close button and honors the background-running setting. On macOS it closes a frontmost sign-in window first. The main window fits the display's work area so the title bar stays reachable.
- Linux 支持系统托盘菜单，可显示窗口和控制播放。Windows 重复启动会唤回已有窗口，安装更新或卸载时会退出安装目录中的应用实例。 / Linux supports a system tray menu for restoring the window and controlling playback. On Windows, a second launch brings back the existing window, and the installer or uninstaller stops the copy running from the installation folder.
- 插件安装菜单整理了本地安装入口，诊断日志以可复制的纯文本显示；应用会按显示大小选用插件提供的封面规格。 / The plugin install menu groups local install options, diagnostics appear as copyable plain text, and the app picks from plugin-provided artwork sizes to suit the display size.
- 插件可请求播放控制权限。经插件声明并由用户单独授权后，插件只能播放或暂停当前曲目。授权默认关闭，撤销后先前排队的请求会失效。 / Plugins can request playback control. A plugin must declare the permission and receive a separate user grant to play or pause the current track. The grant is off by default, and revoking it invalidates queued requests. (#2709)
- 官网补齐 7 种语言，并在下载区提供可复制的 Homebrew、WinGet 和 Flatpak 安装命令。 / The website adds seven languages and provides copyable Homebrew, WinGet and Flatpak commands in the download section.

## [3.1.1] - 2026-12-01

- macOS 播放时 Dock 图标显示当前封面，裁成和应用图标一致的圆角形状；暂停或没有封面时恢复应用图标，可在设置里关闭。 / macOS: the Dock icon shows the current cover while playing, cut into the app-icon shape; pausing or missing artwork restores the app icon, and it can be turned off in Settings.
- 界面和官网新增 8 种语言：印尼语、意大利语、荷兰语、波兰语、葡萄牙语、泰语、土耳其语、越南语。 / 8 new interface and website languages: Indonesian, Italian, Dutch, Polish, Portuguese, Thai, Turkish and Vietnamese.
- 新增 Windows ARM64 安装包和便携包，提供独立自动更新通道。 / New Windows ARM64 installer and portable package with its own update channel.
- 预载扩大到队列后面 3 首的完整音频（正在播放的优先），并为之后 5 首提前准备歌词和封面取色，连续切歌更快。 / Prefetching expanded to full audio for the next 3 queue tracks (the playing track first), plus lyrics and cover colors for the next 5, so rapid skipping is faster.
- 「关闭窗口后继续在后台运行」改为默认开启；之前手动关过的设置保持不变。 / "Keep running after closing window" is now on by default; existing users who turned it off keep it off.
- macOS 用 macOS SDK 27 构建，采用新版系统窗口样式。 / macOS builds now link against macOS SDK 27 and use the new system window appearance.
- 侧边栏图标改为半透明，在专辑页能透出底下的封面颜色。 / Sidebar navigation icons are translucent and pick up the cover color underneath on album pages.
- 评论区收窄到 570，评论数在拥挤时省略，「写评论」按钮始终对齐内容右缘。 / Comments narrow to 570; the count ellipsizes when tight and the Write Comment button always aligns with the content's right edge.
- 修复菜单里用真实鼠标点击条目没有反应的问题。 / Fixed menu rows not responding to real mouse clicks.
- 修复换歌时系统「正在播放」短暂保留上一张封面的问题。 / Fixed Now Playing briefly keeping the previous cover after a track change.
- 修复本地艺人名里不带空格的斜杠被错误拆分的问题。 / Fixed slashes without spaces in local artist names being split incorrectly.
- 修复非中文官网使用中文字体和标题间距的问题。 / Fixed non-Chinese landing pages falling back to Chinese fonts and heading spacing.

## [3.1.0] - 2026-12-01

- 无缝播放：本地或已缓存到本地的歌曲在结尾前提前接上下一首，换曲不再有间隙。 / Gapless playback: local or fully cached tracks hand off to the next one before they end.
- 音量均衡（ReplayGain）：关闭 / 按单曲 / 按专辑 / 智能四档，需要文件里的 ReplayGain 标签或插件提供的响度信息。 / Volume normalization (ReplayGain): Off, Per Track, Per Album or Smart, using file tags or plugin-provided loudness info.
- 睡眠定时：正在播放页「更多」菜单里设置时长或「播完当前这首」，结束前 20 秒淡出。 / Sleep timer in the Now Playing "more" menu, with "after current track" and a 20-second fade out.
- 均衡器：设置里的 10 段均衡器，带预设，实时生效。 / 10-band equalizer in Settings with presets, applied live.
- 单曲循环：循环按钮按 关闭 → 列表循环 → 单曲循环 切换。 / Repeat-one: the repeat button cycles Off → All → One.
- 灵动岛（macOS）：刘海处显示正在播放和实时频谱，悬停展开控制，可在设置里关闭；播放条改为跟随音乐跳动的六段实时频谱。 / Dynamic Island (macOS): shows what's playing around the notch with a live spectrum, hover to expand; playing bars are now a real six-band live spectrum.
- 自定义快捷键：应用内和全局快捷键都可以重映射，带冲突检测，三个平台都支持全局快捷键。 / Customizable in-app and global shortcuts with conflict detection; global shortcuts work on all three platforms.
- 换歌时发送系统通知（带封面、歌名、艺人），默认开启，可在设置里关闭。 / System notification with artwork on track change, on by default, can be disabled in Settings.
- 歌单管理：重命名、删除可编辑歌单，拖拽调整歌单内顺序；歌单、艺人、专辑卡片新增右键菜单；插件歌单可以收藏 / 取消收藏。 / Playlist management: rename and delete editable playlists, drag to reorder, context menus on playlist/artist/album cards, and saving/unsaving plugin playlists.
- 搜索框输入时显示搜索建议；不支持的搜索分类不再显示；音乐库歌曲可按添加时间、标题、艺人、专辑排序及倒序，中文按拼音排列；返回时恢复滚动位置；音乐库默认页面可在设置里选择。 / Search suggestions as you type; unsupported categories hidden; library songs sort by added time, title, artist or album in both directions with pinyin ordering; scroll positions restored on navigation; configurable default library page.
- 缓存管理：设置缓存上限（或不限）、按类别清理（图片 / 音频 / API / 封面取色），Windows 可更换缓存文件夹。 / Cache management: cache limit (or unlimited), per-category clearing (images / audio / API / cover colors), custom cache folder on Windows.
- 记住窗口位置和大小，完全退出后重新打开也会恢复（最大化、全屏、最小化时不会覆盖）。上次所在的显示器拔掉了、分辨率变小或者窗口跑到屏幕外时，自动挪回主屏并缩到放得下。 / Remember the window's position and size across restarts (maximized, full-screen and minimized states don't overwrite it). If its monitor is gone, the resolution shrank or the window ended up off-screen, it moves back onto the primary monitor and shrinks to fit.
- 支持 Intel Mac，提供独立安装包和自动更新。 / Support Intel Macs with a separate installer and automatic updates.
- 新增 Linux ARM64 安装包。 / New Linux ARM64 package.
- Windows：系统媒体控制（SMTC）和媒体键、任务栏缩略图播放按钮、托盘图标菜单、自定义标题栏；「关闭窗口后继续在后台运行」修复并覆盖三个平台（macOS 从 Dock 唤回，Windows 收进托盘，Linux 最小化）。 / Windows: system media controls (SMTC) and media keys, taskbar thumbnail buttons, tray icon menu, custom title bar; "keep running after closing window" fixed on all three platforms.
- Linux：MPRIS 媒体会话（元数据、封面、进度、控制）。 / Linux: MPRIS media session with metadata, artwork, position and controls.
- 听歌上报：插件可以导出 `nowPlaying` 和 `scrobble`，接入 ListenBrainz、Last.fm 这类听歌记录服务。不管歌来自本地还是哪个插件都会上报，规则沿用 Last.fm（听够一半或 4 分钟）。见 [插件开发指南](https://github.com/qier222/YesPlayMusic/blob/main/docs/plugins.md#听歌上报)。 / Scrobbling: plugins can export `nowPlaying` and `scrobble` for any track, following Last.fm's rule (half the track or 4 minutes).
- 官方插件新增 Last.fm（API key 需要 Last.fm Pro 订阅）、ListenBrainz（免费，支持 Koito、Maloja 等自建服务）、Discord（在个人资料上显示正在听的歌）和 WebDAV（播放 NAS、Nextcloud、OpenList / AList 上的音乐）。 / New official plugins: Last.fm (API key requires Last.fm Pro), ListenBrainz (free, supports self-hosted Koito/Maloja), Discord (Rich Presence) and WebDAV (NAS, Nextcloud, OpenList / AList).
- 插件：网页登录支持 Windows（WebView2）和 Linux（WebKitGTK）；每个插件可单独开关自动更新、手动检查更新；支持从本地 .zip 安装和从源目录重新同步；设置弹窗新增「测试连接」（插件导出 `testConnection` 时显示）。 / Plugins: web sign-in on Windows (WebView2) and Linux (WebKitGTK); per-plugin auto-update toggle and manual update check; install from local .zip and re-sync from source folder; Test Connection button in plugin settings.
- 插件 API：导出 `playback` 接收播放状态；新增 `host.ipc`、`host.pid`、`host.files`（存文件并用 `file://` 地址作封面或播放地址）、`host.ui.toast` / `host.ui.dialog`、`host.cache.invalidate()`、只读的播放和歌词桥接 API，以及每个插件的诊断日志。 / Plugin APIs: `playback` events, `host.ipc`, `host.pid`, `host.files`, `host.ui.toast` / `host.ui.dialog`, `host.cache.invalidate()`, read-only player/lyrics bridge APIs, and per-plugin diagnostics logs.
- 修复插件的 `played` 从来没被调用的问题：现在一首歌听够了（同上的规则）会告诉它所属的插件，Jellyfin 等插件的播放记录上报开始生效。 / Fixed plugin `played` never being called: playback-reporting plugins like Jellyfin now work.
- 修复 Linux 在 NVIDIA 等无法使用 glBlitFramebuffer 的驱动上把窗口内容画到左下角的问题，以及 Wayland 多显示器缩放比例不同时在屏幕间拖动窗口后界面异常放大或缩小的问题；并规避 libmpv 在 Lua 线程里的偶发崩溃（上游修复前的临时措施）。 / Fix Linux rendering toward the lower-left on NVIDIA drivers and Wayland multi-monitor scaling glitches; work around occasional libmpv crashes in Lua threads until the upstream fix lands.
- 歌词修复一批：UTF-16 / 大写 .LRC 文件、时间戳解析、`[offset:]` 标签、逐字歌词行首文字、翻译对位、重扫后即时刷新；同名 .lrc 不再被当成字幕加载。 / Lyrics fixes: UTF-16 / uppercase .LRC files, timestamp parsing, `[offset:]` tags, enhanced LRC line starts, translation matching, refresh after rescan; same-name .lrc no longer loaded as subtitles.
- 本地音乐修复一批：无专辑标签的歌曲不再消失、分碟文件夹正确归组、MP3 艺人归属和时长、换封面后缓存更新；本地扫描显示进度、可取消，卡住的网络盘超时跳过。 / Local music fixes: tracks without album tags, disc subfolder grouping, MP3 artist credits and durations, artwork cache refresh; scanning shows progress, can be cancelled, and skips hung network drives.
- 播放修复一批：重启后恢复随机播放前的原始队列、暂停时按「上一首」恢复播放、均衡器滚轮不再连带滚动设置页、Windows 媒体控制正确同步单曲循环。 / Playback fixes: original queue order restored after relaunch, Previous while paused resumes, equalizer wheel no longer scrolls the page, Windows media controls sync repeat-one.
- 其他细节修复若干：快速导航不再出现重复页面、封面颜色加载前不再闪红、长翻译文字不再溢出、窄窗口下设置项不再被挤没、插件更新后图标立即刷新。 / Many smaller fixes: no duplicate pages on rapid navigation, no red flash before cover colors load, no overflowing translations, settings fit narrow windows, plugin icons refresh after updates.
- 性能：大曲库滚动流畅（卡片按需构建、封面按显示尺寸解码）；本地曲库索引持久化、启动即用、增量重扫；长歌词虚拟化；艺人云布局提速数百倍；播放时后台开销降低（频谱共享计算、状态异步落盘、遮住的内容停止绘制）。 / Performance: large libraries scroll smoothly (on-demand cards, display-size decoding); persistent local library index with instant startup and incremental rescans; virtualized long lyrics; artist cloud layout hundreds of times faster; less background overhead while playing.
- 界面改进：正在播放封面改为卡牌式切换动画、背景平滑渐变；列表边缘动态渐隐；主题色和迷你播放器歌词设置重启后保留；启动时不再先闪本地曲库；macOS 中文粗体修正；数字和存储大小按界面语言格式化；繁体中文改用台湾惯用说法。 / UI improvements: card-deck cover transitions with smooth background fades, dynamic scroll edge fades, accent color and mini-player lyric settings persist, no local-library flash on startup, corrected macOS CJK font weights, locale-formatted numbers, Taiwan wording in Traditional Chinese.

## [3.0.0] - 2026-11-24

YesPlayMusic 用 Flutter 重写的第一个版本。

- 支持 macOS（Apple Silicon）、Windows 和 Linux。
- 本地音乐：扫描音乐文件夹，读取标签、封面和歌词。
- 插件：在线音乐源由插件提供，插件在沙箱里运行，能访问哪些网站、能不能启动本机程序都要事先声明。见 [插件开发指南](https://github.com/qier222/YesPlayMusic/blob/main/docs/plugins.md)。
- 插件安装：设置 → 插件 里一键安装官方插件（Jellyfin、Emby、Plex、Subsonic），也可以粘贴 GitHub 仓库、Release 或 .zip 链接安装，或者从本地文件夹安装。
- 插件出错停掉时自动重启一次，还不行就在设置页显示原因。
- 首页、发现页、搜索、专辑、歌手、歌单、评论，由当前音乐源提供。
- 个人主页：账号资料、听歌排行、最常听的艺人和自己创建的歌单（需要插件支持）。
- 音乐库：歌曲、专辑（唱片架）、歌单、艺人（气泡），以及 Coverflow 浏览（专辑、艺人、歌曲）。
- 正在播放：逐行歌词和翻译、播放队列、相似歌曲。
- 预载下一首的播放地址和歌词；听过的在线歌曲缓存到本地，再听不用重新下载。
- 界面语言：简体中文、繁体中文、English、日本語、한국어、Deutsch、Français、Español、Русский。
- 系统「正在播放」和媒体键（macOS），跟随系统代理。
- 键盘快捷键。
- 无障碍：屏幕阅读器能读出按钮、开关和选中状态。
- 自动更新：macOS 和 Windows 自动检查更新、一键安装，Linux 在设置里提示新版本。
- AI 助手（MCP）：让 Claude、Cursor 等 AI Agent 帮你搜歌、播放、管理队列和歌单，在 设置 → MCP 里开启。
- 日志写进本地文件，设置 → 关于 里可以打开。
- 匿名使用统计，可以在 设置 → 关于 里关闭。

[Unreleased]: https://github.com/qier222/YesPlayMusic/compare/v3.2.0...HEAD
[3.2.0]: https://github.com/qier222/YesPlayMusic/compare/v3.1.1...v3.2.0
[3.1.1]: https://github.com/qier222/YesPlayMusic/compare/v3.1.0...v3.1.1
[3.1.0]: https://github.com/qier222/YesPlayMusic/compare/v3.0.0...v3.1.0
[3.0.0]: https://github.com/qier222/YesPlayMusic/releases/tag/v3.0.0
