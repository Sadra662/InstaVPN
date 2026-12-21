#Requires -Version 7.4
# From the repository root, run pwsh -File tools/public/build-core.ps1
# Requires Go 1.27.2 on PATH and Android NDK 27.2.12479018 under ANDROID_HOME.
$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true

$source = Join-Path (Get-Location) 'core'
$build = Join-Path (Get-Location) 'build'
if (!(Test-Path -LiteralPath "$source\go.mod" -PathType Leaf)) {
    throw 'Run this script from the repository root.'
}
if (!$env:ANDROID_HOME) { throw 'Set ANDROID_HOME to the Android SDK directory.' }
$llvm = Join-Path $env:ANDROID_HOME 'ndk\27.2.12479018\toolchains\llvm\prebuilt\windows-x86_64\bin'
if (!(Test-Path -LiteralPath "$llvm\clang.exe" -PathType Leaf)) {
    throw 'Install Android NDK 27.2.12479018 under ANDROID_HOME.'
}

$version = '1.0.24'
$flags = "-s -w -X github.com/armanlife/arman-vpn-client/core/internal/version.Current=$version"
$androidFlags = "$flags -extldflags=-Wl,-z,max-page-size=16384"
$targets = [ordered]@{
    'arm64-v8a'   = @('arm64', 'aarch64-linux-android24')
    'armeabi-v7a' = @('arm',   'armv7a-linux-androideabi24')
    'x86_64'      = @('amd64', 'x86_64-linux-android24')
}

$saved = @{}
foreach ($key in 'PATH','GOENV','GOWORK','GOTOOLCHAIN','GOFLAGS','GOOS','GOARCH','GOARM','CGO_ENABLED','CC','CXX','APP_VERSION') {
    $saved[$key] = [Environment]::GetEnvironmentVariable($key)
}
$stage = Join-Path $build ("stage-" + [IO.Path]::GetRandomFileName())
New-Item -ItemType Directory -Path $stage | Out-Null
try {
    # Keep generated Windows resources and mobile bindings outside the checkout sources.
    $core = New-Item -ItemType Directory -Path "$stage\core"
    foreach ($item in 'cmd','internal','mobile','tools','go.mod','go.sum') {
        Copy-Item -LiteralPath "$source\$item" -Destination $core.FullName -Recurse
    }
    Push-Location -LiteralPath $core.FullName
    try {
        $env:GOENV = 'off'
        $env:GOWORK = 'off'
        $env:GOTOOLCHAIN = 'local'
        $env:GOFLAGS = '-mod=readonly -buildvcs=false'
        $env:GOOS = 'windows'
        $env:GOARCH = 'amd64'
        $env:CGO_ENABLED = '0'
        $env:APP_VERSION = $version
        if ((go.exe env GOVERSION) -ne 'go1.27.2') { throw 'Go 1.27.2 is required.' }
        go.exe mod verify
        go.exe generate ./cmd/arman-vpn-core
        go.exe build -trimpath -ldflags $flags -o "$stage\arman-vpn-core.exe" ./cmd/arman-vpn-core
        go.exe build -trimpath -o "$stage\gobind.exe" golang.org/x/mobile/cmd/gobind

        $env:PATH = "$llvm;$env:PATH"
        $env:GOOS = 'android'
        $env:CGO_ENABLED = '1'
        $env:GOARM = '7'
        foreach ($abi in $targets.Keys) {
            $arch, $triple = $targets[$abi]
            $env:GOARCH = $arch
            $env:CC = "clang.exe --target=$triple"
            $env:CXX = "clang++.exe --target=$triple"
            if ($abi -eq 'arm64-v8a') {
                # Generate the shared bindings once for all three ABIs.
                go.exe list -deps ./mobile | Out-Null
                & "$stage\gobind.exe" '-lang=go,java' "-outdir=$($core.FullName)" ./mobile
                if (!(Test-Path -LiteralPath 'src\gobind\mobile_android.c')) { throw 'Missing JNI bindings.' }
            }
            New-Item -ItemType Directory -Path "$stage\$abi" | Out-Null
            go.exe build -trimpath -buildmode=c-shared -ldflags $androidFlags -o "$stage\$abi\libgojni.so" ./src/gobind
        }
        foreach ($file in 'go.mod','go.sum') {
            if ((Get-FileHash -LiteralPath $file).Hash -ne (Get-FileHash -LiteralPath "$source\$file").Hash) {
                throw "The staged build changed $file."
            }
        }
    } finally {
        Pop-Location
    }

    Copy-Item -LiteralPath "$stage\arman-vpn-core.exe" -Destination $build -Force
    foreach ($abi in $targets.Keys) {
        New-Item -ItemType Directory -Path "$build\$abi" -Force | Out-Null
        Copy-Item -LiteralPath "$stage\$abi\libgojni.so" -Destination "$build\$abi" -Force
    }
} finally {
    foreach ($key in $saved.Keys) { Set-Item -LiteralPath "Env:$key" -Value $saved[$key] }
}
