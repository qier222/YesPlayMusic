import 'package:flutter_test/flutter_test.dart';
import 'package:yesplaymusic/state.dart';

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  test('navSection keeps the originating tab when opening detail pages', () {
    final app = AppState();
    addTearDown(app.dispose);

    app.go('/home');
    expect(app.navSection, '/home');

    app.go('/album/@netease/123');
    expect(app.navSection, '/home');

    app.go('/artist/@netease/456');
    expect(app.navSection, '/home');

    app.go('/discover');
    expect(app.navSection, '/discover');

    app.go('/playlist/@netease/789');
    expect(app.navSection, '/discover');

    app.go('/search');
    expect(app.navSection, '/search');

    app.go('/album/@netease/999');
    expect(app.navSection, '/search');

    app.go('/library/albums');
    expect(app.navSection, '/library');

    app.go('/coverflow/albums');
    expect(app.navSection, '/library');

    app.go('/album/local-1');
    expect(app.navSection, '/library');

    app.back();
    app.back();
    expect(app.navSection, '/library');
  });
}
