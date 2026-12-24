import 'dart:async';

import 'package:ar_ctf/features/scan/data/models/answer_result.dart';
import 'package:ar_ctf/features/scan/data/models/booth.dart';
import 'package:ar_ctf/features/scan/data/models/obtained_flag.dart';
import 'package:ar_ctf/features/scan/data/repositories/answer_repository.dart';
import 'package:ar_ctf/features/scan/data/repositories/flag_repository.dart';
import 'package:ar_ctf/features/scan/presentation/view_models/booths_view_model.dart';
import 'package:ar_ctf/features/scan/presentation/view_models/flags_view_model.dart';
import 'package:riverpod_annotation/riverpod_annotation.dart';

part 'question_view_model.g.dart';

sealed class QuestionState {
  const new();
}

/// Waiting for an answer; [problem] explains why the last attempt failed.
final class Answering extends QuestionState {
  const new({this.problem});

  final AnswerProblem? problem;
}

enum AnswerProblem { wrong, unreachable, unknownBooth }

final class Submitting extends QuestionState {
  const new();
}

/// Rate limited: no attempts until the countdown reaches zero.
final class Waiting extends QuestionState {
  const new(this.secondsLeft);

  final int secondsLeft;
}

final class Solved extends QuestionState {
  const new(this.flag);

  final String flag;
}

/// The question sheet of one booth. A booth solved earlier opens solved.
@riverpod
class QuestionViewModel extends _$QuestionViewModel {
  static const _tick = Duration(seconds: 1);

  Timer? _countdown;

  @override
  Future<QuestionState> build(int boothId) async {
    ref.onDispose(() => _countdown?.cancel());
    final flags = await ref.watch(flagRepositoryProvider).all();
    for (final obtained in flags) {
      if (obtained.boothId == boothId) return Solved(obtained.flag);
    }
    return const Answering();
  }

  /// Checks [answer]. On a network failure the state returns to answering,
  /// so the typed answer stays in the field for a retry.
  Future<void> submit({
    required Booth booth,
    required String token,
    required String answer,
  }) async {
    if (state.value is! Answering) return;
    state = const AsyncData(Submitting());
    AnswerResult result;
    try {
      result = await ref
          .read(answerRepositoryProvider)
          .submit(boothId: booth.id, token: token, answer: answer);
    } on Exception {
      if (ref.mounted) {
        state = const AsyncData(Answering(problem: AnswerProblem.unreachable));
      }
      return;
    }
    if (!ref.mounted) return;
    switch (result) {
      case Correct(:final flag):
        state = AsyncData(Solved(flag));
        await ref
            .read(flagRepositoryProvider)
            .save(
              ObtainedFlag(
                boothId: booth.id,
                question: booth.question,
                flag: flag,
              ),
            );
        ref.invalidate(flagsViewModelProvider);
      case Wrong():
        state = const AsyncData(Answering(problem: AnswerProblem.wrong));
      case RateLimited(:final retryAfter):
        _wait(retryAfter);
      case UnknownBooth():
        state = const AsyncData(Answering(problem: AnswerProblem.unknownBooth));
        ref.read(boothsViewModelProvider.notifier).reload();
    }
  }

  void _wait(Duration retryAfter) {
    state = AsyncData(Waiting(retryAfter.inSeconds));
    _countdown?.cancel();
    _countdown = Timer.periodic(_tick, (timer) {
      state = AsyncData(switch (state.value) {
        Waiting(:final secondsLeft) when secondsLeft > 1 => Waiting(
          secondsLeft - 1,
        ),
        _ => const Answering(),
      });
      if (state.value is! Waiting) timer.cancel();
    });
  }
}
