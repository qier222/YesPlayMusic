// Desktop stub for WebUiClient (only active in Flutter Web builds).

class WebUiClient {
  WebUiClient._();
  static final instance = WebUiClient._();

  bool get connected => false;

  Future<Map<String, dynamic>?> fetchBootstrap() async => null;

  void connectWs({
    required void Function(Map<String, dynamic> state) onState,
    required void Function(int posMs, int durMs, bool playing) onPosition,
    void Function(bool connected)? onConnection,
  }) {}

  Future<Map<String, dynamic>?> sendRemote(
    String action, [
    Map<String, Object?> args = const {},
  ]) async => null;

  void dispose() {}
}
