import 'package:ar_ctf/features/scan/data/models/booth.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  group('scanToken', () {
    test('returns the token of an event payload', () {
      expect(scanToken('arctf://b/abc_-123'), 'abc_-123');
    });

    test('ignores other codes and an empty token', () {
      expect(scanToken('https://example.com'), isNull);
      expect(scanToken('arctf://b/'), isNull);
      expect(scanToken('ARCTF://b/abc'), isNull);
    });
  });

  test('tokenHash is the lowercase hex SHA-256 of the token', () {
    expect(
      tokenHash('abc'),
      'ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad',
    );
  });

  test('listFromJson keys booths by token hash', () {
    final booths = Booth.listFromJson(
      '[{"id":1,"tokenHash":"h1","question":"Q?","presentation":"flag"}]',
    );
    expect(booths, {
      'h1': const Booth(
        id: 1,
        tokenHash: 'h1',
        question: 'Q?',
        presentation: 'flag',
      ),
    });
  });
}
