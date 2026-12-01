import '../music/models.dart';
import '../music/source.dart';
import 'manifest.dart';

typedef PluginAsk = Future<Object?> Function(
  PluginSource plugin,
  String op,
  Map<String, Object?> args,
);

class PluginSource extends Source {
  PluginSource._();

  static PluginAsk? onAsk;
  static String language = 'en';

  String get dir => '';
  PluginManifest get manifest => const PluginManifest(
    info: SourceInfo(id: '', name: ''),
    main: '',
  );

  @override
  SourceInfo get info => manifest.info;

  @override
  Set<String> get ops => const {};

  String? get stopped => null;
  bool get hasSettings => false;
  Account? get cachedAccount => null;
  void Function()? onStop;
  void Function(PluginSource)? onStopped;

  String tr(String s) => s;
  void setLanguage(String tag) {}
  Future<void> stop() async {}
  Future<void> reload() async {}

  Future<Object?> raw(
    String op, [
    Map<String, Object?> params = const {},
    bool trackList = false,
  ]) async => null;

  static Future<PluginSource> start(
    String dir, {
    String? dataDir,
    String? dataRoot,
    bool allowPrograms = false,
    String? appVersion,
    void Function(String level, String msg)? onLog,
  }) async => throw UnsupportedError('Plugins run on desktop');
}

Future<List<PluginSource>> startPlugins(
  String dir, {
  String? dataDir,
  String? dataRoot,
  Set<String> allowPrograms = const {},
  Set<String> disabled = const {},
  Map<String, PluginManifest>? skipped,
  Map<String, String>? failed,
  List<String>? appearanceDirs,
  String? appVersion,
  void Function(String id, String level, String msg)? onLog,
  void Function(String id, String err)? onError,
}) async => const [];
