import 'package:ar_ctf/core/theme/app_theme.dart';
import 'package:ar_ctf/features/scan/presentation/screens/flags_screen.dart';
import 'package:ar_ctf/features/scan/presentation/screens/scan_screen.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

Future<void> main() async {
  WidgetsFlutterBinding.ensureInitialized();
  //! the corner mapping is only validated in portrait
  await SystemChrome.setPreferredOrientations([DeviceOrientation.portraitUp]);
  runApp(const ProviderScope(child: App()));
}

final _router = GoRouter(
  routes: [
    GoRoute(
      path: '/',
      builder: (_, _) => const ScanScreen(),
      routes: [
        GoRoute(
          path: ScanScreen.flagsRoute.substring(1),
          builder: (_, _) => const FlagsScreen(),
        ),
      ],
    ),
  ],
);

class App extends StatelessWidget {
  const new({super.key});

  @override
  Widget build(BuildContext context) {
    return MaterialApp.router(
      title: 'AR CTF',
      theme: appTheme,
      routerConfig: _router,
    );
  }
}
