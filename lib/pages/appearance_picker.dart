// Appearance picker rendered in Settings → General / Appearance.
//
// Preview cards render strictly from parsed color tokens (no bundled fonts or images are decoded
// while browsing installed appearances).

import 'package:flutter/widgets.dart';

import '../l10n/l10n.dart';
import '../state.dart';
import '../theme.dart';
import '../ui.dart';
import 'plugin_install.dart';
import 'plugin_ui.dart';

class AppearancePicker extends StatelessWidget {
  const AppearancePicker({super.key, this.onOpenPlugins});

  final VoidCallback? onOpenPlugins;

  @override
  Widget build(BuildContext context) {
    final app = context.app;
    final l = context.l10n;
    final active = app.activeAppearance;
    final installed = app.appearances;

    Future<void> pick(String id, {String? variant}) async {
      await app.setAppearance(id, variant: variant, confirm: id.isNotEmpty);
    }

    final variants = active?.installed.spec.variants ?? const [];
    final hasVariants = active != null && variants.length > 1;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Row(
          children: [
            Expanded(child: tx(l.appearanceSectionTitle, 15, w: w700)),
            const SizedBox(width: 12),
            Btn(
              label: l.appearanceInstall,
              size: BtnSize.s,
              onTap: onOpenPlugins ?? () => showInstallPlugin(context),
            ),
          ],
        ),
        if (app.safeMode) ...[
          const SizedBox(height: 12),
          Row(
            children: [
              Ico('warning', size: 16, color: warnColor),
              const SizedBox(width: 8),
              Expanded(
                child: tx(
                  l.appearanceSafeModeBanner,
                  13,
                  w: w500,
                  c: warnColor,
                  lines: 2,
                ),
              ),
            ],
          ),
        ],
        const SizedBox(height: 16),
        Wrap(
          spacing: 16,
          runSpacing: 16,
          children: [
            _PreviewCard(
              name: l.appearanceDefault,
              palette: Palette.darkPalette,
              accentColor:
                  swatchesDark[app.swatch.clamp(0, swatchesDark.length - 1)],
              selected: active == null,
              onTap: () => pick(''),
            ),
            for (final a in installed)
              _PreviewCard(
                name: pluginTr(a.dir, a.manifest.info.name),
                palette: a.spec
                    .variantById(active?.id == a.id ? active!.variantId : null)
                    .tokens
                    .palette,
                accentColor:
                    a.spec
                        .variantById(
                          active?.id == a.id ? active!.variantId : null,
                        )
                        .tokens
                        .accent ??
                    swatchesDark[app.swatch.clamp(0, swatchesDark.length - 1)],
                selected: active?.id == a.id,
                onTap: () => pick(a.id),
              ),
          ],
        ),
        if (installed.isEmpty) ...[
          const SizedBox(height: 12),
          CjkText(
            l.appearanceNoCustomHint,
            style: ts(12, w: w500, c: P.faint, h: 18 / 12),
          ),
        ],
        if (hasVariants) ...[
          const SizedBox(height: 18),
          Container(height: 1, color: P.line),
          const SizedBox(height: 18),
          Row(
            children: [
              tx(l.appearanceVariant, 15, w: w700),
              const SizedBox(width: 16),
              Expanded(
                child: Align(
                  alignment: Alignment.centerRight,
                  child: variants.length <= 3
                      ? Container(
                          padding: const EdgeInsets.all(3),
                          decoration: squircle(12, color: P.raised),
                          child: Row(
                            mainAxisSize: MainAxisSize.min,
                            spacing: kSegmentGap,
                            children: [
                              for (final v in variants)
                                _VariantSegment(
                                  label: pluginTr(active.installed.dir, v.name),
                                  selected:
                                      active.variantId == v.id &&
                                      !app.appearanceFollowSystem,
                                  onTap: () => app.setAppearance(
                                    active.id,
                                    variant: v.id,
                                    confirm: false,
                                  ),
                                ),
                            ],
                          ),
                        )
                      : Wrap(
                          alignment: WrapAlignment.end,
                          spacing: 6,
                          runSpacing: 6,
                          children: [
                            for (final v in variants)
                              _VariantSegment(
                                label: pluginTr(active.installed.dir, v.name),
                                selected:
                                    active.variantId == v.id &&
                                    !app.appearanceFollowSystem,
                                standalone: true,
                                onTap: () => app.setAppearance(
                                  active.id,
                                  variant: v.id,
                                  confirm: false,
                                ),
                              ),
                          ],
                        ),
                ),
              ),
            ],
          ),
          if (active.installed.spec.hasDarkAndLight) ...[
            const SizedBox(height: 16),
            Row(
              children: [
                Expanded(
                  child: tx(l.appearanceFollowSystem, 13, w: w500, c: P.muted),
                ),
                Toggle(
                  value: app.appearanceFollowSystem,
                  onChanged: app.setAppearanceFollowSystem,
                ),
              ],
            ),
          ],
        ],
      ],
    );
  }
}

