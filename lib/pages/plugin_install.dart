// Install plugin (Sketch final "v31 / 设置 · 插件 · 安装 1 / 2").
//
// Step one: paste a link (GitHub repo, Release, plugin.json, .zip) or pick a local folder;
// step two lists the origin, requested permissions and provided capabilities; it's only installed into the plugin directory after the user clicks "Install".
// Updating a plugin starts directly at step two.

import 'package:file_selector/file_selector.dart';
import 'package:flutter/widgets.dart';

import '../l10n/l10n.dart';
import '../plugin/installer.dart';
import '../plugin/manifest.dart';
import '../music/source.dart';
import '../state.dart';
import '../theme.dart';
import '../ui.dart';
import 'common.dart';
import 'plugin_ui.dart';

/// Opens the install dialog. With [link], reads it right away (plugin update);
/// with [package], opens directly at the review step (e.g. local sync needing permission confirmation).
void showInstallPlugin(
  BuildContext context, {
  String? link,
  PluginPackage? package,
}) {
  showPluginDialog(
    context,
    builder: (close) =>
        _InstallFlow(link: link, package: package, onClose: close),
  );
}

/// Runs one-click sync for a locally installed plugin: upgrades silently when safe,
/// opens the review dialog when permissions grow or `minAppVersion` blocks it,
/// or prompts to pick a replacement folder when the remembered folder is missing or unreadable.
Future<bool> syncLocalPluginFlow(
  BuildContext context,
  String id,
  String name, {
  String? sourceDir,
  VoidCallback? onBeforeDialog,
  Future<String?> Function()? pickDirectory,
}) async {
  final app = context.appRead;
  final l = context.l10n;
  final overlay = context is StatefulElement && context.state is OverlayState
      ? context.state as OverlayState
      : Overlay.of(context, rootOverlay: true);
  final root = overlay.context;
  try {
    final res = await app.syncLocalPlugin(id, sourceDir: sourceDir);
    switch (res.status) {
      case LocalSyncStatus.synced:
        showToast(L.pluginSyncedToast(name));
        return true;
      case LocalSyncStatus.needsReview:
        onBeforeDialog?.call();
        if (root.mounted) {
          showInstallPlugin(root, package: res.package);
        } else {
          await res.package?.discard();
        }
        return false;
      case LocalSyncStatus.missingSource:
        onBeforeDialog?.call();
        if (!root.mounted) return false;
        final ok = await confirmAction(
          root,
          icon: 'folder',
          title: l.pluginLocalSourceMissingTitle,
          message: l.pluginLocalSourceMissingMessage,
          action: l.pluginChooseFolder,
        );
        if (!ok || !root.mounted) return false;
        final picked =
            await (pickDirectory?.call() ??
                getDirectoryPath(confirmButtonText: l.actionSelect));
        if (picked == null || !root.mounted) return false;
        return await syncLocalPluginFlow(
          root,
          id,
          name,
          sourceDir: picked,
          pickDirectory: pickDirectory,
        );
    }
  } on InstallError catch (e) {
    showToast(e.message);
    return false;
  } catch (e) {
    showToast(L.pluginInstallFailed('$e'));
    return false;
  }
}

class _InstallFlow extends StatefulWidget {
  const _InstallFlow({required this.onClose, this.link, this.package});
  final VoidCallback onClose;
  final String? link;
  final PluginPackage? package;

  @override
  State<_InstallFlow> createState() => _InstallFlowState();
}

class _InstallFlowState extends State<_InstallFlow> {
  late final _url = TextEditingController(text: widget.link ?? '');
  final _focus = FocusNode();
  late PluginPackage? _pkg = widget.package;
  String? _error;
  var _busy = false, _installing = false, _installed = false;
  var _gen = 0; // late results are dropped if closed midway or the link changed

  @override
  void initState() {
    super.initState();
    _url.addListener(() => setState(() {}));
    if (widget.package == null && widget.link != null) _fetch();
  }

  @override
  void dispose() {
    _gen++;
    if (!_installed) _pkg?.discard();
    _url.dispose();
    _focus.dispose();
    super.dispose();
  }

  Future<void> _load(Future<PluginPackage> Function() get) async {
    final gen = ++_gen;
    setState(() {
      _busy = true;
      _error = null;
    });
    try {
      final pkg = await get();
      if (gen != _gen || !mounted) {
        await pkg.discard();
        return;
      }
      setState(() {
        _pkg = pkg;
        _busy = false;
      });
    } on InstallError catch (e) {
      if (gen != _gen || !mounted) return;
      setState(() {
        _error = e.message;
        _busy = false;
      });
    }
  }

  void _fetch() {
    final link = _url.text.trim();
    if (link.isEmpty || _busy) return;
    final app = context.appRead;
    _load(() => app.fetchPluginPackage(link));
  }

