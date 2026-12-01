// Minimal web stub for dart:io types referenced by shared code that only
// executes on desktop/mobile (guarded by kIsWeb or FileSystemException catches).

import 'dart:async';
import 'dart:convert';
import 'dart:typed_data';

class Platform {
  static bool get isMacOS => false;
  static bool get isWindows => false;
  static bool get isLinux => false;
  static bool get isIOS => false;
  static bool get isAndroid => false;
  static String get operatingSystem => 'web';
  static String get operatingSystemVersion => '';
  static String get version => 'web';
  static String get localeName => 'en_US';
  static String get pathSeparator => '/';
  static Map<String, String> get environment => const {};
}

class FileSystemException implements Exception {
  const FileSystemException([this.message = '', this.path = '']);
  final String message;
  final String path;
  @override
  String toString() => 'FileSystemException: $message ($path)';
}

class FileMode {
  static const read = FileMode._();
  static const write = FileMode._();
  static const append = FileMode._();
  const FileMode._();
}

class FileStat {
  const FileStat({this.size = 0, DateTime? modified})
    : modified = modified ?? const _EpochDateTime();
  final int size;
  final DateTime modified;
}

class _EpochDateTime implements DateTime {
  const _EpochDateTime();
  @override
  dynamic noSuchMethod(Invocation invocation) =>
      DateTime.fromMillisecondsSinceEpoch(0);
}

class RandomAccessFile {
  void writeStringSync(String string, {Encoding encoding = utf8}) {}
  void writeFromSync(List<int> buffer, [int start = 0, int? end]) {}
  void flushSync() {}
  void closeSync() {}
}

class IOSink {
  void add(List<int> data) {}
  void write(Object? object) {}
  Future<void> flush() async {}
  Future<void> close() async {}
}

abstract class FileSystemEntity {
  String get path;
  bool existsSync() => false;
  Future<bool> exists() async => false;
  Future<FileSystemEntity> delete({bool recursive = false}) async => this;
  void deleteSync({bool recursive = false}) {}
  FileStat statSync() =>
      FileStat(modified: DateTime.fromMillisecondsSinceEpoch(0));
  Future<FileStat> stat() async => statSync();
  Uri get uri => Uri.file(path);
  String resolveSymbolicLinksSync() => path;
  static bool isLinkSync(String path) => false;
}

class Link extends FileSystemEntity {
  Link(this.path);
  @override
  final String path;
  String targetSync() => path;
}

class File extends FileSystemEntity {
  File(this.path);
  factory File.fromUri(Uri uri) => File(uri.path);
  @override
  final String path;
  Directory get parent => Directory('');
  File get absolute => this;
  String readAsStringSync({Encoding encoding = utf8}) =>
      throw FileSystemException('Not supported on web', path);
  Future<String> readAsString({Encoding encoding = utf8}) async =>
      throw FileSystemException('Not supported on web', path);
  Uint8List readAsBytesSync() =>
      throw FileSystemException('Not supported on web', path);
  Future<Uint8List> readAsBytes() async =>
      throw FileSystemException('Not supported on web', path);
  void writeAsStringSync(
    String contents, {
    FileMode mode = FileMode.write,
    Encoding encoding = utf8,
    bool flush = false,
  }) {}
  Future<File> writeAsString(
    String contents, {
    FileMode mode = FileMode.write,
    Encoding encoding = utf8,
    bool flush = false,
  }) async => this;
  void writeAsBytesSync(
    List<int> bytes, {
    FileMode mode = FileMode.write,
    bool flush = false,
  }) {}
  Future<File> writeAsBytes(
    List<int> bytes, {
    FileMode mode = FileMode.write,
    bool flush = false,
  }) async => this;
  File renameSync(String newPath) => File(newPath);
  Future<File> rename(String newPath) async => File(newPath);
  Future<File> create({bool recursive = false, bool exclusive = false}) async =>
      this;
  void createSync({bool recursive = false, bool exclusive = false}) {}
  int lengthSync() => 0;
  Future<int> length() async => 0;
  DateTime lastModifiedSync() => DateTime.fromMillisecondsSinceEpoch(0);
  Future<DateTime> lastModified() async => lastModifiedSync();
  Future<void> setLastModified(DateTime time) async {}
  RandomAccessFile openSync({FileMode mode = FileMode.read}) =>
      RandomAccessFile();
  IOSink openWrite({
    FileMode mode = FileMode.write,
    Encoding encoding = utf8,
  }) => IOSink();
  Stream<List<int>> openRead([int? start, int? end]) => const Stream.empty();
}

class Directory extends FileSystemEntity {
  Directory(this.path);
  static Directory get systemTemp => Directory('/tmp');
  @override
  final String path;
  Directory get parent => Directory('');
  Directory get absolute => this;
  void createSync({bool recursive = false}) {}
  Future<Directory> create({bool recursive = false}) async => this;
  Directory createTempSync([String? prefix]) =>
      Directory('/tmp/${prefix ?? ''}');
  List<FileSystemEntity> listSync({
    bool recursive = false,
    bool followLinks = true,
  }) => const [];
  Stream<FileSystemEntity> list({
    bool recursive = false,
    bool followLinks = true,
  }) => const Stream.empty();
}

class ProcessStartMode {
  static const detached = ProcessStartMode._();
  const ProcessStartMode._();
}

class Process {
  static Future<Process> start(
    String executable,
    List<String> arguments, {
    ProcessStartMode mode = ProcessStartMode.detached,
  }) => Future.error(UnsupportedError('Process.start not supported on web'));
}

class SecurityContext {}

class ContentType {
  ContentType(this.primaryType, this.subType, {String? charset})
    : mimeType = '$primaryType/$subType';
  final String primaryType;
  final String subType;
  final String mimeType;
}

class HttpStatus {
  static const int ok = 200;
  static const int partialContent = 206;
  static const int notFound = 404;
}

class HttpClient {
  String? userAgent;
  Duration? connectionTimeout;
  String Function(Uri url)? findProxy;
  Future<HttpClientRequest> getUrl(Uri url) =>
      Future.error(UnsupportedError('HttpClient not supported on web'));
  Future<HttpClientRequest> postUrl(Uri url) =>
      Future.error(UnsupportedError('HttpClient not supported on web'));
  void close({bool force = false}) {}
}

abstract class HttpClientRequest {
  HttpHeaders get headers;
  void write(Object? object);
  void add(List<int> data);
  void abort([Object? exception, StackTrace? stackTrace]);
  Future<HttpClientResponse> close();
}

abstract class HttpClientResponse extends Stream<List<int>> {
  int get statusCode;
  int get contentLength;
  HttpHeaders get headers;
}

abstract class HttpHeaders {
  ContentType? contentType;
  void set(String name, Object value, {bool preserveHeaderCase = false});
  void add(String name, Object value, {bool preserveHeaderCase = false});
  String? value(String name);
  static const contentTypeHeader = 'content-type';
  static const authorizationHeader = 'authorization';
  static const userAgentHeader = 'user-agent';
}

class HttpOverrides {
  static HttpOverrides? global;
  HttpClient createHttpClient(SecurityContext? context) => HttpClient();
}

class InternetAddress {
  InternetAddress(this.address);
  final String address;
  static final loopbackIPv4 = InternetAddress('127.0.0.1');
  static final anyIPv4 = InternetAddress('0.0.0.0');
}