class _VariantSegment extends StatelessWidget {
  const _VariantSegment({
    required this.label,
    required this.selected,
    required this.onTap,
    this.standalone = false,
  });

  final String label;
  final bool selected;
  final bool standalone;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    return Tap(
      onTap: onTap,
      builder: (_, h, p) => PressScale(
        pressed: p,
        down: 0.96,
        child: AnimatedContainer(
          duration: fast,
          height: 28,
          padding: const EdgeInsets.symmetric(horizontal: 12),
          alignment: Alignment.center,
          decoration: squircle(
            9,
            color: selected
                ? P.ground
                : (standalone
                      ? (h ? P.hover : P.raised)
                      : (h ? P.hover : const Color(0x00000000))),
            side: selected ? BorderSide(color: P.line) : null,
          ),
          child: tx(
            label,
            12,
            w: selected ? w700 : w500,
            c: selected ? P.ink : (h ? P.ink : P.muted),
          ),
        ),
      ),
    );
  }
}

class _PreviewCard extends StatelessWidget {
  const _PreviewCard({
    required this.name,
    required this.palette,
    required this.accentColor,
    required this.selected,
    required this.onTap,
  });

  final String name;
  final Palette palette;
  final Color accentColor;
  final bool selected;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    return Tap(
      onTap: onTap,
      builder: (_, h, p) => PressScale(
        pressed: p,
        down: 0.97,
        child: Container(
          width: 148,
          padding: const EdgeInsets.all(10),
          decoration: squircle(
            14,
            color: h ? P.hover : P.raised,
            side: BorderSide(
              color: selected ? accent : P.line,
              width: selected ? 2 : 1,
            ),
          ),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              // Miniature token preview (ground + surface + ink/muted bars + accent pill)
              Container(
                height: 52,
                padding: const EdgeInsets.all(8),
                decoration: squircle(8, color: palette.ground),
                child: Row(
                  children: [
                    Container(
                      width: 14,
                      decoration: squircle(4, color: palette.surface),
                    ),
                    const SizedBox(width: 6),
                    Expanded(
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        mainAxisAlignment: MainAxisAlignment.center,
                        children: [
                          Container(
                            height: 6,
                            width: 56,
                            decoration: squircle(3, color: palette.ink),
                          ),
                          const SizedBox(height: 5),
                          Container(
                            height: 4,
                            width: 40,
                            decoration: squircle(2, color: palette.muted),
                          ),
                          const SizedBox(height: 8),
                          Container(
                            height: 6,
                            width: 28,
                            decoration: squircle(3, color: accentColor),
                          ),
                        ],
                      ),
                    ),
                  ],
                ),
              ),
              const SizedBox(height: 8),
              tx(
                name,
                12,
                w: selected ? w700 : w600,
                c: selected ? accent : P.ink,
              ),
            ],
          ),
        ),
      ),
    );
  }
}
