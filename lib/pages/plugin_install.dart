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

/// Opens the install dialog. With [link], reads it right away (plugin update).
void showInstallPlugin(BuildContext context, {String? link}) {
  showPluginDialog(
    context,
    trusted: true,
    builder: (close) => _InstallFlow(link: link, onClose: close),
  );
}

class _InstallFlow extends StatefulWidget {
  const _InstallFlow({required this.onClose, this.link});
  final VoidCallback onClose;
  final String? link;

  @override
  State<_InstallFlow> createState() => _InstallFlowState();
}

class _InstallFlowState extends State<_InstallFlow> {
  late final _url = TextEditingController(text: widget.link ?? '');
  final _focus = FocusNode();
  PluginPackage? _pkg;
  String? _error;
  var _busy = false, _installing = false, _installed = false;
  var _gen = 0; // late results are dropped if closed midway or the link changed

  @override
  void initState() {
    super.initState();
    _url.addListener(() => setState(() {}));
    if (widget.link != null) _fetch();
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
    for (final a in app.appearances) {
      if (a.id == mf.id) return pluginTr(a.dir, a.manifest.info.name);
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
    for (final a in app.appearances) {
      if (a.id == mf.id) return a.manifest.info.version;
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
          const SizedBox(height: 28),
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
          const SizedBox(height: 20),
          Center(
            child: Tap(
              onTap: _busy ? null : _pickFolder,
              builder: (_, h, _) => tx(
                l.pluginInstallFromLocal,
                13,
                w: w500,
                c: h ? P.ink : P.muted,
              ),
            ),
          ),
        ],
      ),
    );
  }

  // ───── Step two: permissions and capabilities ─────

  Widget _review(PluginPackage pkg) {
    final app = context.app;
    final l = context.l10n;
    final mf = pkg.manifest;
    final installedMf = app.installedManifest(mf.id);
    final installed = _installedVersion(app, mf);
    final conflict = app.pluginIdConflict(pkg);
    final kindChanged = installedMf != null && installedMf.kind != mf.kind;
    final blocked = pkg.blocked;
    final caps = capabilityLabels(pkg.ops, l);
    final nav = navTitles(mf, dir: pkg.dir);
    final release = pkg.release.isNotEmpty
        ? 'Release ${pkg.release}'
              '${pkg.published == null ? '' : l.pluginPublishedAgo(_ago(pkg.published!, l))}'
        : pkg.origin.isEmpty
        ? l.pluginLocalFolder
        : pkg.source.startsWith('github.com/')
        ? l.pluginLatestCode
        : '';
    final hs = mf.network;
    final appSummary = pkg.appearance;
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
              if (mf.isAppearance) UiBadge(l.appearanceKind, accented: true),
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
                  if (kindChanged) ...[
                    const SizedBox(height: 16),
                    Row(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Padding(
                          padding: const EdgeInsets.only(top: 2),
                          child: Ico('warning', size: 16, color: errorColor),
                        ),
                        const SizedBox(width: 8),
                        Expanded(
                          child: CjkText(
                            l.appearanceKindChangeWarning(
                              installedMf.isAppearance
                                  ? l.appearanceKind
                                  : l.appearanceCodeKind,
                              mf.isAppearance
                                  ? l.appearanceKind
                                  : l.appearanceCodeKind,
                            ),
                            style: ts(13, w: w600, c: errorColor, h: 20 / 13),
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
                  if (mf.isAppearance) ...[
                    const SizedBox(height: 28),
                    PermRow(
                      icon: 'check-circle',
                      title: l.appearanceNoCodeNoNetwork,
                      detail: l.appearanceNoCodeDetail,
                    ),
                    if (appSummary != null && appSummary.fontCount > 0) ...[
                      const SizedBox(height: 18),
                      PermRow(
                        icon: 'warning',
                        iconColor: warnColor,
                        title: l.appearanceSummaryFonts(appSummary.fontCount),
                        detail: l.appearanceFontsWarning(appSummary.fontCount),
                      ),
                    ],
                    if (appSummary != null) ...[
                      const SizedBox(height: 28),
                      sectionLabel(l.pluginCapabilitiesProvided),
                      const SizedBox(height: 14),
                      Wrap(
                        spacing: 8,
                        runSpacing: 8,
                        children: [
                          if (appSummary.variantNames.isNotEmpty)
                            InfoChip(
                              l.appearanceSummaryVariants(
                                appSummary.variantNames.length,
                              ),
                            ),
                          if (appSummary.fontCount > 0)
                            InfoChip(
                              l.appearanceSummaryFonts(appSummary.fontCount),
                            ),
                          if (appSummary.iconCount > 0)
                            InfoChip(
                              l.appearanceSummaryIcons(appSummary.iconCount),
                            ),
                          if (appSummary.imageCount > 0)
                            InfoChip(
                              l.appearanceSummaryImages(appSummary.imageCount),
                            ),
                          if (appSummary.surfaceNames.isNotEmpty)
                            InfoChip(
                              l.appearanceSummarySurfaces(
                                appSummary.surfaceNames.length,
                              ),
                            ),
                        ],
                      ),
                    ],
                  ] else ...[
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
                    if (caps.isEmpty && nav.isEmpty)
                      tx(l.stateNone, 13, w: w500, c: P.faint)
                    else
                      Wrap(
                        spacing: 8,
                        runSpacing: 8,
                        children: [
                          for (final c in caps) InfoChip(c),
                          for (final n in nav) InfoChip(n, icon: 'sidebar'),
                        ],
                      ),
                    if (nav.isNotEmpty) ...[
                      const SizedBox(height: 10),
                      tx(
                        l.pluginNavIconHint,
                        12,
                        w: w500,
                        c: P.dark ? wa(0.4) : P.faint,
                      ),
                    ],
                    const SizedBox(height: 28),
                    tx(
                      l.pluginTrustHint,
                      12,
                      w: w500,
                      c: P.dark ? wa(0.4) : P.faint,
                    ),
                  ],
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
                  label: widget.link == null ? l.actionBack : l.actionCancel,
                  size: BtnSize.l,
                  expand: true,
                  onTap: widget.link == null ? _back : widget.onClose,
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
