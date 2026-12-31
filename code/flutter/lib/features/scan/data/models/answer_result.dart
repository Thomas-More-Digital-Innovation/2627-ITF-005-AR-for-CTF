/// The API's verdict on one answer attempt (SPEC-002, 4.1).
sealed class AnswerResult {
  const new();
}

final class Correct extends AnswerResult {
  const new(this.flag);

  final String flag;
}

final class Wrong extends AnswerResult {
  const new();
}

final class RateLimited extends AnswerResult {
  const new(this.retryAfter);

  final Duration retryAfter;
}

/// The booth or its token is no longer known to the API, so the cached
/// booths are stale.
final class UnknownBooth extends AnswerResult {
  const new();
}
