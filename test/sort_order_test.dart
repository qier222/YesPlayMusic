import 'package:flutter_test/flutter_test.dart';
import 'package:yesplaymusic/sort_order.dart';

void main() {
  group('Pinyin A–Z sorting', () {
    test('sorts Simplified Chinese by Pinyin order', () {
      final names = ['周杰伦', '陈奕迅', '王菲', '阿信', '林俊杰', '蔡依林'];
      sortByPinyin(names, (s) => s);
      expect(names, ['阿信', '蔡依林', '陈奕迅', '林俊杰', '王菲', '周杰伦']);
    });

    test('sorts Traditional Chinese by Pinyin order', () {
      final titles = ['周杰倫', '陳奕迅', '愛', '葉惠美', '范特西'];
      sortByPinyin(titles, (s) => s);
      // ai, chen yi xun, fan te xi, ye hui mei, zhou jie lun
      expect(titles, ['愛', '陳奕迅', '范特西', '葉惠美', '周杰倫']);
    });

    test('handles common polyphone phrases accurately', () {
      // 重庆 -> chong qing (before 稻香 dao xiang, not zhong qing)
      // 音乐 -> yin yue (after 银行 yin hang, not yin le)
      final titles = ['稻香', '重庆森林', '音乐', '银行', '长安'];
      sortByPinyin(titles, (s) => s);
      expect(titles, ['长安', '重庆森林', '稻香', '银行', '音乐']);
    });

    test('interleaves Chinese and English naturally case-insensitively', () {
      final mixed = ['Cherry', '陈', 'banana', '白', 'apple', '爱', 'Delta', '稻'];
      sortByPinyin(mixed, (s) => s);
      // ai, apple, bai, banana, chen, cherry, dao, delta
      expect(mixed, ['爱', 'apple', '白', 'banana', '陈', 'Cherry', '稻', 'Delta']);
    });

    test(
      'compares English case-insensitively with deterministic tie-breaking',
      () {
        final items = ['banana', 'Apple', 'cherry', 'apple', 'BANANA'];
        sortByPinyin(items, (s) => s);
        expect(items, ['Apple', 'apple', 'BANANA', 'banana', 'cherry']);
      },
    );

    test('handles leading/trailing and repeated whitespace cleanly', () {
      final items = ['  周杰伦  ', '阿信', '  Apple', 'apple  ', '   ', ''];
      sortByPinyin(items, (s) => s);
      expect(items.take(2).every((s) => s.trim().isEmpty), isTrue);
      expect(items.skip(2).toList(), ['阿信', '  Apple', 'apple  ', '  周杰伦  ']);
    });

    test(
      'handles numbers, punctuation, kana, hangul, and emoji without error',
      () {
        final items = [
          '🎵 Music',
          '사랑',
          'あいう',
          'アイウ',
          '周杰伦',
          '1989',
          '!Intro',
          'Alpha',
        ];
        sortByPinyin(items, (s) => s);
        // Punctuation & numbers before A–Z/Pinyin; non-Han scripts after A–Z.
        expect(items.indexOf('!Intro'), lessThan(items.indexOf('1989')));
        expect(items.indexOf('1989'), lessThan(items.indexOf('Alpha')));
        expect(items.indexOf('Alpha'), lessThan(items.indexOf('周杰伦')));
        expect(items.indexOf('周杰伦'), lessThan(items.indexOf('あいう')));
        expect(items.length, 8);
      },
    );

    test('breaks homophone ties deterministically and preserves stability on large lists', () {
      final homophones = ['柏', '百', '白'];
      sortByPinyin(homophones, (s) => s);
      // All have primary key 'bai'; tie-break by code unit order: 柏(U+67CF) > 百(U+767E) > 白(U+767D) -> 柏, 白, 百
      final expected = ['柏', '百', '白']..sort();
      expect(homophones, expected);

      // Stability for equal keys on lists > 32 items (beyond Dart's insertion sort threshold).
      final records = [
        for (var i = 0; i < 60; i++) (name: i.isEven ? '七里香' : '安静', id: i),
      ];
      sortByPinyin(records, (r) => r.name);
      final anJing = records
          .where((r) => r.name == '安静')
          .map((r) => r.id)
          .toList();
      final qiLiXiang = records
          .where((r) => r.name == '七里香')
          .map((r) => r.id)
          .toList();
      expect(records.first.name, '安静');
      expect(records.last.name, '七里香');
      expect(anJing, [for (var i = 1; i < 60; i += 2) i]);
      expect(qiLiXiang, [for (var i = 0; i < 60; i += 2) i]);
    });

    test('descending order reverses keys without reversing equal-key ties', () {
      final records = [
        for (var i = 0; i < 60; i++) (name: i.isEven ? '七里香' : '安静', id: i),
      ];
      sortByPinyin(records, (r) => r.name, descending: true);
      expect(records.first.name, '七里香');
      expect(records.last.name, '安静');
      expect(records.where((r) => r.name == '安静').map((r) => r.id), [
        for (var i = 1; i < 60; i += 2) i,
      ]);
      expect(records.where((r) => r.name == '七里香').map((r) => r.id), [
        for (var i = 0; i < 60; i += 2) i,
      ]);
    });

    test('supports custom tieBreaker for secondary sort fields', () {
      final albums = [
        (artist: '周杰伦', year: 2004, title: '七里香'),
        (artist: '陈奕迅', year: 2005, title: 'U87'),
        (artist: '周杰伦', year: 2001, title: '范特西'),
        (artist: '陈奕迅', year: 2003, title: '黑白灰'),
      ];
      sortByPinyin(
        albums,
        (a) => a.artist,
        tieBreaker: (a, b) => a.year.compareTo(b.year),
      );
      expect(albums.map((a) => '${a.artist}:${a.year}').toList(), [
        '陈奕迅:2003',
        '陈奕迅:2005',
        '周杰伦:2001',
        '周杰伦:2004',
      ]);
    });

    test(
      'computes Pinyin sort key once per element (Schwartzian transform)',
      () {
        final items = List.generate(
          1500,
          (i) => i.isEven ? '歌曲 $i' : 'Track $i',
        );
        var calls = 0;
        sortByPinyin(items, (s) {
          calls++;
          return s;
        });
        expect(calls, 1500);
      },
    );

    test('compareByPinyin and sortedByPinyin match sortByPinyin', () {
      expect(compareByPinyin('爱', 'apple'), lessThan(0));
      expect(compareByPinyin('周杰伦', '陈奕迅'), greaterThan(0));
      expect(compareByPinyin('Apple', 'Apple'), 0);

      final input = ['周杰伦', '陈奕迅', '阿信'];
      final sorted = sortedByPinyin(input, (s) => s);
      expect(sorted, ['阿信', '陈奕迅', '周杰伦']);
      expect(input, ['周杰伦', '陈奕迅', '阿信']);
    });

    test('sortInitial maps English and Chinese to A–Z and others to #', () {
      expect(sortInitial('apple'), 'A');
      expect(sortInitial('  Beta'), 'B');
      expect(sortInitial('七里香'), 'Q');
      expect(sortInitial('八度空间'), 'B');
      expect(sortInitial('范特西'), 'F');
      expect(sortInitial('葉惠美'), 'Y');
      expect(sortInitial('重庆森林'), 'C');
      expect(sortInitial('1989'), '#');
      expect(sortInitial('!Wow'), '#');
      expect(sortInitial('あいう'), '#');
      expect(sortInitial('   '), '#');
    });
  });
}