  Future<void> _pickFolder() async {
    final app = context.appRead;
    final dir = await getDirectoryPath(
      confirmButtonText: context.l10n.actionSelect,
    );
    if (dir == null || !mounted) return;
    _load(() => app.fetchPluginFolder(dir));
  }

  Future<void> _pickZip() async {
    final app = context.appRead;
    final file = await openFile(
      acceptedTypeGroups: const [
        XTypeGroup(label: 'ZIP', extensions: ['zip']),
      ],
      confirmButtonText: context.l10n.actionSelect,
    );
    if (file == null || !mounted) return;
    _load(() => app.fetchPluginZip(file.path));
  }

  Future<void> _back() async {
    await _pkg?.discard();
    setState(() => _pkg = null);
  }

  Future<void> _install() async {
    final pkg = _pkg;
    if (pkg == null || _installing) return;
    final app = context.appRead;
    final update =
        _installedVersion(app, pkg.manifest) != null &&
        app.pluginIdConflict(pkg) == null;
    final name = pluginTr(pkg.dir, pkg.manifest.info.name);
    setState(() => _installing = true);
    try {
      await app.installPluginPackage(pkg);
      _installed = true;
      showToast(
        update ? L.pluginUpdatedToast(name) : L.pluginInstalledToast(name),
      );
      widget.onClose();
    } catch (e) {
      showToast(L.pluginInstallFailed('$e'));
      if (mounted) setState(() => _installing = false);
    }
  }

  /// Display name of the installed plugin with the same id.
  static String _installedName(AppState app, PluginManifest mf) {
    for (final s in app.plugins) {
      if (s.id == mf.id) return s.tr(s.info.name);
    }
    for (final e in app.disabledPlugins.entries) {
      if (e.value.id == mf.id) return pluginTr(e.key, e.value.info.name);
    }
    return mf.id;
  }

  static String? _installedVersion(AppState app, PluginManifest mf) {
    for (final s in app.plugins) {
      if (s.id == mf.id) return s.info.version;
    }
    for (final d in app.disabledPlugins.values) {
      if (d.id == mf.id) return d.info.version;
    }
    return null;
  }

  @override
  Widget build(BuildContext context) => AnimatedSwitcher(
    duration: const Duration(milliseconds: 160),
    transitionBuilder: fadeOnly,
    child: _pkg == null
        ? SizedBox(key: const ValueKey('link'), width: 400, child: _linkStep())
        : SizedBox(
            key: const ValueKey('review'),
            width: 560,
            child: _review(_pkg!),
          ),
  );

  // ───── Step one: link ─────

