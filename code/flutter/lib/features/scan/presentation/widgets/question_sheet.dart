import 'dart:async';

import 'package:ar_ctf/features/scan/data/models/booth.dart';
import 'package:ar_ctf/features/scan/presentation/view_models/question_view_model.dart';
import 'package:ar_ctf/features/scan/presentation/widgets/flag_tile.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

/// Opens the question of [booth] in a sheet. The sheet holds the scan
/// [token], so it stays usable after the code leaves the frame (technical
/// direction, "Question and answer").
Future<void> showQuestionSheet(
  BuildContext context, {
  required Booth booth,
  required String token,
}) => showModalBottomSheet<void>(
  context: context,
  isScrollControlled: true,
  showDragHandle: true,
  useSafeArea: true,
  builder: (_) => QuestionSheet(booth: booth, token: token),
);

class QuestionSheet extends ConsumerStatefulWidget {
  const new({required this.booth, required this.token, super.key});

  /// Longest answer the API accepts (SPEC-002, 2.1).
  static const maxAnswerLength = 200;

  final Booth booth;
  final String token;

  @override
  ConsumerState<QuestionSheet> createState() => _QuestionSheetState();
}

class _QuestionSheetState extends ConsumerState<QuestionSheet> {
  static const _padding = 24.0;
  static const _gap = 16.0;
  static const _spinnerSize = 20.0;

  final _answer = TextEditingController();

  @override
  void dispose() {
    _answer.dispose();
    super.dispose();
  }

  void _submit() {
    if (_answer.text.trim().isEmpty) return;
    unawaited(
      ref
          .read(questionViewModelProvider(widget.booth.id).notifier)
          .submit(
            booth: widget.booth,
            token: widget.token,
            answer: _answer.text,
          ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final state = ref.watch(questionViewModelProvider(widget.booth.id));
    return Padding(
      padding: EdgeInsets.fromLTRB(
        _padding,
        0,
        _padding,
        _padding + MediaQuery.viewInsetsOf(context).bottom,
      ),
      child: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text(
            widget.booth.question,
            style: Theme.of(context).textTheme.titleLarge,
          ),
          const SizedBox(height: _gap),
          switch (state) {
            AsyncData(value: Solved(:final flag)) => Card.filled(
              child: FlagTile(
                flag: flag,
                subtitle: 'Submit this flag on CTFd.',
              ),
            ),
            AsyncData(:final value) => _answerForm(value),
            AsyncError() => const Text('Could not open this booth.'),
            _ => const LinearProgressIndicator(),
          },
        ],
      ),
    );
  }

  Widget _answerForm(QuestionState state) {
    final canSubmit = switch (state) {
      Answering(problem: AnswerProblem.unknownBooth) => false,
      Answering() => true,
      _ => false,
    };
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        TextField(
          controller: _answer,
          autofocus: true,
          maxLength: QuestionSheet.maxAnswerLength,
          enabled: state is! Submitting,
          textInputAction: TextInputAction.send,
          onSubmitted: canSubmit ? (_) => _submit() : null,
          decoration: InputDecoration(
            labelText: 'Answer',
            helperText: 'Ask the people at this booth.',
            errorText: _problem(state),
            errorMaxLines: 2,
          ),
        ),
        const SizedBox(height: _gap),
        FilledButton(
          onPressed: canSubmit ? _submit : null,
          child: state is Submitting
              ? const SizedBox.square(
                  dimension: _spinnerSize,
                  child: CircularProgressIndicator(strokeWidth: 2),
                )
              : const Text('Submit'),
        ),
      ],
    );
  }

  String? _problem(QuestionState state) => switch (state) {
    Answering(problem: AnswerProblem.wrong) =>
      "That's not it. Check with the booth staff and try again.",
    Answering(problem: AnswerProblem.unreachable) =>
      'Could not reach the server. Your answer is kept; try again.',
    Answering(problem: AnswerProblem.unknownBooth) =>
      'This code is no longer part of the event.',
    Waiting(:final secondsLeft) =>
      'Too many attempts. Try again in $secondsLeft s.',
    _ => null,
  };
}
