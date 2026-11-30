import 'package:flutter_test/flutter_test.dart';
import 'package:yesplaymusic/appearance/template.dart';

void main() {
  test(
    'accepts valid playerBar template with condition and allowlisted actions',
    () {
      final tpl = SurfaceTemplate.parse('playerBar', {
        'type': 'column',
        'height': 72,
        'background': '@surface',
        'children': [
          {'type': 'control.scrubber', 'style': 'edge', 'height': 3},
          {
            'type': 'row',
            'flex': 1,
            'gap': 12,
            'children': [
              {'type': 'track.cover', 'size': 44, 'radius': 4},
              {'type': 'control.playPause', 'size': 36},
              {
                'type': 'lyric.current',
                'visible': 'player.hasLyrics && window.width > 1100',
              },
              {
                'type': 'box',
                'onTap': 'nowPlaying.open(queue)',
                'child': {'type': 'icon', 'name': 'queue'},
              },
            ],
          },
        ],
      });
      expect(tpl.surface, 'playerBar');
      expect(tpl.nodeCount, 8);
    },
  );

  test('shell template enforces exactly one slot.page and at least one nav.settings', () {
    expect(
      () => SurfaceTemplate.parse('shell', {
        'type': 'row',
        'children': [
          {'type': 'nav.settings'},
        ],
      }),
      throwsFormatException,
      reason: 'missing slot.page',
    );
    expect(
      () => SurfaceTemplate.parse('shell', {
        'type': 'row',
        'children': [
          {'type': 'slot.page', 'flex': 1},
          {'type': 'slot.page', 'flex': 1},
          {'type': 'nav.settings'},
        ],
      }),
      throwsFormatException,
      reason: 'duplicate slot.page',
    );
    expect(
      () => SurfaceTemplate.parse('shell', {
        'type': 'row',
        'children': [
          {'type': 'slot.page', 'flex': 1},
        ],
      }),
      throwsFormatException,
      reason: 'missing nav.settings',
    );
    final ok = SurfaceTemplate.parse('shell', {
      'type': 'row',
      'children': [
        {'type': 'nav.settings'},
        {'type': 'slot.page', 'flex': 1},
      ],
    });
    expect(ok.surface, 'shell');
  });

  test('enforces structural and security rules', () {
    // Disallowed text input primitive (anti-phishing)
    expect(
      () => SurfaceTemplate.parse('playerBar', {'type': 'input'}),
      throwsFormatException,
    );

    // Disallowed onTap action
    expect(
      () => SurfaceTemplate.parse('playerBar', {
        'type': 'box',
        'onTap': 'plugin.uninstall',
      }),
      throwsFormatException,
    );

    // onTap on non-box
    expect(
      () => SurfaceTemplate.parse('playerBar', {
        'type': 'row',
        'onTap': 'player.togglePlay',
      }),
      throwsFormatException,
    );

    // flex outside row/column
    expect(
      () => SurfaceTemplate.parse('playerBar', {
        'type': 'box',
        'child': {'type': 'text', 'text': 'hi', 'flex': 1},
      }),
      throwsFormatException,
    );

    // nested scroll
    expect(
      () => SurfaceTemplate.parse('playerBar', {
        'type': 'scroll',
        'child': {
          'type': 'scroll',
          'child': {'type': 'text', 'text': 'hi'},
        },
      }),
      throwsFormatException,
    );

    // slot.page inside scroll
    expect(
      () => SurfaceTemplate.parse('shell', {
        'type': 'row',
        'children': [
          {'type': 'nav.settings'},
          {
            'type': 'scroll',
            'child': {'type': 'slot.page'},
          },
        ],
      }),
      throwsFormatException,
    );

    // Static text length cap
    expect(
      () => SurfaceTemplate.parse('playerBar', {
        'type': 'text',
        'text': 'a' * (maxStaticTextLength + 1),
      }),
      throwsFormatException,
    );
  });

  test('enforces depth and node count limits', () {
    Map<String, Object?> deep = {'type': 'text', 'text': 'leaf'};
    for (var i = 0; i <= maxTemplateDepth + 1; i++) {
      deep = {'type': 'box', 'child': deep};
    }
    expect(
      () => SurfaceTemplate.parse('playerBar', deep),
      throwsFormatException,
    );

    final many = {
      'type': 'column',
      'children': [
        for (var i = 0; i <= maxTemplateNodes; i++) {'type': 'spacer'},
      ],
    };
    expect(
      () => SurfaceTemplate.parse('playerBar', many),
      throwsFormatException,
    );
  });

  test('rejects hidden shell slot.page/nav.settings, excessive blur, and misplaced window actions', () {
    // Conditionally hidden nav.settings in shell
    expect(
      () => SurfaceTemplate.parse('shell', {
        'type': 'row',
        'children': [
          {'type': 'nav.settings', 'visible': 'false'},
          {'type': 'slot.page', 'flex': 1},
        ],
      }),
      throwsFormatException,
    );

    // Zero-opacity slot.page in shell
    expect(
      () => SurfaceTemplate.parse('shell', {
        'type': 'row',
        'children': [
          {'type': 'nav.settings'},
          {'type': 'slot.page', 'flex': 1, 'opacity': 0},
        ],
      }),
      throwsFormatException,
    );

    // Blur disallowed on repeating item surfaces
    expect(
      () => SurfaceTemplate.parse('trackRow', {
        'type': 'box',
        'blur': 8,
        'child': {'type': 'track.title'},
      }),
      throwsFormatException,
    );

    // Blur node cap exceeded
    expect(
      () => SurfaceTemplate.parse('playerBar', {
        'type': 'row',
        'children': [
          for (var i = 0; i <= maxBlurNodesPerSurface; i++)
            {'type': 'box', 'blur': 8},
        ],
      }),
      throwsFormatException,
    );

    // window.close disallowed on playerBar
    expect(
      () => SurfaceTemplate.parse('playerBar', {
        'type': 'box',
        'onTap': 'window.close',
      }),
      throwsFormatException,
    );

    // hoverBackground and tip accepted on box
    final ok = SurfaceTemplate.parse('playerBar', {
      'type': 'box',
      'background': '@surface',
      'hoverBackground': '@hover',
      'tip': 'Open Now Playing',
      'onTap': 'nowPlaying.open',
      'child': {'type': 'icon', 'name': 'chevron-up'},
    });
    final root = ok.root as ContainerNode;
    expect(root.tip, 'Open Now Playing');
    expect(root.style.hoverBackground?.token, 'hover');
  });
}
