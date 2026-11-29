import 'package:flutter/widgets.dart';

import '../l10n/l10n.dart';
import '../theme.dart';
import '../ui.dart';

/// Floating list of search suggestions shown below the search field.
class SearchSuggestionsPanel extends StatelessWidget {
  const SearchSuggestionsPanel({
    super.key,
    required this.suggestions,
    required this.activeIndex,
    required this.onSelect,
  });

  final List<String> suggestions;
  final int activeIndex;
  final ValueChanged<String> onSelect;

  @override
  Widget build(BuildContext context) {
    return TweenAnimationBuilder<double>(
      tween: Tween(begin: 0, end: 1),
      duration: fast,
      curve: Curves.easeOutCubic,
      builder: (_, t, child) => Opacity(
        opacity: t,
        child: Transform.translate(
          offset: Offset(0, -4 * (1 - t)),
          child: child,
        ),
      ),
      child: Semantics(
        container: true,
        explicitChildNodes: true,
        label: context.l10n.searchSuggestions,
        child: Container(
          padding: const EdgeInsets.symmetric(vertical: 6),
          decoration: squircle(
            18,
            color: P.dark ? const Color(0xFF17171A) : white,
            side: BorderSide(color: P.dark ? wa(0.08) : ba(0.08)),
            shadows: [
              BoxShadow(
                color: ba(P.dark ? 0.5 : 0.18),
                blurRadius: 32,
                offset: const Offset(0, 12),
              ),
            ],
          ),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              for (final (i, suggestion) in suggestions.indexed)
                _SuggestionRow(
                  label: suggestion,
                  active: i == activeIndex,
                  onTap: () => onSelect(suggestion),
                ),
            ],
          ),
        ),
      ),
    );
  }
}

class _SuggestionRow extends StatelessWidget {
  const _SuggestionRow({
    required this.label,
    required this.active,
    required this.onTap,
  });

  final String label;
  final bool active;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    return Tap(
      selected: active,
      onTap: onTap,
      builder: (_, hover, pressed) {
        final highlighted = active || hover;
        return AnimatedContainer(
          duration: const Duration(milliseconds: 80),
          height: 38,
          margin: const EdgeInsets.symmetric(horizontal: 6),
          padding: const EdgeInsets.symmetric(horizontal: 12),
          decoration: squircle(
            10,
            color: highlighted
                ? (pressed
                      ? (P.dark ? wa(0.04) : ba(0.04))
                      : (P.dark ? const Color(0xFF232327) : P.surface))
                : const Color(0x00000000),
          ),
          child: Row(
            children: [
              Ico('search', size: 18, color: highlighted ? P.muted : P.faint),
              const SizedBox(width: 10),
              Expanded(
                child: tx(label, 15, w: w600, c: P.ink),
              ),
            ],
          ),
        );
      },
    );
  }
}
