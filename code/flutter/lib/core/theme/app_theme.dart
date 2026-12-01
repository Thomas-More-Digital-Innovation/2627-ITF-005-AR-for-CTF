import 'package:flutter/material.dart';

const _primary = Color(0xFFD6542D);
const _text = Color(0xFF000000);
const _background = Color(0xFFFFFFFF);

final ThemeData appTheme = ThemeData(
  useMaterial3: true,
  colorScheme: ColorScheme.fromSeed(seedColor: _primary).copyWith(
    primary: _primary,
    onPrimary: _text,
    surface: _background,
    onSurface: _text,
  ),
  scaffoldBackgroundColor: _background,
);
