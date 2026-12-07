import 'package:ar_ctf/core/api/api_client.dart';
import 'package:ar_ctf/features/scan/data/models/answer_result.dart';
import 'package:ar_ctf/features/scan/data/repositories/answer_repository.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;

void main() {
  group('answerResultFrom', () {
    test('a correct answer carries the flag', () {
      final result = answerResultFrom(
        http.Response('{"correct":true,"flag":"CTF{x}"}', 200),
      );
      expect(result, isA<Correct>().having((r) => r.flag, 'flag', 'CTF{x}'));
    });

    test('a wrong answer', () {
      expect(
        answerResultFrom(http.Response('{"correct":false}', 200)),
        isA<Wrong>(),
      );
    });

    test('rate limited uses Retry-After', () {
      final result = answerResultFrom(
        http.Response('{}', 429, headers: {'retry-after': '42'}),
      );
      expect(
        result,
        isA<RateLimited>().having(
          (r) => r.retryAfter,
          'retryAfter',
          const Duration(seconds: 42),
        ),
      );
    });

    test('not found means the cached booth is stale', () {
      expect(answerResultFrom(http.Response('{}', 404)), isA<UnknownBooth>());
    });

    test('any other status throws', () {
      expect(
        () => answerResultFrom(http.Response('{}', 500)),
        throwsA(isA<ApiException>()),
      );
    });

    test('a correct answer without a flag throws', () {
      expect(
        () => answerResultFrom(http.Response('{"correct":true}', 200)),
        throwsFormatException,
      );
    });
  });
}
