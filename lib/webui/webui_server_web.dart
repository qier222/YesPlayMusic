import '../state.dart';
import 'config.dart';

class WebUiServer {
  WebUiServer(this.app, {this.onStatusChanged});

  final AppState app;
  final void Function()? onStatusChanged;

  WebUiConfig _config = const WebUiConfig();
  WebUiConfig get config => _config;
  bool get running => false;
  String? get error => null;
  int get clientCount => 0;
  List<String> get lanAddresses => const [];
  bool get hasWebBundle => false;

  Future<void> applyConfig(WebUiConfig next) async {
    _config = next;
  }

  Future<void> stop({bool notify = true}) async {}
}
