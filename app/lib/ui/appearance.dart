import 'package:material_ui/material_ui.dart';
import 'package:flutter_svg/flutter_svg.dart';

import '../app_settings.dart';

/// The shared palette for navigation, home, welcome and the app mark.
@immutable
class AppPalette extends ThemeExtension<AppPalette> {
  const AppPalette(this.appearance, this.brightness);

  final Appearance appearance;
  final Brightness brightness;

  static AppPalette of(BuildContext context) =>
      Theme.of(context).extension<AppPalette>() ??
      AppPalette(Appearance.blue, Theme.of(context).brightness);

  bool get dark => brightness == Brightness.dark;
  bool get monochrome =>
      appearance == Appearance.white || appearance == Appearance.black;

  Color get seed => switch (appearance) {
    Appearance.blue => const Color(0xFF145CF2),
    Appearance.copper => const Color(0xFFAD482D),
    Appearance.white => const Color(0xFF333333),
    Appearance.black => const Color(0xFFE0E0E0),
  };

  Color get background => switch (appearance) {
    Appearance.blue => dark ? const Color(0xFF0C1424) : const Color(0xFFF3F7FF),
    Appearance.copper => dark ? const Color(0xFF1E1A19) : const Color(0xFFFAF6F0),
    Appearance.white => Colors.white,
    Appearance.black => Colors.black,
  };

  Color get panel => switch (appearance) {
    Appearance.blue => dark ? const Color(0xFF16233A) : Colors.white,
    Appearance.copper => dark ? const Color(0xFF282220) : Colors.white,
    Appearance.white => Colors.white,
    Appearance.black => const Color(0xFF111111),
  };

  Color get navigation => switch (appearance) {
    Appearance.blue => dark ? const Color(0xFF101A2C) : const Color(0xFFE7EFFF),
    Appearance.copper => dark ? const Color(0xFF211B19) : const Color(0xFFF2E8DD),
    Appearance.white => const Color(0xFFF7F7F7),
    Appearance.black => const Color(0xFF080808),
  };

  ColorScheme get scheme {
    final colors = ColorScheme.fromSeed(
      seedColor: seed,
      brightness: brightness,
      dynamicSchemeVariant: monochrome
          ? DynamicSchemeVariant.monochrome
          : DynamicSchemeVariant.tonalSpot,
    );
    return colors.copyWith(
      surface: background,
      surfaceContainerLow: panel,
      surfaceContainer: panel,
    );
  }

  Color get heroTop => monochrome
      ? background
      : Color.alphaBlend(seed.withValues(alpha: dark ? 0.13 : 0.07), background);

  Color get offButton => monochrome
      ? (dark ? const Color(0xFF1A1A1A) : const Color(0xFFF1F1F1))
      : Color.alphaBlend(seed.withValues(alpha: dark ? 0.20 : 0.09), panel);

  @override
  AppPalette copyWith({Appearance? appearance, Brightness? brightness}) =>
      AppPalette(appearance ?? this.appearance, brightness ?? this.brightness);

  @override
  AppPalette lerp(covariant AppPalette? other, double t) =>
      other == null || t < 0.5 ? this : other;
}

String appearanceName(Appearance appearance, String language) {
  final (en, fa, ar) = switch (appearance) {
    Appearance.blue => ('Blue', 'آبی', 'أزرق'),
    Appearance.white => ('Pure White', 'سفید خالص', 'أبيض نقي'),
    Appearance.black => ('Pure Black', 'مشکی خالص', 'أسود نقي'),
    Appearance.copper => ('Copper', 'مسی', 'نحاسي'),
  };
  return switch (language) {
    'fa' => fa,
    'ar' => ar,
    _ => en,
  };
}

class AppearanceLogo extends StatelessWidget {
  const AppearanceLogo({super.key, required this.appearance, required this.size});

  final Appearance appearance;
  final double size;

  @override
  Widget build(BuildContext context) {
    if (appearance == Appearance.blue) {
      return Image.asset(
        'assets/logo.png',
        width: size,
        height: size,
        filterQuality: FilterQuality.medium,
        excludeFromSemantics: true,
      );
    }
    final (tile, border, left, right, spark) = switch (appearance) {
      Appearance.white => ('#FFFFFF', '#BBBBBB', '#5A5A5A', '#202020', '#202020'),
      Appearance.black => ('#080808', '#6D6D6D', '#B4B4B4', '#FFFFFF', '#FFFFFF'),
      Appearance.copper => ('#422820', '#B67459', '#DE825D', '#FFD3B0', '#FFF6E9'),
      Appearance.blue => throw StateError('The blue mark uses the original asset'),
    };
    return SvgPicture.string(
      '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 128 128">'
      '<rect x="2" y="2" width="124" height="124" rx="29" fill="$tile" stroke="$border" stroke-width="4"/>'
      '<path fill="$left" d="M18 37 Q16.5 34 20 34 H34 Q44 34 48 42 L71 86 L62 103 Q56 106 51 98 Z"/>'
      '<path fill="$right" d="M44.7 86 Q50.6 93.3 56 82.4 L81.6 31.7 Q85.5 24 94 24 H109 Q112 24 110.6 26.8 L73 99 Q69.3 106 62 106 Q54.6 106 51 98 Z"/>'
      '<path fill="$spark" d="M61 21 Q62 18 63 21 C65.3 30 68 33 76 35 Q79 36 76 37 C68 39 65 42 63 51 Q62 54 61 51 C59 42 56 39 48 37 Q45 36 48 35 C56 33 59 30 61 21 Z"/>'
      '</svg>',
      width: size,
      height: size,
      excludeFromSemantics: true,
    );
  }
}
