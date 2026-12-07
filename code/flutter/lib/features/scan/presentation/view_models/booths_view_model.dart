import 'package:ar_ctf/features/scan/data/models/booth.dart';
import 'package:ar_ctf/features/scan/data/repositories/booth_repository.dart';
import 'package:riverpod_annotation/riverpod_annotation.dart';

part 'booths_view_model.g.dart';

/// The event's booths keyed by token hash, loaded once at start.
@Riverpod(keepAlive: true)
class BoothsViewModel extends _$BoothsViewModel {
  @override
  Future<Map<String, Booth>> build() =>
      ref.watch(boothRepositoryProvider).load();

  void reload() => ref.invalidateSelf();
}
