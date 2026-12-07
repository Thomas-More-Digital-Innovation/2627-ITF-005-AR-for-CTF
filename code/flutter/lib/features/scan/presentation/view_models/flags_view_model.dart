import 'package:ar_ctf/features/scan/data/models/obtained_flag.dart';
import 'package:ar_ctf/features/scan/data/repositories/flag_repository.dart';
import 'package:riverpod_annotation/riverpod_annotation.dart';

part 'flags_view_model.g.dart';

@riverpod
Future<List<ObtainedFlag>> flagsViewModel(Ref ref) =>
    ref.watch(flagRepositoryProvider).all();
