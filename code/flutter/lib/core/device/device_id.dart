import 'dart:math';

import 'package:ar_ctf/core/storage/preferences.dart';
import 'package:riverpod_annotation/riverpod_annotation.dart';

part 'device_id.g.dart';

const _key = 'device_id';

/// The anonymous participant ID: a random UUID generated on first launch and
/// kept on the device (technical direction, "Rate limit").
@Riverpod(keepAlive: true)
Future<String> deviceId(Ref ref) async {
  final preferences = ref.watch(preferencesProvider);
  if (await preferences.getString(_key) case final id?) return id;
  final id = newDeviceId(Random.secure());
  await preferences.setString(_key, id);
  return id;
}

/// A version 4 UUID in canonical hyphenated form (RFC 9562, section 5.4).
String newDeviceId(Random random) {
  final bytes = [for (var i = 0; i < 16; i++) random.nextInt(256)];
  bytes[6] = bytes[6] & 0x0f | 0x40;
  bytes[8] = bytes[8] & 0x3f | 0x80;
  final hex = [for (final b in bytes) b.toRadixString(16).padLeft(2, '0')]
      .join();
  return [
    hex.substring(0, 8),
    hex.substring(8, 12),
    hex.substring(12, 16),
    hex.substring(16, 20),
    hex.substring(20),
  ].join('-');
}
