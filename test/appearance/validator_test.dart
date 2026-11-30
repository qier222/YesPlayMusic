import 'dart:convert';
import 'dart:io';
import 'dart:typed_data';

import 'package:flutter_test/flutter_test.dart';
import 'package:path/path.dart' as p;
import 'package:yesplaymusic/appearance/validator.dart';
import 'package:yesplaymusic/plugin/installer.dart'
    show appearanceCapabilitiesGrow;
import 'package:yesplaymusic/plugin/manifest.dart';

/// Builds a minimal PNG header with the requested [width] and [height].
Uint8List _fakePng(int width, int height) {
  final b = Uint8List(24);
  b.setRange(0, 8, [0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A]);
  b.setRange(12, 16, [0x49, 0x48, 0x44, 0x52]); // IHDR
  final bd = ByteData.sublistView(b);
  bd.setUint32(16, width, Endian.big);
  bd.setUint32(20, height, Endian.big);
  return b;
}

/// Builds a minimal JPEG SOF0 header with [width] and [height].
Uint8List _fakeJpeg(int width, int height) {
  return Uint8List.fromList([
    0xFF, 0xD8, // SOI
    0xFF, 0xC0, // SOF0
    0x00, 0x0B, // length 11
    0x08, // precision
    (height >> 8) & 0xFF, height & 0xFF,
    (width >> 8) & 0xFF, width & 0xFF,
    0x03, 0x01, 0x11, 0x00,
    0xFF, 0xD9, // EOI
  ]);
}

/// Builds a minimal WebP VP8X header with [width] and [height].
Uint8List _fakeWebpVp8x(int width, int height) {
  final w = width - 1;
  final h = height - 1;
  final b = Uint8List(30);
  b.setRange(0, 4, 'RIFF'.codeUnits);
  b.setRange(8, 12, 'WEBP'.codeUnits);
  b.setRange(12, 16, 'VP8X'.codeUnits);
  b[24] = w & 0xFF;
  b[25] = (w >> 8) & 0xFF;
  b[26] = (w >> 16) & 0xFF;
  b[27] = h & 0xFF;
  b[28] = (h >> 8) & 0xFF;
  b[29] = (h >> 16) & 0xFF;
  return b;
}

/// Builds a minimal structurally valid sfnt TrueType binary (magic + required table directory).
Uint8List _minimalSfnt({
  int magic = 0x00010000,
  List<String> tables = const [
    'cmap',
    'glyf',
    'head',
    'hhea',
    'hmtx',
    'loca',
    'maxp',
    'name',
    'post',
  ],
  bool corruptBounds = false,
}) {
  final dirEnd = 12 + tables.length * 16;
  final total = dirEnd + tables.length * 4;
  final b = Uint8List(total);
  final bd = ByteData.sublistView(b);
  bd.setUint32(0, magic, Endian.big);
  bd.setUint16(4, tables.length, Endian.big);
  for (var i = 0; i < tables.length; i++) {
    final rec = 12 + i * 16;
    b.setRange(rec, rec + 4, tables[i].codeUnits);
    final off = corruptBounds ? total + 100 : dirEnd + i * 4;
    bd.setUint32(rec + 8, off, Endian.big);
    bd.setUint32(rec + 12, 4, Endian.big);
  }
  return b;
}

