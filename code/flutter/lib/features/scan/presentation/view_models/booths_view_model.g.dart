// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'booths_view_model.dart';

// **************************************************************************
// RiverpodGenerator
// **************************************************************************

// GENERATED CODE - DO NOT MODIFY BY HAND
// ignore_for_file: type=lint, type=warning
/// The event's booths keyed by token hash, loaded once at start.

@ProviderFor(BoothsViewModel)
final boothsViewModelProvider = BoothsViewModelProvider._();

/// The event's booths keyed by token hash, loaded once at start.
final class BoothsViewModelProvider
    extends $AsyncNotifierProvider<BoothsViewModel, Map<String, Booth>> {
  /// The event's booths keyed by token hash, loaded once at start.
  BoothsViewModelProvider._()
    : super(
        from: null,
        argument: null,
        retry: null,
        name: r'boothsViewModelProvider',
        isAutoDispose: false,
        dependencies: null,
        $allTransitiveDependencies: null,
      );

  @override
  String debugGetCreateSourceHash() => _$boothsViewModelHash();

  @$internal
  @override
  BoothsViewModel create() => BoothsViewModel();
}

String _$boothsViewModelHash() => r'69f3b7c3aab7b20e8c4ed4f68899540f40386e96';

/// The event's booths keyed by token hash, loaded once at start.

abstract class _$BoothsViewModel extends $AsyncNotifier<Map<String, Booth>> {
  FutureOr<Map<String, Booth>> build();
  @$mustCallSuper
  @override
  WhenComplete runBuild() {
    final ref =
        this.ref as $Ref<AsyncValue<Map<String, Booth>>, Map<String, Booth>>;
    final element =
        ref.element
            as $ClassProviderElement<
              AnyNotifier<AsyncValue<Map<String, Booth>>, Map<String, Booth>>,
              AsyncValue<Map<String, Booth>>,
              Object?,
              Object?
            >;
    return element.handleCreate(ref, build);
  }
}
