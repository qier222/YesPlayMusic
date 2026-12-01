import '../appearance/validator.dart';
import 'manifest.dart';

class PluginPackage {
  PluginPackage({
    required this.dir,
    required this.manifest,
    required this.origin,
    this.stage = '',
    this.ops = const {},
    this.source = '',
    this.release = '',
    this.published,
    this.appearance,
  });

  final String dir;
  final String stage;
  final PluginManifest manifest;
  final Set<String> ops;
  final AppearanceSummary? appearance;
  final String origin;
  final String source;
  final String release;
  final DateTime? published;

  String? get blocked => null;
  Future<void> discard() async {}
}

class InstallError implements Exception {
  InstallError(this.message);
  final String message;
  @override
  String toString() => message;
}

class GitHubRef {
  const GitHubRef(this.owner, this.repo, {this.tag, this.ref, this.path = ''});
  final String owner, repo;
  final String? tag, ref;
  final String path;
  String get slug => '$owner/$repo';
}

GitHubRef? parseGitHub(String input) => null;
bool sameOrigin(String a, String b) => false;
String originLabel(String origin) => origin;
bool needsReview(PluginManifest current, PluginManifest next) => false;
bool appearanceCapabilitiesGrow(
  AppearanceSummary? current,
  AppearanceSummary? next,
) => false;
Set<String> exportsOf(String dir, String main) => const {};

Future<PluginPackage> fetchPlugin(
  String input, {
  String? pluginsRoot,
  void Function(String)? onProgress,
}) async =>
    throw InstallError('Plugin installation is only supported on desktop');

Future<PluginPackage> fetchPluginFromFolder(
  String folder, {
  String? pluginsRoot,
}) async =>
    throw InstallError('Plugin installation is only supported on desktop');

Future<String> installPlugin(
  PluginPackage pkg, {
  String? pluginsRoot,
  String? replace,
}) async =>
    throw InstallError('Plugin installation is only supported on desktop');

Future<String?> latestGitHubVersion(
  GitHubRef gh, {
  bool strict = false,
}) async => null;