void main() {
  late Directory tmp;

  setUp(() {
    tmp = Directory.systemTemp.createTempSync('ypm-appearance-val-');
  });

  tearDown(() {
    if (tmp.existsSync()) tmp.deleteSync(recursive: true);
  });

  PluginManifest writeManifest(Directory dir) {
    const raw =
        '{"id":"alice.skin","kind":"appearance","name":"Skin","version":"1.0.0"}';
    File(p.join(dir.path, 'plugin.json')).writeAsStringSync(raw);
    return PluginManifest.parse(raw);
  }

  group('SVG validation', () {
    test('accepts clean vector SVG', () {
      final ok = utf8.encode(
        '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24">'
        '<defs><linearGradient id="g"><stop offset="0%"/></linearGradient></defs>'
        '<path d="M0 0h24v24H0z" fill="url(#g)"/>'
        '</svg>',
      );
      expect(
        AppearanceValidator.validateSvgBytes(Uint8List.fromList(ok)),
        isTrue,
      );
    });

    test('rejects DOCTYPE, ENTITY, script, foreignObject, event attrs, external refs', () {
      final badSvgs = [
        '<!DOCTYPE svg><svg></svg>',
        '<!ENTITY x "a"><svg></svg>',
        '<svg><script>alert(1)</script></svg>',
        '<svg><foreignObject><div>hi</div></foreignObject></svg>',
        '<svg onload="evil()"><path d="M0 0"/></svg>',
        '<svg><use href="https://evil.test/x.svg#a"/></svg>',
        '<svg xmlns:xlink="http://www.w3.org/1999/xlink"><use xlink:href="https://evil.test/x.svg#a"/></svg>',
        '<svg><path fill="url(https://evil.test/a)"/></svg>',
        '<svg><style>@import url("https://evil.test/a.css");</style></svg>',
        '<svg><a href="https://evil.test"><path/></a></svg>',
        '<svg><image href="data:image/png;base64,AAAA"/></svg>',
        '<svg><defs><g id="a"><path d="M0 0"/></g></defs><use href="#a"/></svg>',
        '<svg><filter id="f"><feGaussianBlur stdDeviation="5"/></filter></svg>',
        '<svg><style>.a{fill:red}</style><path class="a" d="M0 0"/></svg>',
        '<svg>${List.filled(maxSvgElements + 1, '<path d="M0 0"/>').join()}</svg>',
      ];
      for (final s in badSvgs) {
        expect(
          AppearanceValidator.validateSvgBytes(
            Uint8List.fromList(utf8.encode(s)),
          ),
          isFalse,
          reason: 'must reject SVG: $s',
        );
      }
    });
  });

  group('Raster header validation', () {
    test(
      'accepts valid PNG within 4096x4096 and rejects oversize or corrupt',
      () {
        expect(
          AppearanceValidator.validateRasterHeader(_fakePng(512, 512), '.png'),
          isTrue,
        );
        expect(
          AppearanceValidator.validateRasterHeader(
            _fakePng(4096, 4096),
            '.png',
          ),
          isTrue,
        );
        expect(
          AppearanceValidator.validateRasterHeader(_fakePng(4097, 100), '.png'),
          isFalse,
        );
        expect(
          AppearanceValidator.validateRasterHeader(_fakePng(0, 100), '.png'),
          isFalse,
        );
        expect(
          AppearanceValidator.validateRasterHeader(Uint8List(10), '.png'),
          isFalse,
        );
        expect(
          AppearanceValidator.validateRasterHeader(_fakeJpeg(800, 600), '.jpg'),
          isTrue,
        );
        expect(
          AppearanceValidator.validateRasterHeader(
            _fakeJpeg(5000, 600),
            '.jpeg',
          ),
          isFalse,
        );
        expect(
          AppearanceValidator.validateRasterHeader(
            _fakeWebpVp8x(1024, 1024),
            '.webp',
          ),
          isTrue,
        );
        expect(
          AppearanceValidator.validateRasterHeader(
            _fakeWebpVp8x(4097, 100),
            '.webp',
          ),
          isFalse,
        );
      },
    );
  });

  group('SFNT font validation', () {
    test('accepts valid standalone TrueType and OpenType structures', () {
      expect(AppearanceValidator.validateSfntFont(_minimalSfnt()), isTrue);
      expect(
        AppearanceValidator.validateSfntFont(
          _minimalSfnt(
            magic: 0x4F54544F, // OTTO
            tables: const [
              'CFF ',
              'cmap',
              'head',
              'hhea',
              'hmtx',
              'maxp',
              'name',
              'post',
            ],
          ),
        ),
        isTrue,
      );
    });

    test('rejects collections, WOFF, out-of-bounds tables, missing tables, truncated', () {
      expect(AppearanceValidator.validateSfntFont(Uint8List(8)), isFalse);
      expect(
        AppearanceValidator.validateSfntFont(
          _minimalSfnt(magic: 0x74746366),
        ), // ttcf
        isFalse,
      );
      expect(
        AppearanceValidator.validateSfntFont(
          _minimalSfnt(magic: 0x774F4646),
        ), // wOFF
        isFalse,
      );
      expect(
        AppearanceValidator.validateSfntFont(_minimalSfnt(corruptBounds: true)),
        isFalse,
      );
      expect(
        AppearanceValidator.validateSfntFont(
          _minimalSfnt(tables: const ['cmap', 'head']),
        ),
        isFalse,
      );
      expect(
        AppearanceValidator.validateSfntFont(
          _minimalSfnt(
            tables: const [
              'SVG ',
              'cmap',
              'glyf',
              'head',
              'hhea',
              'hmtx',
              'loca',
              'maxp',
              'name',
              'post',
            ],
          ),
        ),
        isFalse,
        reason: 'must reject embedded SVG OpenType table',
      );
    });
  });

  group('Package walk security', () {
    test('rejects disallowed extensions like .js or .sh', () {
      final mf = writeManifest(tmp);
      File(p.join(tmp.path, 'index.js')).writeAsStringSync('console.log(1);');
      expect(
        () => AppearanceValidator.check(tmp.path, mf),
        throwsA(isA<AppearanceError>()),
      );
    });

    test('rejects symlinks inside appearance package', () {
      final mf = writeManifest(tmp);
      final target = File(p.join(tmp.path, 'real.json'))
        ..writeAsStringSync('{}');
      Link(p.join(tmp.path, 'link.json')).createSync(target.path);
      expect(
        () => AppearanceValidator.check(tmp.path, mf),
        throwsA(isA<AppearanceError>()),
      );
    });

    test('safeFileInside rejects .., absolute, and drive-letter paths', () {
      File(p.join(tmp.path, 'ok.json')).writeAsStringSync('{}');
      expect(
        AppearanceValidator.safeFileInside(tmp.path, 'ok.json'),
        isNotNull,
      );
      expect(
        AppearanceValidator.safeFileInside(tmp.path, '../ok.json'),
        isNull,
      );
      expect(
        AppearanceValidator.safeFileInside(tmp.path, '/etc/passwd'),
        isNull,
      );
      expect(
        AppearanceValidator.safeFileInside(tmp.path, r'C:\Windows\win.ini'),
        isNull,
      );
    });

    test('rejects packages exceeding maxAppearanceFiles count limit', () {
      final mf = writeManifest(tmp);
      for (var i = 0; i <= maxAppearanceFiles; i++) {
        File(p.join(tmp.path, 'f$i.json')).writeAsStringSync('{}');
      }
      expect(
        () => AppearanceValidator.check(tmp.path, mf),
        throwsA(isA<AppearanceError>()),
      );
    });

    test('rejects excessive directory depth', () {
      final mf = writeManifest(tmp);
      var cur = tmp.path;
      for (var i = 0; i <= maxAppearanceDepth + 1; i++) {
        cur = p.join(cur, 'd$i');
      }
      Directory(cur).createSync(recursive: true);
      File(p.join(cur, 'a.json')).writeAsStringSync('{}');
      expect(
        () => AppearanceValidator.check(tmp.path, mf),
        throwsA(isA<AppearanceError>()),
      );
    });

    test(
      'accepts clean package with font, icon, image, and appearance.json',
      () {
        final mf = writeManifest(tmp);
        Directory(p.join(tmp.path, 'fonts')).createSync();
        Directory(p.join(tmp.path, 'icons')).createSync();
        Directory(p.join(tmp.path, 'images')).createSync();
        File(p.join(tmp.path, 'fonts', 'custom.ttf'))
            .writeAsBytesSync(_minimalSfnt());
        File(p.join(tmp.path, 'icons', 'play.svg')).writeAsStringSync(
          '<svg xmlns="http://www.w3.org/2000/svg"><path d="M0 0"/></svg>',
        );
        File(p.join(tmp.path, 'images', 'bg.png'))
            .writeAsBytesSync(_fakePng(64, 64));
        File(p.join(tmp.path, 'appearance.json')).writeAsStringSync(
          jsonEncode({
            'variants': [
              {'id': 'dark', 'name': 'Dark', 'base': 'dark'},
            ],
            'icons': {'dir': 'icons'},
            'images': {'bg': 'images/bg.png'},
          }),
        );
        final summary = AppearanceValidator.check(tmp.path, mf);
        expect(summary.fontCount, 1);
        expect(summary.iconCount, 1);
        expect(summary.imageCount, 1);
        expect(summary.variantNames, ['Dark']);
      },
    );

    test('allows root .gitattributes and .gitignore in appearance repos', () {
      final mf = writeManifest(tmp);
      File(p.join(tmp.path, 'appearance.json')).writeAsStringSync('{}');
      File(p.join(tmp.path, '.gitattributes'))
          .writeAsStringSync('* text=auto\n');
      File(p.join(tmp.path, '.gitignore')).writeAsStringSync('.DS_Store\n');
      final summary = AppearanceValidator.check(tmp.path, mf);
      expect(summary.fontCount, 0);
    });

    test('rejects missing appearance.json and counts inline surfaces', () {
      final mf = writeManifest(tmp);
      expect(
        () => AppearanceValidator.check(tmp.path, mf),
        throwsA(isA<AppearanceError>()),
        reason: 'missing appearance.json must fail validation',
      );
      File(p.join(tmp.path, 'appearance.json')).writeAsStringSync(
        jsonEncode({
          'surfaces': {
            'playerBar': {'type': 'box'},
            'nowPlaying': {'type': 'box'},
          },
        }),
      );
      final summary = AppearanceValidator.check(tmp.path, mf);
      expect(summary.surfaceNames, ['nowPlaying', 'playerBar']);
    });

    test(
      'appearanceCapabilitiesGrow flags newly added fonts or shell surface',
      () {
        const base = AppearanceSummary(
          fontCount: 0,
          iconCount: 2,
          imageCount: 0,
          surfaceNames: ['playerBar'],
          variantNames: ['Dark'],
        );
        const same = AppearanceSummary(
          fontCount: 0,
          iconCount: 5,
          imageCount: 1,
          surfaceNames: ['nowPlaying', 'playerBar'],
          variantNames: ['Dark'],
        );
        const addsFont = AppearanceSummary(
          fontCount: 1,
          iconCount: 2,
          imageCount: 0,
          surfaceNames: ['playerBar'],
          variantNames: ['Dark'],
        );
        const addsShell = AppearanceSummary(
          fontCount: 0,
          iconCount: 2,
          imageCount: 0,
          surfaceNames: ['playerBar', 'shell'],
          variantNames: ['Dark'],
        );
        expect(appearanceCapabilitiesGrow(base, same), isFalse);
        expect(appearanceCapabilitiesGrow(base, addsFont), isTrue);
        expect(appearanceCapabilitiesGrow(base, addsShell), isTrue);
      },
    );
  });
}
