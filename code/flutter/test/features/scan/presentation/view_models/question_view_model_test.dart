import 'dart:async';
import 'dart:io';

import 'package:ar_ctf/core/storage/preferences.dart';
import 'package:ar_ctf/features/scan/data/models/answer_result.dart';
import 'package:ar_ctf/features/scan/data/models/booth.dart';
import 'package:ar_ctf/features/scan/data/repositories/answer_repository.dart';
import 'package:ar_ctf/features/scan/data/repositories/flag_repository.dart';
import 'package:ar_ctf/features/scan/presentation/view_models/question_view_model.dart';
import 'package:fake_async/fake_async.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:shared_preferences/shared_preferences.dart';
import 'package:shared_preferences_platform_interface/in_memory_shared_preferences_async.dart';
import 'package:shared_preferences_platform_interface/shared_preferences_async_platform_interface.dart';

class _FakeAnswers implements AnswerRepository {
  Future<AnswerResult> Function() next = () async => const Wrong();

  @override
  Future<AnswerResult> submit({
    required int boothId,
    required String token,
    required String answer,
  }) => next();
}

void main() {
  const booth = Booth(id: 7, tokenHash: 'h', question: 'Q?', presentation: '');
  final provider = questionViewModelProvider(booth.id);

  late _FakeAnswers answers;
  late ProviderContainer container;

  setUp(() {
    SharedPreferencesAsyncPlatform.instance =
        InMemorySharedPreferencesAsync.empty();
    answers = _FakeAnswers();
    container = ProviderContainer.test(
      overrides: [
        preferencesProvider.overrideWithValue(SharedPreferencesAsync()),
        answerRepositoryProvider.overrideWithValue(answers),
      ],
    )..listen(provider, (_, _) {});
  });

  Future<QuestionState> submit() async {
    await container.read(provider.future);
    await container
        .read(provider.notifier)
        .submit(booth: booth, token: 't', answer: 'a');
    return container.read(provider).requireValue;
  }

  test('a correct answer solves the booth and keeps the flag', () async {
    answers.next = () async => const Correct('CTF{x}');
    expect(await submit(), isA<Solved>());
    final saved = await container.read(flagRepositoryProvider).all();
    expect(saved.single.flag, 'CTF{x}');
    expect(saved.single.question, 'Q?');
  });

  test('a booth solved earlier opens solved', () async {
    answers.next = () async => const Correct('CTF{x}');
    await submit();
    container.invalidate(provider);
    expect(await container.read(provider.future), isA<Solved>());
  });

  test('a wrong answer asks again', () async {
    expect(
      await submit(),
      isA<Answering>().having((s) => s.problem, 'problem', AnswerProblem.wrong),
    );
  });

  test('an unreachable API returns to answering for a retry', () async {
    answers.next = () => throw const SocketException('offline');
    expect(
      await submit(),
      isA<Answering>().having(
        (s) => s.problem,
        'problem',
        AnswerProblem.unreachable,
      ),
    );
  });

  test('rate limiting counts down, then allows answering again', () async {
    await container.read(provider.future);
    answers.next = () async => const RateLimited(Duration(seconds: 2));
    fakeAsync((async) {
      unawaited(
        container
            .read(provider.notifier)
            .submit(booth: booth, token: 't', answer: 'a'),
      );
      async.flushMicrotasks();
      QuestionState state() => container.read(provider).requireValue;
      expect(state(), isA<Waiting>().having((s) => s.secondsLeft, 'left', 2));
      async.elapse(const Duration(seconds: 1));
      expect(state(), isA<Waiting>().having((s) => s.secondsLeft, 'left', 1));
      async.elapse(const Duration(seconds: 1));
      expect(state(), isA<Answering>());
    });
  });
}
