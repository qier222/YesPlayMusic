import 'package:flutter_test/flutter_test.dart';
import 'package:yesplaymusic/music/live_spectrum.dart';

void main() {
  test('the filter quotes the whole graph by its byte length', () {
    final f = vizFilter;
    expect(f, startsWith('@$vizLabel:lavfi=graph=%${vizGraph.length}%'));
    expect(f, endsWith(vizGraph));
  });

  test('the graph passes stereo through and meters six bands', () {
    final g = vizGraph;
    expect(RegExp(r'highpass=f=\d+,highpass').allMatches(g).length, 6);
    expect(g, contains('amerge=inputs=7'));
    expect(g, endsWith('pan=stereo|c0=c0|c1=c1'));
  });

  group('parseVizLevels', () {
    String json(List<String> db) => [
      '{"lavfi.astats.1.RMS_level":"-6.0"',
      for (var i = 0; i < 6; i++)
        '"lavfi.astats.${i + 3}.RMS_level":"${db[i]}"',
      '"lavfi.astats.Overall.RMS_level":"-6.0"}',
    ].join(',');

    test('reads the six band channels from mpv JSON', () {
      final l = parseVizLevels(
        json(['0', '-20', '-40', '-inf', '-6.5', '-120']),
      )!;
      expect(l[0], greaterThan(l[1]));
      expect(l[1], greaterThan(l[2]));
      expect(l[3], 0);
      expect(l[5], lessThan(1e-4));
    });

    test('reads key=value too', () {
      final meta = [
        for (var i = 3; i <= 8; i++) 'lavfi.astats.$i.RMS_level=-10.0',
      ].join(',');
      expect(parseVizLevels(meta), hasLength(6));
    });

    test('null when the bands are missing', () {
      expect(parseVizLevels(''), isNull);
      expect(parseVizLevels('{"lavfi.astats.1.RMS_level":"-6"}'), isNull);
    });
  });
}
