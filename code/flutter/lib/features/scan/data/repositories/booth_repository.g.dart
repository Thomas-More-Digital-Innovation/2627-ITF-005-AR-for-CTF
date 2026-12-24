// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'booth_repository.dart';

// **************************************************************************
// RiverpodGenerator
// **************************************************************************

// GENERATED CODE - DO NOT MODIFY BY HAND
// ignore_for_file: type=lint, type=warning

@ProviderFor(boothRepository)
final boothRepositoryProvider = BoothRepositoryProvider._();

final class BoothRepositoryProvider
    extends
        $FunctionalProvider<BoothRepository, BoothRepository, BoothRepository>
    with $Provider<BoothRepository> {
  BoothRepositoryProvider._()
    : super(
        from: null,
        argument: null,
        retry: null,
        name: r'boothRepositoryProvider',
        isAutoDispose: true,
        dependencies: null,
        $allTransitiveDependencies: null,
      );

  @override
  String debugGetCreateSourceHash() => _$boothRepositoryHash();

  @$internal
  @override
  $ProviderElement<BoothRepository> $createElement($ProviderPointer pointer) =>
      $ProviderElement(pointer);

  @override
  BoothRepository create(Ref ref) {
    return boothRepository(ref);
  }

  /// {@macro riverpod.override_with_value}
  Override overrideWithValue(BoothRepository value) {
    return $ProviderOverride(
      origin: this,
      providerOverride: $SyncValueProvider<BoothRepository>(value),
    );
  }
}

String _$boothRepositoryHash() => r'648b268bdba57acaf78a1c169bd14d316c24f771';
