// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'flags_view_model.dart';

// **************************************************************************
// RiverpodGenerator
// **************************************************************************

// GENERATED CODE - DO NOT MODIFY BY HAND
// ignore_for_file: type=lint, type=warning

@ProviderFor(flagsViewModel)
final flagsViewModelProvider = FlagsViewModelProvider._();

final class FlagsViewModelProvider
    extends
        $FunctionalProvider<
          AsyncValue<List<ObtainedFlag>>,
          List<ObtainedFlag>,
          FutureOr<List<ObtainedFlag>>
        >
    with
        $FutureModifier<List<ObtainedFlag>>,
        $FutureProvider<List<ObtainedFlag>> {
  FlagsViewModelProvider._()
    : super(
        from: null,
        argument: null,
        retry: null,
        name: r'flagsViewModelProvider',
        isAutoDispose: true,
        dependencies: null,
        $allTransitiveDependencies: null,
      );

  @override
  String debugGetCreateSourceHash() => _$flagsViewModelHash();

  @$internal
  @override
  $FutureProviderElement<List<ObtainedFlag>> $createElement(
    $ProviderPointer pointer,
  ) => $FutureProviderElement(pointer);

  @override
  FutureOr<List<ObtainedFlag>> create(Ref ref) {
    return flagsViewModel(ref);
  }
}

String _$flagsViewModelHash() => r'5148b6a65d46dd979989bc1aef4f6be4884a55ab';
