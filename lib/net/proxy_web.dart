class HttpProxy {
  const HttpProxy(this.host, this.port, {this.exceptions = const []});
  final String host;
  final int port;
  final List<String> exceptions;
  String get url => 'http://$host:$port';
  String findProxy(Uri u) => 'DIRECT';
  bool bypass(String host) => true;
}

HttpProxy? systemProxy() => null;

HttpProxy? parseScutil(String out) => null;
