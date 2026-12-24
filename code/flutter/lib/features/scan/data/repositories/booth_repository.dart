import 'dart:io';

import 'package:ar_ctf/core/api/api_client.dart';
import 'package:ar_ctf/core/storage/preferences.dart';
import 'package:ar_ctf/features/scan/data/models/booth.dart';
import 'package:riverpod_annotation/riverpod_annotation.dart';
import 'package:shared_preferences/shared_preferences.dart';

part 'booth_repository.g.dart';

/// The event's booths: fetched from the API, cached on the device so scanning
/// works offline (technical direction, "Offline tolerance").
class BoothRepository {
  new(this._api, this._preferences);

  static const _bodyKey = 'booths_body';
  static const _etagKey = 'booths_etag';

  final ApiClient _api;
  final SharedPreferencesAsync _preferences;

  /// Booths keyed by token hash. Refreshes the cache when the API is
  /// reachable and falls back to it when not; throws only without a cache.
  Future<Map<String, Booth>> load() async {
    final cached = await _cachedBody();
    final etag = cached == null ? null : await _preferences.getString(_etagKey);
    try {
      final response = await _api.get(
        'booths',
        headers: {HttpHeaders.ifNoneMatchHeader: ?etag},
      );
      if (response.statusCode == HttpStatus.notModified && cached != null) {
        return Booth.listFromJson(cached);
      }
      if (response.statusCode != HttpStatus.ok) {
        throw ApiException(response.statusCode);
      }
      final booths = Booth.listFromJson(response.body);
      await _preferences.setString(_bodyKey, response.body);
      if (response.headers[HttpHeaders.etagHeader] case final newEtag?) {
        await _preferences.setString(_etagKey, newEtag);
      } else {
        await _preferences.remove(_etagKey);
      }
      return booths;
    } on Exception {
      if (cached == null) rethrow;
      return Booth.listFromJson(cached);
    }
  }

  /// The cached body, or null when there is none or it does not parse.
  Future<String?> _cachedBody() async {
    final body = await _preferences.getString(_bodyKey);
    if (body == null) return null;
    try {
      Booth.listFromJson(body);
      return body;
    } on Object {
      // why: a cache from an older app version must not block a fresh fetch
      return null;
    }
  }
}

@riverpod
BoothRepository boothRepository(Ref ref) => BoothRepository(
  ref.watch(apiClientProvider),
  ref.watch(preferencesProvider),
);
