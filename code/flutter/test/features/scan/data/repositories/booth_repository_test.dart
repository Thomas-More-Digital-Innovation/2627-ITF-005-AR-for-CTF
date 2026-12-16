import 'dart:io';

import 'package:ar_ctf/core/api/api_client.dart';
import 'package:ar_ctf/features/scan/data/repositories/booth_repository.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:shared_preferences/shared_preferences.dart';
import 'package:shared_preferences_platform_interface/in_memory_shared_preferences_async.dart';
import 'package:shared_preferences_platform_interface/shared_preferences_async_platform_interface.dart';

void main() {
  const body =
      '[{"id":1,"tokenHash":"h1","question":"Q?","presentation":"flag"}]';
  const etag = '"e1"';

  late SharedPreferencesAsync preferences;

  setUp(() {
    SharedPreferencesAsyncPlatform.instance =
        InMemorySharedPreferencesAsync.empty();
    preferences = SharedPreferencesAsync();
  });

  BoothRepository repository(MockClientHandler handler) => BoothRepository(
    ApiClient(
      MockClient(handler),
      Uri.parse('http://api.test/'),
      Future.value('device'),
    ),
    preferences,
  );

  test('fetches with the device ID and caches the booths', () async {
    final booths = await repository((request) async {
      expect(request.url.toString(), 'http://api.test/booths');
      expect(request.headers[ApiClient.deviceIdHeader], 'device');
      return http.Response(body, 200, headers: {'etag': etag});
    }).load();
    expect(booths.keys, ['h1']);

    final offline = await repository(
      (_) => throw const SocketException('offline'),
    ).load();
    expect(offline.keys, ['h1']);
  });

  test('revalidates with the ETag and keeps the cache on 304', () async {
    await repository(
      (_) async => http.Response(body, 200, headers: {'etag': etag}),
    ).load();
    final booths = await repository((request) async {
      expect(request.headers[HttpHeaders.ifNoneMatchHeader], etag);
      return http.Response('', 304);
    }).load();
    expect(booths.keys, ['h1']);
  });

  test('throws when offline without a cache', () async {
    expect(
      repository((_) => throw const SocketException('offline')).load(),
      throwsA(isA<SocketException>()),
    );
  });

  test('a server error falls back to the cache', () async {
    await repository((_) async => http.Response(body, 200)).load();
    final booths = await repository((_) async => http.Response('', 500)).load();
    expect(booths.keys, ['h1']);
  });
}
