import 'dart:convert';
import 'dart:io';

import 'package:ar_ctf/core/api/api_client.dart';
import 'package:ar_ctf/features/scan/data/models/answer_result.dart';
import 'package:http/http.dart' as http;
import 'package:riverpod_annotation/riverpod_annotation.dart';

part 'answer_repository.g.dart';

class AnswerRepository {
  new(this._api);

  final ApiClient _api;

  /// Sends [answer] with the scan [token] that proves the code was seen.
  /// Throws when the API cannot be reached or answers unexpectedly.
  Future<AnswerResult> submit({
    required int boothId,
    required String token,
    required String answer,
  }) async => answerResultFrom(
    await _api.postJson('booths/$boothId/answers', {
      'token': token,
      'answer': answer,
    }),
  );
}

/// Maps a `POST /booths/{id}/answers` response to its result (SPEC-002, 4.1).
/// Throws an [ApiException] for any other status.
AnswerResult answerResultFrom(http.Response response) =>
    switch (response.statusCode) {
      HttpStatus.ok => switch (jsonDecode(response.body)) {
        {'correct': true, 'flag': final String flag} => Correct(flag),
        {'correct': false} => const Wrong(),
        _ => throw const FormatException('unexpected answer body'),
      },
      HttpStatus.tooManyRequests => RateLimited(
        Duration(
          seconds:
              int.tryParse(response.headers['retry-after'] ?? '') ??
              _defaultRetrySeconds,
        ),
      ),
      HttpStatus.notFound => const UnknownBooth(),
      final status => throw ApiException(status),
    };

// why: the window of the API's rate limit, used when Retry-After is missing
const _defaultRetrySeconds = 60;

@riverpod
AnswerRepository answerRepository(Ref ref) =>
    AnswerRepository(ref.watch(apiClientProvider));
