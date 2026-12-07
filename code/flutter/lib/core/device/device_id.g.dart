// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'device_id.dart';

// **************************************************************************
// RiverpodGenerator
// **************************************************************************

// GENERATED CODE - DO NOT MODIFY BY HAND
// ignore_for_file: type=lint, type=warning
/// The anonymous participant ID: a random UUID generated on first launch and
/// kept on the device (technical direction, "Rate limit").

@ProviderFor(deviceId)
final deviceIdProvider = DeviceIdProvider._();

/// The anonymous participant ID: a random UUID generated on first launch and
/// kept on the device (technical direction, "Rate limit").

final class DeviceIdProvider
    extends $FunctionalProvider<AsyncValue<String>, String, FutureOr<String>>
    with $FutureModifier<String>, $FutureProvider<String> {
  /// The anonymous participant ID: a random UUID generated on first launch and
  /// kept on the device (technical direction, "Rate limit").
  DeviceIdProvider._()
    : super(
        from: null,
        argument: null,
        retry: null,
        name: r'deviceIdProvider',
        isAutoDispose: false,
        dependencies: null,
        $allTransitiveDependencies: null,
      );

  @override
  String debugGetCreateSourceHash() => _$deviceIdHash();

  @$internal
  @override
  $FutureProviderElement<String> $createElement($ProviderPointer pointer) =>
      $FutureProviderElement(pointer);

  @override
  FutureOr<String> create(Ref ref) {
    return deviceId(ref);
  }
}

String _$deviceIdHash() => r'776d1dca04d3c24628f453769d923d3f86660b3e';
