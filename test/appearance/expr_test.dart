import 'package:flutter_test/flutter_test.dart';
import 'package:yesplaymusic/appearance/expr.dart';

void main() {
  const ctx = SkinContext(
    playing: true,
    hasQueue: true,
    shuffle: false,
    repeat: true,
    liked: true,
    hasLyrics: true,
    muted: false,
    volume: 0.75,
    nowPlayingOpen: false,
    navRoute: '/library/albums',
    windowWidth: 1200,
    windowHeight: 800,
    platform: 'macos',
    sourceLocal: true,
    themeDark: true,
  );

  test('evaluates comparisons, logic, negation, and precedence', () {
    expect(SkinExpr.parse('player.playing').eval(ctx), isTrue);
    expect(SkinExpr.parse('!player.shuffle').eval(ctx), isTrue);
    expect(
      SkinExpr.parse('player.hasLyrics && window.width > 1100').eval(ctx),
      isTrue,
    );
    expect(
      SkinExpr.parse('player.shuffle || player.playing && window.width >= 1200')
          .eval(ctx),
      isTrue,
    );
    expect(
      SkinExpr.parse('(player.shuffle || !player.playing) && theme.dark')
          .eval(ctx),
      isFalse,
    );
    expect(SkinExpr.parse('platform == "macos"').eval(ctx), isTrue);
    expect(SkinExpr.parse("nav.route != '/settings'").eval(ctx), isTrue);
    expect(SkinExpr.parse('player.volume <= 0.8').eval(ctx), isTrue);
  });

  test('rejects unknown state keys and disallowed syntax', () {
    for (final bad in [
      'unknown.key',
      'player.playing()',
      'player.playing = false',
      'while(true)',
      '1 + 2',
      '',
    ]) {
      expect(
        () => SkinExpr.parse(bad),
        throwsFormatException,
        reason: 'must reject "$bad"',
      );
    }
  });

  test('enforces length, token count, and nesting depth limits', () {
    final tooLong = 'player.playing && ' * 30;
    expect(() => SkinExpr.parse(tooLong), throwsFormatException);

    final tooManyTokens = List.filled(40, 'true').join(' && ');
    expect(() => SkinExpr.parse(tooManyTokens), throwsFormatException);

    final tooDeep = '${'(' * 20}true${')' * 20}';
    expect(() => SkinExpr.parse(tooDeep), throwsFormatException);
  });
}
