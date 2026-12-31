import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

/// An obtained CTFd flag with a copy action.
class FlagTile extends StatelessWidget {
  const new({required this.flag, required this.subtitle, super.key});

  final String flag;
  final String subtitle;

  @override
  Widget build(BuildContext context) {
    return ListTile(
      title: SelectableText(
        flag,
        style: Theme.of(context).textTheme.bodyLarge
            ?.copyWith(fontFamily: 'monospace'),
      ),
      subtitle: Text(subtitle),
      trailing: _CopyButton(text: flag),
    );
  }
}

class _CopyButton extends StatefulWidget {
  const new({required this.text});

  final String text;

  @override
  State<_CopyButton> createState() => _CopyButtonState();
}

class _CopyButtonState extends State<_CopyButton> {
  static const _feedback = Duration(seconds: 2);

  Timer? _reset;

  bool get _copied => _reset?.isActive ?? false;

  Future<void> _copy() async {
    await Clipboard.setData(ClipboardData(text: widget.text));
    if (!mounted) return;
    _reset?.cancel();
    setState(
      () => _reset = Timer(_feedback, () => mounted ? setState(() {}) : null),
    );
  }

  @override
  void dispose() {
    _reset?.cancel();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return IconButton(
      tooltip: _copied ? 'Copied' : 'Copy flag',
      icon: Icon(_copied ? Icons.check : Icons.copy),
      onPressed: _copy,
    );
  }
}
