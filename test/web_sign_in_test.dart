import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:yesplaymusic/web_sign_in.dart';

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  const channel = MethodChannel('yesplaymusic/websignin');
  final messenger =
      TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger;

  tearDown(() => messenger.setMockMethodCallHandler(channel, null));

  test('webSignIn forwards arguments and returns the cookie', () async {
    final args = <String, Object?>{
      'url': 'https://example.com/login',
      'cookiesOf': 'https://example.com/',
      'until': ['sid'],
      'userAgent': 'TestAgent',
      'title': 'Example',
    };
    messenger.setMockMethodCallHandler(channel, (call) async {
      expect(call.method, 'open');
      expect(call.arguments, args);
      return 'sid=1';
    });

    expect(await webSignIn(args), {'cookie': 'sid=1'});
  });

  test('webSignIn exposes native errors as StateError', () async {
    messenger.setMockMethodCallHandler(channel, (call) async {
      throw PlatformException(code: 'cancelled', message: 'closed');
    });

    await expectLater(
      webSignIn(const {'url': 'https://example.com'}),
      throwsA(isA<StateError>().having((e) => e.message, 'message', 'closed')),
    );
  });
}
