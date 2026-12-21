#Requires -Version 7.4
# Run from the repository root after compiling the UI and core.
$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
$build = Join-Path (Get-Location) 'build'
$sdk = Join-Path $env:ANDROID_HOME 'build-tools\36.0.0'
$resources = Join-Path $build 'res'
New-Item -ItemType Directory -Force -Path "$resources\drawable" | Out-Null
foreach ($icon in 'ic_launcher_monochrome.xml','ic_stat_logo.xml') {
    Copy-Item -LiteralPath "app\android\app\src\main\res\drawable\$icon" -Destination "$resources\drawable" -Force
}
& "$sdk\aapt2.exe" compile --dir $resources -o "$build\compiled.zip"
& "$sdk\aapt2.exe" link -I "$env:ANDROID_HOME\platforms\android-36\android.jar" --no-auto-version --min-sdk-version 24 --manifest tools/public/AndroidManifest.xml -o "$build\compiled.apk" "$build\compiled.zip"
python -B tools/public/package.py all
& "$env:SystemRoot\Microsoft.NET\Framework64\v4.0.30319\csc.exe" /nologo /target:winexe /platform:x64 /optimize+ /out:build\InstaVPN.exe /win32manifest:tools\public\InstaVPN.manifest /win32icon:app\windows\runner\resources\app_icon.ico /resource:build\payload.zip,payload /resource:build\index.txt,files /reference:System.IO.Compression.dll /reference:System.Windows.Forms.dll tools\public\InstaVPN.cs
& "$sdk\zipalign.exe" -f -P 16 4 "$build\InstaVPN-unsigned.apk" "$build\InstaVPN-aligned.apk"
& "$sdk\zipalign.exe" -c -P 16 4 "$build\InstaVPN-aligned.apk"
Write-Output 'Windows EXE built. Sign build/InstaVPN-aligned.apk with your Android signing key.'
