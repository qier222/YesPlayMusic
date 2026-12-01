import 'package:web/web.dart' as web;

String get homeDir => '';

void openExternal(String target) {
  if (target.startsWith('http://') || target.startsWith('https://')) {
    web.window.open(target, '_blank');
  }
}
