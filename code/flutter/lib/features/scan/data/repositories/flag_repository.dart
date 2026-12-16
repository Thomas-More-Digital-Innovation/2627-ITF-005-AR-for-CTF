import 'dart:convert';

import 'package:ar_ctf/core/storage/preferences.dart';
import 'package:ar_ctf/features/scan/data/models/obtained_flag.dart';
import 'package:riverpod_annotation/riverpod_annotation.dart';
import 'package:shared_preferences/shared_preferences.dart';

part 'flag_repository.g.dart';

/// The flags the participant obtained, in the order they were earned.
class FlagRepository {
  new(this._preferences);

  static const _key = 'obtained_flags';

  final SharedPreferencesAsync _preferences;

  Future<List<ObtainedFlag>> all() async {
    final body = await _preferences.getString(_key);
    if (body == null) return const [];
    return [
      for (final item in jsonDecode(body) as List<Object?>)
        ObtainedFlag.fromJson(item! as Map<String, Object?>),
    ];
  }

  /// Stores [flag], replacing an earlier flag of the same booth.
  Future<void> save(ObtainedFlag flag) async {
    final flags = [
      for (final f in await all())
        if (f.boothId != flag.boothId) f,
      flag,
    ];
    await _preferences.setString(_key, jsonEncode(flags));
  }
}

@riverpod
FlagRepository flagRepository(Ref ref) =>
    FlagRepository(ref.watch(preferencesProvider));
