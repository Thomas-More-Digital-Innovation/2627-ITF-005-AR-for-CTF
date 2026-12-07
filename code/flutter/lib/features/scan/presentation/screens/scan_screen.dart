import 'dart:async';

import 'package:ar_ctf/features/scan/presentation/view_models/booths_view_model.dart';
import 'package:ar_ctf/features/scan/presentation/view_models/flags_view_model.dart';
import 'package:ar_ctf/features/scan/presentation/view_models/scan_view_model.dart';
import 'package:ar_ctf/features/scan/presentation/widgets/question_sheet.dart';
import 'package:ar_ctf/features/scan/presentation/widgets/tracked_codes_overlay.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:mobile_scanner/mobile_scanner.dart';

class ScanScreen extends ConsumerWidget {
  const new({super.key});

  /// Route of the flags screen, nested under this one.
  static const flagsRoute = '/flags';

  static const _cardMargin = EdgeInsets.all(16);

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final booths = ref.watch(boothsViewModelProvider);
    final flagCount = ref.watch(
      flagsViewModelProvider.select((flags) => flags.value?.length ?? 0),
    );
    // why: select, so the screen does not rebuild on every camera frame
    final boothInView = ref.watch(
      boothsInViewProvider.select((booths) => booths.isNotEmpty),
    );
    return Scaffold(
      appBar: AppBar(
        title: const Text('AR CTF'),
        actions: [
          IconButton(
            tooltip: 'Your flags',
            onPressed: () => context.go(flagsRoute),
            icon: Badge.count(
              count: flagCount,
              isLabelVisible: flagCount > 0,
              child: const Icon(Icons.flag_outlined),
            ),
          ),
        ],
      ),
      body: Stack(
        fit: StackFit.expand,
        children: [
          MobileScanner(
            controller: ref.watch(scanViewModelProvider.notifier).controller,
            // ponytail: shows the raw error; replace with the explicit permission
            // and "no camera" flows (technical direction, "Device support") when
            // the scan screen is designed
            errorBuilder: (context, error) => Center(
              child: Text(
                error.errorDetails?.message ?? error.errorCode.message,
                textAlign: TextAlign.center,
              ),
            ),
            overlayBuilder: (context, constraints) => TrackedCodesOverlay(
              size: constraints.biggest,
              onFlagTap: (inView) => unawaited(
                showQuestionSheet(
                  context,
                  booth: inView.booth,
                  token: inView.token,
                ),
              ),
            ),
          ),
          if (booths.isLoading)
            const Align(
              alignment: Alignment.topCenter,
              child: LinearProgressIndicator(),
            ),
          if (booths.hasError && !booths.hasValue)
            Align(
              alignment: Alignment.topCenter,
              child: Card(
                margin: _cardMargin,
                child: ListTile(
                  title: const Text('Could not load the booths.'),
                  subtitle: const Text('Check your connection and retry.'),
                  trailing: TextButton(
                    onPressed: ref
                        .read(boothsViewModelProvider.notifier)
                        .reload,
                    child: const Text('Retry'),
                  ),
                ),
              ),
            )
          else if (!boothInView)
            const Align(
              alignment: Alignment.bottomCenter,
              child: Card(
                margin: _cardMargin,
                child: ListTile(
                  leading: Icon(Icons.qr_code_scanner),
                  title: Text("Point the camera at a booth's QR code."),
                ),
              ),
            ),
        ],
      ),
    );
  }
}
