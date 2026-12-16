import 'dart:convert';

import 'package:ar_ctf/core/device/device_id.dart';
import 'package:http/http.dart' as http;
import 'package:riverpod_annotation/riverpod_annotation.dart';

part 'api_client.g.dart';

/// ponytail: the server address is a build setting (technical direction,
/// "Deployment"); the default reaches the host from the Android emulator.
/// Upgrade to discovery or a setting once the venue network is decided.
const apiUrl = String.fromEnvironment(
  'API_URL',
  defaultValue: 'http://10.0.2.2:8000',
);

/// An API response with a status the caller does not handle.
class ApiException implements Exception {
  const new(this.statusCode);

  final int statusCode;

  @override
  String toString() => 'ApiException($statusCode)';
}

/// REST client for the booth API. Every request carries the device ID
/// (SPEC-002, 4.1).
class ApiClient {
  new(this._http, this._baseUrl, this._deviceId);

  static const deviceIdHeader = 'X-Device-ID';

  // why: the participant is waiting at the booth; fail fast so they can retry
  static const _timeout = Duration(seconds: 8);

  final http.Client _http;
  final Uri _baseUrl;
  final Future<String> _deviceId;

  Future<http.Response> get(
    String path, {
    Map<String, String> headers = const {},
  }) => _headers().then(
    (base) => _http
        .get(_baseUrl.resolve(path), headers: {...base, ...headers})
        .timeout(_timeout),
  );

  Future<http.Response> postJson(String path, Object body) => _headers().then(
    (base) => _http
        .post(
          _baseUrl.resolve(path),
          headers: {...base, 'Content-Type': 'application/json'},
          body: jsonEncode(body),
        )
        .timeout(_timeout),
  );

  Future<Map<String, String>> _headers() async => {
    deviceIdHeader: await _deviceId,
  };
}

@Riverpod(keepAlive: true)
ApiClient apiClient(Ref ref) {
  final client = http.Client();
  ref.onDispose(client.close);
  return ApiClient(
    client,
    Uri.parse(apiUrl),
    ref.watch(deviceIdProvider.future),
  );
}
