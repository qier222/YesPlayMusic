import '../state.dart';
import 'config.dart';

class McpServer {
  McpServer(this.app, {this.onStatusChanged});

  final AppState app;
  final void Function()? onStatusChanged;

  McpConfig _config = const McpConfig();
  McpConfig get config => _config;
  bool get running => false;
  String? get error => null;
  int get sessionCount => 0;

  ({int core, int lazy, int total}) get toolCounts =>
      (core: 0, lazy: 0, total: 0);

  Future<void> applyConfig(McpConfig next) async {
    _config = next;
  }

  Future<void> stop({bool notify = true}) async {}
  void notifySourcesChanged() {}
}
