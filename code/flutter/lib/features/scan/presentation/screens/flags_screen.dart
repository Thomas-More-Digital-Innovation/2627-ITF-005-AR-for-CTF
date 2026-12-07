import 'package:ar_ctf/features/scan/presentation/view_models/flags_view_model.dart';
import 'package:ar_ctf/features/scan/presentation/widgets/flag_tile.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

/// The flags the participant obtained, to copy into CTFd.
class FlagsScreen extends ConsumerWidget {
  const new({super.key});

  static const _padding = EdgeInsets.all(24);

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    return Scaffold(
      appBar: AppBar(title: const Text('Your flags')),
      body: switch (ref.watch(flagsViewModelProvider)) {
        AsyncData(value: []) => const Center(
          child: Padding(
            padding: _padding,
            child: Text(
              "No flags yet. Scan a booth's QR code and answer its question.",
              textAlign: TextAlign.center,
            ),
          ),
        ),
        AsyncData(:final value) => ListView(
          children: [
            const ListTile(
              leading: Icon(Icons.info_outline),
              title: Text('Submit each flag on CTFd to score.'),
            ),
            for (final obtained in value)
              FlagTile(flag: obtained.flag, subtitle: obtained.question),
          ],
        ),
        AsyncError() => const Center(child: Text('Could not load your flags.')),
        _ => const Center(child: CircularProgressIndicator()),
      },
    );
  }
}
