import 'package:flutter/foundation.dart';

/// A CTFd flag the participant earned, kept on the device so it can be copied
/// again later (technical direction, "Question and answer").
@immutable
class ObtainedFlag {
  const new({
    required this.boothId,
    required this.question,
    required this.flag,
  });

  factory fromJson(Map<String, Object?> json) => ObtainedFlag(
    boothId: json['boothId']! as int,
    question: json['question']! as String,
    flag: json['flag']! as String,
  );

  final int boothId;
  final String question;
  final String flag;

  Map<String, Object?> toJson() => {
    'boothId': boothId,
    'question': question,
    'flag': flag,
  };

  @override
  bool operator ==(Object other) =>
      other is ObtainedFlag &&
      other.boothId == boothId &&
      other.question == question &&
      other.flag == flag;

  @override
  int get hashCode => Object.hash(boothId, question, flag);
}
