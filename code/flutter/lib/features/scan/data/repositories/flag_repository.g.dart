// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'flag_repository.dart';

// **************************************************************************
// RiverpodGenerator
// **************************************************************************

// GENERATED CODE - DO NOT MODIFY BY HAND
// ignore_for_file: type=lint, type=warning

@ProviderFor(flagRepository)
final flagRepositoryProvider = FlagRepositoryProvider._();

final class FlagRepositoryProvider
    extends $FunctionalProvider<FlagRepository, FlagRepository, FlagRepository>
    with $Provider<FlagRepository> {
  FlagRepositoryProvider._()
    : super(
        from: null,
        argument: null,
        retry: null,
        name: r'flagRepositoryProvider',
        isAutoDispose: true,
        dependencies: null,
        $allTransitiveDependencies: null,
      );

  @override
  String debugGetCreateSourceHash() => _$flagRepositoryHash();

  @$internal
  @override
  $ProviderElement<FlagRepository> $createElement($ProviderPointer pointer) =>
      $ProviderElement(pointer);

  @override
  FlagRepository create(Ref ref) {
    return flagRepository(ref);
  }

  /// {@macro riverpod.override_with_value}
  Override overrideWithValue(FlagRepository value) {
    return $ProviderOverride(
      origin: this,
      providerOverride: $SyncValueProvider<FlagRepository>(value),
    );
  }
}

String _$flagRepositoryHash() => r'f9c98e3824c8712907bd6e1d25703da1a0968efc';
