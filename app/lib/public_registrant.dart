import 'dart:io';
import 'package:file_selector_android/file_selector_android.dart';
import 'package:file_selector_windows/file_selector_windows.dart';
import 'package:webview_flutter_android/webview_flutter_android.dart';

// Register the Dart implementations corresponding to the packaged native plugins.
@pragma('vm:entry-point')
class _PluginRegistrant {
  @pragma('vm:entry-point')
  static void register() {
    if (Platform.isWindows) {
      FileSelectorWindows.registerWith();
    } else if (Platform.isAndroid) {
      FileSelectorAndroid.registerWith();
      AndroidWebViewPlatform.registerWith();
    }
  }
}
