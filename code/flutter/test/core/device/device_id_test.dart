import 'dart:math';

import 'package:ar_ctf/core/device/device_id.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  test('newDeviceId is a canonical version 4 UUID', () {
    final uuid = RegExp(
      r'^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$',
    );
    for (var seed = 0; seed < 50; seed++) {
      expect(newDeviceId(Random(seed)), matches(uuid));
    }
  });
}
