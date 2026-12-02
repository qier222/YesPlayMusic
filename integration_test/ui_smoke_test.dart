// Proof of concept for the UI e2e harness: boot the real Shell with a fake
// engine, click through the sidebar, and verify routing.
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:integration_test/integration_test.dart';

import 'support/harness.dart';

void main() {
  IntegrationTestWidgetsFlutterBinding.ensureInitialized();

  setUpAll(prepareE2E);
  tearDown(cleanupE2E);

  e2eTest('boots shell and navigates via sidebar', (t) async {
    final rig = await bootE2E(t);
    expect(find.byKey(const Key('nav-library')), findsOneWidget);
    expect(find.byKey(const Key('nav-search')), findsOneWidget);
    expect(find.byKey(const Key('nav-gear')), findsOneWidget);

    await tapAndSettle(t, find.byKey(const Key('nav-search')));
    expect(rig.app.path, '/search');

    await tapAndSettle(t, find.byKey(const Key('nav-gear')));
    expect(rig.app.path, '/settings');
  });
}
