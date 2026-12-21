"""Build the Flutter release snapshots used by the desktop and phone packages."""
import os
from pathlib import Path
from concurrent.futures import ThreadPoolExecutor
import subprocess as sp

root = Path(__file__).resolve().parents[2]
cache = Path(os.environ["FLUTTER_ROOT"]) / "bin/cache"
engine = cache / "artifacts/engine"
out = root / "build/ui"
out.mkdir(parents=True, exist_ok=True)
registrant = "package:arman_vpn/public_registrant.dart"
targets = {
    "windows": "windows-x64-release",
    "arm64-v8a": "android-arm64-release/windows-x64",
    "armeabi-v7a": "android-arm-release/windows-x64",
    "x86_64": "android-x64-release/windows-x64",
}

def compile_kernel(platform):
    args = [
        cache / "dart-sdk/bin/dartaotruntime.exe",
        engine / "windows-x64/frontend_server_aot.dart.snapshot",
        "--sdk-root", (engine / "common/flutter_patched_sdk_product").as_posix() + "/",
        "--target=flutter", "--no-print-incremental-dependencies",
        "-DAPP_VERSION=1.0.24", "-Ddart.vm.product=true", "-Ddart.vm.profile=false",
        "--delete-tostring-package-uri=dart:ui", "--delete-tostring-package-uri=package:flutter",
        "--aot", "--tfa", "--target-os", platform,
        "--packages", ".dart_tool/package_config.json",
        "--output-dill", out / (platform + ".dill"),
        "--source", registrant, "--source", "package:flutter/src/dart_plugin_registrant.dart",
        "-Dflutter.dart_plugin_registrant=" + registrant,
        "package:arman_vpn/main.dart",
    ]
    sp.run(args, cwd=root/"app", check=True)

def build(target):
    folder = out / target
    folder.mkdir(exist_ok=True)
    windows = target == "windows"
    binary = folder / ("app.so" if windows else "libapp.so")
    command = [engine / targets[target] / "gen_snapshot.exe", "--snapshot_kind=app-aot-elf",
               "--elf=" + str(binary), "--strip"]
    if target == "armeabi-v7a":
        command.append("--no-use-integer-division")
    command.append(out / ("windows.dill" if windows else "android.dill"))
    sp.run(command, cwd=root/"app", check=True)
    print(target, binary.stat().st_size, flush=True)

if __name__ == "__main__":
    with ThreadPoolExecutor(2) as pool:
        list(pool.map(compile_kernel, ("windows","android")))
        list(pool.map(build, targets))
