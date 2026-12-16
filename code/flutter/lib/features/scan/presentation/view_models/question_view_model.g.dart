// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'question_view_model.dart';

// **************************************************************************
// RiverpodGenerator
// **************************************************************************

// GENERATED CODE - DO NOT MODIFY BY HAND
// ignore_for_file: type=lint, type=warning
/// The question sheet of one booth. A booth solved earlier opens solved.

@ProviderFor(QuestionViewModel)
final questionViewModelProvider = QuestionViewModelFamily._();

/// The question sheet of one booth. A booth solved earlier opens solved.
final class QuestionViewModelProvider
    extends $AsyncNotifierProvider<QuestionViewModel, QuestionState> {
  /// The question sheet of one booth. A booth solved earlier opens solved.
  QuestionViewModelProvider._({
    required QuestionViewModelFamily super.from,
    required int super.argument,
  }) : super(
         retry: null,
         name: r'questionViewModelProvider',
         isAutoDispose: true,
         dependencies: null,
         $allTransitiveDependencies: null,
       );

  @override
  String debugGetCreateSourceHash() => _$questionViewModelHash();

  @override
  String toString() {
    return r'questionViewModelProvider'
        ''
        '($argument)';
  }

  @$internal
  @override
  QuestionViewModel create() => QuestionViewModel();

  @override
  bool operator ==(Object other) {
    return other is QuestionViewModelProvider && other.argument == argument;
  }

  @override
  int get hashCode {
    return argument.hashCode;
  }
}

String _$questionViewModelHash() => r'b29f86555cc81866bb764a939478e72a2bd4225e';

/// The question sheet of one booth. A booth solved earlier opens solved.

final class QuestionViewModelFamily extends $Family
    with
        $ClassFamilyOverride<
          QuestionViewModel,
          AsyncValue<QuestionState>,
          QuestionState,
          FutureOr<QuestionState>,
          int
        > {
  QuestionViewModelFamily._()
    : super(
        retry: null,
        name: r'questionViewModelProvider',
        dependencies: null,
        $allTransitiveDependencies: null,
        isAutoDispose: true,
      );

  /// The question sheet of one booth. A booth solved earlier opens solved.

  QuestionViewModelProvider call(int boothId) =>
      QuestionViewModelProvider._(argument: boothId, from: this);

  @override
  String toString() => r'questionViewModelProvider';
}

/// The question sheet of one booth. A booth solved earlier opens solved.

abstract class _$QuestionViewModel extends $AsyncNotifier<QuestionState> {
  late final _$args = ref.$arg as int;
  int get boothId => _$args;

  FutureOr<QuestionState> build(int boothId);
  @$mustCallSuper
  @override
  WhenComplete runBuild() {
    final ref = this.ref as $Ref<AsyncValue<QuestionState>, QuestionState>;
    final element =
        ref.element
            as $ClassProviderElement<
              AnyNotifier<AsyncValue<QuestionState>, QuestionState>,
              AsyncValue<QuestionState>,
              Object?,
              Object?
            >;
    return element.handleCreate(ref, () => build(_$args));
  }
}