  Widget _linkStep() {
    final l = context.l10n;
    final has = _url.text.trim().isNotEmpty;
    return Padding(
      padding: const EdgeInsets.all(32),
      child: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Center(
            child: Container(
              width: 64,
              height: 64,
              alignment: Alignment.center,
              decoration: BoxDecoration(
                shape: BoxShape.circle,
                color: P.dark ? wa(0.08) : ba(0.05),
              ),
              child: _busy ? const Spinner(size: 24) : Ico('link', size: 24),
            ),
          ),
          const SizedBox(height: 20),
          CjkText(
            l.pluginInstallTitle,
            textAlign: TextAlign.center,
            style: ts(20, w: w700),
          ),
          const SizedBox(height: 10),
          CjkText(
            l.pluginInstallPrompt,
            textAlign: TextAlign.center,
            style: ts(14, w: w500, c: P.dark ? wa(0.6) : P.muted, h: 22 / 14),
          ),
          const SizedBox(height: 24),
          FieldShell(
            focus: _focus,
            height: 48,
            child: Row(
              children: [
                Expanded(
                  child: InputBox(
                    controller: _url,
                    focusNode: _focus,
                    autofocus: widget.link == null,
                    placeholder: l.pluginInstallPlaceholder,
                    size: 15,
                    onSubmitted: (_) => _fetch(),
                  ),
                ),
                if (has) ...[
                  const SizedBox(width: 8),
                  Tap(
                    tip: l.actionClear,
                    onTap: () => setState(() {
                      _url.clear();
                      _error = null;
                    }),
                    builder: (_, h, _) =>
                        Ico('close', size: 16, color: h ? P.ink : P.muted),
                  ),
                ],
              ],
            ),
          ),
          const SizedBox(height: 10),
          CjkText(
            _error ?? l.pluginInstallSupportHint,
            style: ts(
              12,
              w: w500,
              c: _error != null ? errorColor : (P.dark ? wa(0.4) : P.faint),
              h: 18 / 12,
            ),
          ),
          const SizedBox(height: 14),
          Container(height: 1, color: P.dark ? wa(0.06) : P.line),
          _sourceRow('folder', l.pluginInstallFromLocal, _pickFolder),
          Container(
            height: 1,
            margin: const EdgeInsets.only(left: 40),
            color: P.dark ? wa(0.06) : P.line,
          ),
          _sourceRow('download', l.pluginInstallFromZip, _pickZip),
          Container(height: 1, color: P.dark ? wa(0.06) : P.line),
          const SizedBox(height: 24),
          Row(
            children: [
              Expanded(
                child: Btn(
                  label: l.actionCancel,
                  size: BtnSize.l,
                  expand: true,
                  onTap: widget.onClose,
                ),
              ),
              const SizedBox(width: 8),
              Expanded(
                child: Btn(
                  label: _busy ? l.pluginReading : l.pluginNextStep,
                  size: BtnSize.l,
                  kind: BtnKind.primary,
                  expand: true,
                  enabled: has && !_busy,
                  onTap: _fetch,
                ),
              ),
            ],
          ),
        ],
      ),
    );
  }

  /// One local-install entry: a quiet settings-style row — muted icon and
  /// label on a transparent background, brightening with a soft tint on hover
  /// (same idiom as the local-music folder rows in Settings).
  Widget _sourceRow(String icon, String label, VoidCallback pick) => Tap(
    onTap: _busy ? null : pick,
    builder: (_, h, _) => AnimatedContainer(
      duration: fast,
      height: 40,
      padding: const EdgeInsets.symmetric(horizontal: 12),
      decoration: squircle(
        8,
        color: h ? (P.dark ? wa(0.06) : ba(0.04)) : const Color(0x00000000),
      ),
      child: Row(
        children: [
          Ico(icon, size: 16, color: h ? P.muted : P.faint),
          const SizedBox(width: 12),
          Expanded(
            child: tx(label, 13, w: w500, c: h ? P.ink : P.muted),
          ),
        ],
      ),
    ),
  );

  // ───── Step two: permissions and capabilities ─────

  Widget _review(PluginPackage pkg) {
    final app = context.app;
    final l = context.l10n;
    final mf = pkg.manifest;
    final installed = _installedVersion(app, mf);
    final conflict = app.pluginIdConflict(pkg);
    final blocked = pkg.blocked;
    final caps = capabilityLabels(pkg.ops, l);
    final release = pkg.release.isNotEmpty
        ? 'Release ${pkg.release}'
              '${pkg.published == null ? '' : l.pluginPublishedAgo(_ago(pkg.published!, l))}'
        : pkg.origin.isEmpty
        ? (pkg.isLocalZip ? l.pluginLocalZip : l.pluginLocalFolder)
        : pkg.source.startsWith('github.com/')
        ? l.pluginLatestCode
        : '';
    final hs = mf.network;
    return Column(
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Padding(
          padding: const EdgeInsets.fromLTRB(32, 32, 32, 0),
          child: PluginDialogHeader(
            manifest: mf,
            dir: pkg.dir,
            onClose: widget.onClose,
            badges: [
              if (installed != null)
                UiBadge(
                  l.pluginInstalledVersion(versionLabel(installed)).trim(),
                ),
            ],
          ),
        ),
        Flexible(
          child: ScrollEdgeFade(
            child: SingleChildScrollView(
              padding: const EdgeInsets.fromLTRB(32, 20, 32, 0),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  Container(
                    height: 44,
                    padding: const EdgeInsets.symmetric(horizontal: 16),
                    decoration: squircle(
                      22,
                      color: P.dark ? wa(0.08) : ba(0.05),
                    ),
                    child: Row(
                      children: [
                        Ico(
                          pkg.origin.isEmpty ? 'folder' : 'link',
                          size: 16,
                          color: P.muted,
                        ),
                        const SizedBox(width: 8),
                        Expanded(child: tx(pkg.source, 13, w: w500)),
                        if (release.isNotEmpty) ...[
                          const SizedBox(width: 12),
                          tx(release, 13, w: w500, c: P.faint),
                        ],
                      ],
                    ),
                  ),
                  if (mf.description.isNotEmpty) ...[
                    const SizedBox(height: 16),
                    CjkText(
                      pluginTr(pkg.dir, mf.description),
                      style: ts(13, w: w500, c: P.muted, h: 20 / 13),
                    ),
                  ],
                  if (blocked != null) ...[
                    const SizedBox(height: 16),
                    Row(
                      children: [
                        Ico('warning', size: 16, color: errorColor),
                        const SizedBox(width: 8),
                        Expanded(
                          child: tx(
                            blocked,
                            13,
                            w: w500,
                            c: errorColor,
                            lines: 2,
                          ),
                        ),
                      ],
                    ),
                  ],
                  if (conflict != null) ...[
                    const SizedBox(height: 16),
                    Row(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Padding(
                          padding: const EdgeInsets.only(top: 2),
                          child: Ico('warning', size: 16, color: warnColor),
                        ),
                        const SizedBox(width: 8),
                        Expanded(
                          child: CjkText(
                            conflict.isEmpty
                                ? l.pluginIdConflictUnknown(
                                    _installedName(app, mf),
                                  )
                                : l.pluginIdConflict(
                                    _installedName(app, mf),
                                    conflict,
                                  ),
                            style: ts(13, w: w500, c: warnColor, h: 20 / 13),
                          ),
                        ),
                      ],
                    ),
                  ],
                  const SizedBox(height: 28),
                  sectionLabel(l.pluginPermissionsNeeded),
                  const SizedBox(height: 14),
                  if (hs.isEmpty)
                    PermRow(
                      icon: 'globe',
                      title: l.pluginPermNoNetwork,
                      detail: l.pluginPermNoNetworkDetail,
                    )
                  else if (hs.contains('*'))
                    PermRow(
                      icon: 'globe',
                      title: l.pluginPermAnyWebsite,
                      detail: l.pluginPermAnyWebsiteDetail,
                      iconColor: warnColor,
                    )
                  else
                    PermRow(
                      icon: 'globe',
                      title: l.pluginPermNetwork,
                      detail: hostsText(mf, l10n: l),
                    ),
                  if (mf.player.contains('state')) ...[
                    const SizedBox(height: 18),
                    PermRow(
                      icon: 'play',
                      title: l.pluginPermPlayerState,
                      detail: l.pluginPermPlayerStateDetail,
                    ),
                  ],
                  if (mf.player.contains('lyrics')) ...[
                    const SizedBox(height: 18),
                    PermRow(
                      icon: 'music',
                      title: l.pluginPermPlayerLyrics,
                      detail: l.pluginPermPlayerLyricsDetail,
                    ),
                  ],
                  if (pkg.ops.contains(Op.signIn)) ...[
                    const SizedBox(height: 18),
                    PermRow(
                      icon: 'sign-in',
                      title: l.pluginSignInAccount,
                      detail: l.pluginPermSignInDetail,
                    ),
                  ],
                  if (mf.process.isNotEmpty) ...[
                    const SizedBox(height: 18),
                    PermRow(
                      icon: 'terminal',
                      title: l.pluginPermProcess,
                      badge: l.pluginPermProcessBadge,
                      iconColor: warnColor,
                      detail: l.pluginPermProcessDetail(
                        programsText(mf.process, l),
                      ),
                    ),
                  ],
                  if (mf.ipc.isNotEmpty) ...[
                    const SizedBox(height: 18),
                    PermRow(
                      icon: 'plugin',
                      title: l.pluginPermIpc,
                      detail: l.pluginPermIpcDetail(
                        mf.ipc.join(listJoiner(currentLocale)),
                      ),
                    ),
                  ],
                  const SizedBox(height: 18),
                  PermRow(
                    icon: 'database',
                    title: l.pluginPermStorage,
                    detail: l.pluginPermStorageDetail,
                  ),
                  const SizedBox(height: 28),
                  sectionLabel(l.pluginCapabilitiesProvided),
                  const SizedBox(height: 14),
                  if (caps.isEmpty)
                    tx(l.stateNone, 13, w: w500, c: P.faint)
                  else
                    Wrap(
                      spacing: 8,
                      runSpacing: 8,
                      children: [for (final c in caps) InfoChip(c)],
                    ),
                  const SizedBox(height: 28),
                  tx(
                    l.pluginTrustHint,
                    12,
                    w: w500,
                    c: P.dark ? wa(0.4) : P.faint,
                  ),
                ],
              ),
            ),
          ),
        ),
        Padding(
          padding: const EdgeInsets.fromLTRB(32, 16, 32, 32),
          child: Row(
            children: [
              Expanded(
                child: Btn(
                  label: (widget.link == null && widget.package == null)
                      ? l.actionBack
                      : l.actionCancel,
                  size: BtnSize.l,
                  expand: true,
                  onTap: (widget.link == null && widget.package == null)
                      ? _back
                      : widget.onClose,
                ),
              ),
              const SizedBox(width: 8),
              Expanded(
                child: Btn(
                  label: _installing
                      ? l.pluginInstalling
                      : conflict != null
                      ? l.actionReplace
                      : (installed != null ? l.actionUpdate : l.actionInstall),
                  size: BtnSize.l,
                  kind: BtnKind.primary,
                  expand: true,
                  enabled: blocked == null && !_installing,
                  onTap: _install,
                ),
              ),
            ],
          ),
        ),
      ],
    );
  }

  static String _ago(DateTime t, AppLocalizations l) {
    final d = DateTime.now().difference(t).inDays;
    if (d <= 0) return l.timeToday;
    if (d < 30) return l.timeDaysAgo(d);
    if (d < 365) return l.timeMonthsAgo(d ~/ 30);
    return l.timeYearsAgo(d ~/ 365);
  }
}
