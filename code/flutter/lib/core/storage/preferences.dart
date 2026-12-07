import 'package:riverpod_annotation/riverpod_annotation.dart';
import 'package:shared_preferences/shared_preferences.dart';

part 'preferences.g.dart';

/// Key-value storage on the device, overridden with an in-memory store in
/// tests.
@Riverpod(keepAlive: true)
SharedPreferencesAsync preferences(Ref ref) => SharedPreferencesAsync();
