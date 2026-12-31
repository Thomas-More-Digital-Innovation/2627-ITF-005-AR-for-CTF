import 'dart:convert';

import 'package:crypto/crypto.dart';
import 'package:flutter/foundation.dart';

/// A booth as participants see it (SPEC-002, 4.1): no token, answers or flag.
@immutable
class Booth {
  const new({
    required this.id,
    required this.tokenHash,
    required this.question,
    required this.presentation,
  });

  /// Throws a [FormatException] or [TypeError] on a malformed entry.
  factory fromJson(Map<String, Object?> json) => Booth(
    id: json['id']! as int,
    tokenHash: json['tokenHash']! as String,
    question: json['question']! as String,
    presentation: json['presentation']! as String,
  );

  final int id;
  final String tokenHash;
  final String question;
  final String presentation;

  /// Parses a `GET /booths` body into booths keyed by token hash.
  static Map<String, Booth> listFromJson(String body) {
    final booths = [
      for (final item in jsonDecode(body) as List<Object?>)
        Booth.fromJson(item! as Map<String, Object?>),
    ];
    return {for (final booth in booths) booth.tokenHash: booth};
  }

  @override
  bool operator ==(Object other) =>
      other is Booth &&
      other.id == id &&
      other.tokenHash == tokenHash &&
      other.question == question &&
      other.presentation == presentation;

  @override
  int get hashCode => Object.hash(id, tokenHash, question, presentation);
}

const _payloadPrefix = 'arctf://b/';

/// The scan token in a QR payload `arctf://b/<token>`, or null for any other
/// code (technical direction, "QR payload and print").
String? scanToken(String payload) => switch (payload) {
  final p
      when p.startsWith(_payloadPrefix) && p.length > _payloadPrefix.length =>
    p.substring(_payloadPrefix.length),
  _ => null,
};

/// Lowercase hex SHA-256 of [token], as the API sends it in `tokenHash`.
String tokenHash(String token) => sha256.convert(utf8.encode(token)).toString();
