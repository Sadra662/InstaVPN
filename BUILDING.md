# Building InstaVPN

The public release is packaged on Windows x64. Start at the repository root with PowerShell 7.4+, Python 3.10+, Go 1.27.2, Flutter 3.50.2 (Dart 3.14.2), JDK 21, .NET Framework 4.x and an Android SDK containing platform 36, build-tools 36.0.0 and NDK 27.2.12479018. Set `ANDROID_HOME`, `JAVA_HOME` and `FLUTTER_ROOT` to the corresponding installations. Keep Go and Python on PATH.

## Prepare dependencies

The signed base APK and portable Windows archive provide native host components. Download both files from [Arman VPN v1.0.24](https://github.com/armanlife/arman-vpn-client/releases/tag/v1.0.24). Place them under the ignored `build` directory. The packager checks pinned SHA-256 values.

| Release file | Local input |
| --- | --- |
| Arman-VPN-Windows-x64.zip | build/base-win.zip |
| Arman-VPN-Android-universal.apk | build/base-universal.apk |

The Flutter engine, platform glue, existing plugins, fonts, flags and native dependencies are reused from these archives. The Windows TUN service and its signature remain together. The Android service retains the original JVM namespace while the application ID, receiver permission and startup authority are scoped to InstaVPN. The public source for the native hosts is included in `app` and `core`. See also [the upstream revision](https://github.com/armanlife/arman-vpn-client/tree/d42be7573ae36d512dd178b54b61304174a53c3e) and the [pinned Aether build](https://github.com/arman-org/Aether/tree/arman-v2.4.0-1). The latter is a separate WARP component originally from [Aether](https://github.com/CluvexStudio/Aether).

## Compile and package

```powershell
flutter precache --windows --android
Push-Location app
flutter pub get --enforce-lockfile
Pop-Location
Push-Location core
go mod download
go mod verify
go test -buildvcs=false -count=1 -timeout=180s ./...
go vet -buildvcs=false ./...
Pop-Location
./tools/public/build-core.ps1
python -B tools/public/build-ui.py
./tools/public/package.ps1
```

The Flutter helper consumes the generated package configuration and the matching SDK engine snapshots. The Android and Windows targets use separate kernels. The Dart registrant matches the plugins in the two native hosts. The assets used here retain their original logical names. If adding new assets or plugins, update both the native builds and the asset manifests. New Material symbols may need the matching full font under `build/ui/MaterialIcons-Regular.otf`.

The Go helper stages generated resources and mobile bindings under `build`. The app and core retain version 1.0.24, with separate public release tags. No shared relay key or official updater key is needed. The output files are `build/InstaVPN.exe` and `build/InstaVPN-aligned.apk`.

## Sign and verify

Use your own Android keystore outside this checkout. Enter the password when prompted. Never commit signing keys or passwords.

```powershell
$tools = Join-Path $env:ANDROID_HOME 'build-tools/36.0.0'
& "$tools/apksigner.bat" sign --ks $env:INSTA_KEYSTORE --v1-signing-enabled false --v2-signing-enabled true --v3-signing-enabled true --v4-signing-enabled false --out build/InstaVPN.apk build/InstaVPN-aligned.apk
& "$tools/apksigner.bat" verify --verbose --print-certs build/InstaVPN.apk
& "$tools/zipalign.exe" -c -P 16 4 build/InstaVPN.apk
$check = Start-Process -FilePath ./build/InstaVPN.exe -ArgumentList '--verify-only' -WindowStyle Hidden -PassThru -Wait
if ($check.ExitCode) { throw 'Launcher verification failed' }
Get-FileHash build/InstaVPN.exe, build/InstaVPN.apk
```

The launcher verification mode extracts a test runtime under the current directory and checks its contents without starting the VPN. A self-signed rebuild cannot replace an install signed with another key. Signatures, timestamps and archive ordering may cause independent builds to differ. The Android signing certificate fingerprint for v1.0.24-insta.3 is `cdcea714a468d838d85ea607e10edc6b2049eb2ea0ab046263767d381ac3c4ec` (SHA-256).

The other packaging scripts in `scripts` are inherited from upstream. They use different naming and signing conventions.
