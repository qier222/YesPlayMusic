// Scene-aware image sizes: plugins may send images: { small, medium, large }
// next to imageUrl; renderers pick the smallest tier that covers the drawn
// pixel width.
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:yesplaymusic/data.dart' as d;
import 'package:yesplaymusic/music/images.dart';
import 'package:yesplaymusic/music/models.dart';
import 'package:yesplaymusic/ui/icons.dart';

const _all = ImageSet(small: 's', medium: 'm', large: 'l');

void main() {
  setUp(ImageVariants.clear);

  group('ImageSet.pick', () {
    test('picks the smallest tier that covers the width', () {
      expect(_all.pick(1, original: 'o'), 's');
      expect(_all.pick(256, original: 'o'), 's');
      expect(_all.pick(257, original: 'o'), 'm');
      expect(_all.pick(512, original: 'o'), 'm');
      expect(_all.pick(513, original: 'o'), 'l');
      expect(_all.pick(4096, original: 'o'), 'l');
    });

    test('a missing tier falls back to a larger one first', () {
      const noSmall = ImageSet(medium: 'm', large: 'l');
      expect(noSmall.pick(100, original: 'o'), 'm');
      const onlyLarge = ImageSet(large: 'l');
      expect(onlyLarge.pick(100, original: 'o'), 'l');
    });

    test('with no larger tier, the original imageUrl is used', () {
      const onlySmall = ImageSet(small: 's');
      expect(onlySmall.pick(100, original: 'o'), 's');
      // A large scene is never forced onto the small image.
      expect(onlySmall.pick(1200, original: 'o'), 'o');
      const smallMedium = ImageSet(small: 's', medium: 'm');
      expect(smallMedium.pick(800, original: 'o'), 'o');
    });

    test('without an original, the largest smaller tier is used', () {
      const smallMedium = ImageSet(small: 's', medium: 'm');
      expect(smallMedium.pick(800), 'm');
      expect(const ImageSet(small: 's').pick(800), 's');
    });

    test('unknown width gives the original, else the largest tier', () {
      expect(_all.pick(null, original: 'o'), 'o');
      expect(_all.pick(null), 'l');
      expect(ImageSet.empty.pick(100, original: 'o'), 'o');
    });
  });

  group('parsing', () {
    test('legacy imageUrl alone is unchanged', () {
      final a = Album.fromJson({'id': '1', 'name': 'A', 'imageUrl': 'u'});
      expect(a.imageUrl, 'u');
      expect(a.images, ImageSet.empty);
      expect(a.toJson().containsKey('images'), isFalse);
      expect(ImageVariants.lookup('u'), isNull);
    });

    test('variants are kept on the model and round-trip through toJson', () {
      final j = {
        'id': '1',
        'name': 'A',
        'imageUrl': 'orig',
        'images': {'small': 's', 'medium': 'm', 'large': 'l'},
      };
      final a = Album.fromJson(j);
      expect(a.imageUrl, 'orig');
      expect(a.images, _all);
      expect(a.toJson()['images'], {'small': 's', 'medium': 'm', 'large': 'l'});
      expect(Album.fromJson(a.toJson()).images, _all);
      expect(ImageVariants.lookup('orig'), _all);
    });

    test('without imageUrl the largest variant becomes the canonical URL', () {
      final p = Playlist.fromJson({
        'id': '1',
        'name': 'P',
        'images': {'small': 's', 'medium': 'm'},
      });
      expect(p.imageUrl, 'm');
      expect(ImageVariants.resolve('m', 100), 's');
    });

    test('wrong types are ignored', () {
      final a = Artist.fromJson({
        'id': '1',
        'name': 'A',
        'imageUrl': 'u',
        'images': {'small': 3, 'medium': null, 'large': 'l'},
      });
      expect(a.images, const ImageSet(large: 'l'));
      expect(
        Artist.fromJson({'id': '1', 'name': 'A', 'images': 'x'}).images,
        ImageSet.empty,
      );
    });

    test('nested and other image-bearing objects register too', () {
      const set = {'small': 's', 'large': 'l'};
      final page = Browse.fromJson({
        'sections': [
          {
            'modes': [
              {'title': 'M', 'imageUrl': 'mode', 'images': set},
            ],
            'tracks': [
              {
                'id': 't',
                'name': 'T',
                'album': {
                  'id': 'a',
                  'name': 'A',
                  'imageUrl': 'al',
                  'images': set,
                },
                'artists': [
                  {'id': 'r', 'name': 'R', 'imageUrl': 'ar', 'images': set},
                ],
              },
            ],
          },
        ],
      });
      expect(page.sections.single.modes.single.images.small, 's');
      Account.fromJson({
        'id': 'x',
        'name': 'X',
        'imageUrl': 'acc',
        'images': set,
      });
      Profile.fromJson({'name': 'X', 'imageUrl': 'pro', 'images': set});
      Comment.fromJson({
        'id': 'c',
        'text': 't',
        'user': {'imageUrl': 'usr', 'images': set},
      });
      for (final url in ['mode', 'al', 'ar', 'acc', 'pro', 'usr']) {
        expect(ImageVariants.resolve(url, 64), 's', reason: url);
        expect(ImageVariants.resolve(url, 2000), 'l', reason: url);
      }
    });
  });

  test('the registry drops the oldest entries past its cap', () {
    for (var i = 0; i <= ImageVariants.maxEntries; i++) {
      ImageVariants.register('u$i', _all);
    }
    expect(ImageVariants.lookup('u0'), isNull);
    expect(ImageVariants.lookup('u${ImageVariants.maxEntries}'), _all);
  });

  group('rendering', () {
    String loaded(WidgetTester t) {
      final img = t.widget<Image>(find.byType(Image));
      var p = img.image;
      if (p is ResizeImage) p = p.imageProvider;
      return (p as FileImage).file.path;
    }

    Future<void> pump(WidgetTester t, String cover, double w) => t.pumpWidget(
      MediaQuery(
        data: const MediaQueryData(devicePixelRatio: 2),
        child: Directionality(
          textDirection: TextDirection.ltr,
          child: Center(
            child: Cover(cover, w: w, h: w),
          ),
        ),
      ),
    );

    testWidgets('a plugin track picks the tier by drawn size', (t) async {
      final track = d.Track.of(
        Track.fromJson({
          'id': 't',
          'name': 'T',
          'album': {
            'id': 'a',
            'name': 'A',
            'imageUrl': '/covers/original.jpg',
            'images': {
              'small': '/covers/256.jpg',
              'medium': '/covers/512.jpg',
              'large': '/covers/1024.jpg',
            },
          },
        }),
      );
      // The UI keeps the canonical URL; selection happens at render time.
      expect(track.cover, '/covers/original.jpg');

      await pump(t, track.cover, 44); // list row: 88 px
      expect(loaded(t), '/covers/256.jpg');
      await pump(t, track.cover, 200); // card: 400 px
      expect(loaded(t), '/covers/512.jpg');
      await pump(t, track.cover, 480); // now playing: 960 px
      expect(loaded(t), '/covers/1024.jpg');
    });

    testWidgets('legacy covers load unchanged', (t) async {
      await pump(t, '/covers/legacy.jpg', 44);
      expect(loaded(t), '/covers/legacy.jpg');
    });

    test('coverImage without a width keeps the canonical URL', () {
      ImageVariants.register('/c/o.jpg', const ImageSet(small: '/c/s.jpg'));
      expect((d.coverImage('/c/o.jpg') as FileImage).file.path, '/c/o.jpg');
      expect(
        (d.coverImage('/c/o.jpg', px: 100) as FileImage).file.path,
        '/c/s.jpg',
      );
    });
  });
}
