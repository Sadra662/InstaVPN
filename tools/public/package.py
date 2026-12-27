"""Run python tools/public/package.py [windows|android|all] at the repo root.

Reuses native hosts and dependencies from the pinned Arman VPN 1.0.24 release.
Build the Go cores and Flutter AOT libraries first. The APK still needs zipalign
and signing. Embed payload.zip and index.txt as resources payload and files in
the Windows launcher.
"""
import argparse
import copy
import hashlib
import struct
import tempfile
from pathlib import Path
from zipfile import ZIP_DEFLATED, ZIP_STORED, ZipFile

BUILD = Path("build")
APP = Path("app")
ABIS = ("arm64-v8a", "armeabi-v7a", "x86_64")
BASE = {
    "base-win.zip": "480de46c7aa07eb5075235f23be8ffe5f199ee5d2c1726a6f8db50eb1e1fb890",
    "base-universal.apk": "e6a22248b2d163457b99f9e3d80426f71b0a16f5d9162b588d4f605cb9b16f8a",
}


def sha(data):
    return hashlib.sha256(data).hexdigest()


def base(name):
    path = BUILD / name
    assert sha(path.read_bytes()) == BASE[name], f"Wrong upstream release or damaged file: {path}"
    return ZipFile(path)


def wide(text):
    return text.encode("utf-16le")


def substitute(data, old, new, count=1):
    assert len(old) == len(new) and data.count(old) == count, f"Unexpected field: {old!r}"
    return data.replace(old, new)


def assets(prefix):
    names = ["logo.png"]
    for state in ("idle", "on", "off", "error", "busy1", "busy2", "busy3", "busy4"):
        names.extend(f"tray/{state}.{ext}" for ext in ("ico", "png"))
    files = {prefix + "assets/" + n: (APP / "assets" / n).read_bytes() for n in names}
    # Supply the full SDK font when the UI uses icons absent from the stock subset.
    font = BUILD / "ui/MaterialIcons-Regular.otf"
    if font.is_file():
        files[prefix + "fonts/" + font.name] = font.read_bytes()
    return files


def replacement(changes, name, original):
    if name not in changes:
        return original
    data = changes.pop(name)
    assert data, f"Empty replacement: {name}"
    if name.endswith(".so"):
        assert data != original and data.startswith(b"\x7fELF"), f"Expected a new ELF: {name}"
        assert data[:6] == original[:6] and data[16:20] == original[16:20], f"Wrong ABI: {name}"
    elif name.startswith("res/") and name.endswith(".png"):
        assert data.startswith(b"\x89PNG\r\n\x1a\n") and data[16:24] == original[16:24], name
    return data


def verify(path, index):
    with ZipFile(path) as archive:
        assert len(archive.infolist()) == len(index)
        assert {e.filename: sha(archive.read(e)) for e in archive.infolist()} == index, path
    print(f"Verified {path.name} ({len(index)} files)")


def windows(tmp):
    from winicon import check_icon, replace_icon

    core = BUILD / "arman-vpn-core.exe"
    check_icon(core)
    gui = tmp / "arman-vpn.exe"
    payload = tmp / "payload.zip"
    index = {}
    with base("base-win.zip") as src, ZipFile(payload, "w", ZIP_DEFLATED, compresslevel=7) as dst:
        # The three UTF-16 fields belong to the native host's title and PE metadata.
        gui.write_bytes(substitute(src.read("Arman VPN/" + gui.name),
                                   wide("Arman VPN\0"), wide("InstaVPN\0\0"), 3))
        replace_icon(gui)
        changes = assets("data/flutter_assets/")
        changes[gui.name] = gui.read_bytes()
        changes["core/" + core.name] = core.read_bytes()
        changes["data/app.so"] = (BUILD / "ui/windows/app.so").read_bytes()
        for entry in src.infolist():
            if entry.is_dir():
                continue
            assert entry.filename.startswith("Arman VPN/")
            name = entry.filename[len("Arman VPN/"):]
            if name in ("firefox-vpn.exe", "core/firefox-vpn-core.exe"):
                continue
            assert name not in index and not name.startswith("/") and ".." not in name
            assert "\\" not in name and ":" not in name
            data = replacement(changes, name, src.read(entry))
            index[name] = sha(data)
            dst.writestr(name, data)
        assert not changes, list(changes)
        notice = (b"InstaVPN is an independent modified build of Arman VPN 1.0.24.\r\n"
                  b"Upstream: https://github.com/armanlife/arman-vpn-client\r\n"
                  b"Includes a rebuilt Flutter interface, Go core and custom artwork.\r\n")
        for name, data in (("LICENSE.txt", Path("LICENSE").read_bytes()), ("LOCAL-BUILD.txt", notice)):
            index[name] = sha(data)
            dst.writestr(name, data)
    assert len(index) == len({n.casefold() for n in index}) == 97
    verify(payload, index)
    listing = tmp / "index.txt"
    listing.write_bytes("".join(f"{h} {n}\n" for n, h in sorted(index.items())).encode("utf-8"))
    for file in (payload, listing):
        file.replace(BUILD / file.name)


def android_metadata(src):
    old, new = "com.arman.firefoxvpn", "app.instavpn.android"
    manifest = src.read("AndroidManifest.xml")
    # Preserve the fully qualified activity/service names used by the stock DEX.
    for suffix in ("", ".DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION", ".androidx-startup"):
        manifest = substitute(manifest, wide(old + suffix + "\0"), wide(new + suffix + "\0"))
    manifest = substitute(manifest, struct.pack("<HHI", 8, 4096, 285), struct.pack("<HHI", 8, 4096, 289))
    assert wide("1.0.24") in manifest and wide(old + ".MainActivity") in manifest
    table = substitute(src.read("resources.arsc"), wide(old + "\0"), wide(new + "\0"))
    # Keep offsets intact in the UTF-8 pool, including both length fields.
    table = substitute(table, b"\x09\x09Arman VPN\0", b"\x08\x08InstaVPN\0\0")
    return {"AndroidManifest.xml": manifest, "resources.arsc": table}


def android_icons():
    res = APP / "android/app/src/main/res"
    icons = {"res/OA.png": (res / "drawable-xhdpi/banner.png").read_bytes()}
    # Resource shrinker filenames in the pinned Universal APK, in density order.
    for keys, stem in (("9w yn FS RJ o-", "ic_launcher"),
                       ("3z I2 6h cV Gx", "ic_launcher_background"),
                       ("QZ zr Em Lf as", "ic_launcher_foreground")):
        for key, density in zip(keys.split(), ("mdpi", "hdpi", "xhdpi", "xxhdpi", "xxxhdpi")):
            icons[f"res/{key}.png"] = (res / f"mipmap-{density}/{stem}.png").read_bytes()
    with ZipFile(BUILD / "compiled.apk") as compiled:
        for key, stem in (("Vy", "ic_launcher_monochrome"), ("oN", "ic_stat_logo")):
            data = compiled.read(f"res/drawable/{stem}.xml")
            assert data.startswith(b"\x03\0\x08\0"), f"Expected compiled binary XML: {stem}"
            icons[f"res/{key}.xml"] = data
    assert len(icons) == 18
    return icons


def android(tmp):
    output = tmp / "InstaVPN-unsigned.apk"
    index = {}
    with base("base-universal.apk") as src, ZipFile(output, "w") as dst:
        changes = android_metadata(src)
        changes.update(android_icons())
        changes.update(assets("assets/flutter_assets/"))
        for abi in ABIS:
            changes[f"lib/{abi}/libapp.so"] = (BUILD / "ui" / abi / "libapp.so").read_bytes()
            changes[f"lib/{abi}/libgojni.so"] = (BUILD / abi / "libgojni.so").read_bytes()
        assert src.getinfo("resources.arsc").compress_type == ZIP_STORED
        for entry in src.infolist():
            name = entry.filename
            assert name not in index
            data = replacement(changes, name, src.read(entry))
            index[name] = sha(data)
            dst.writestr(copy.copy(entry), data)
        assert not changes, list(changes)
    verify(output, index)
    output.replace(BUILD / output.name)
    print("Run zipalign -P 16 4 before signing the APK.")


if __name__ == "__main__":
    if not __debug__:
        raise SystemExit("Run Python without -O so packaging checks are enabled.")
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("target", nargs="?", choices=("windows", "android", "all"), default="all")
    target = parser.parse_args().target
    with tempfile.TemporaryDirectory(dir=BUILD) as folder:
        if target in ("windows", "all"):
            windows(Path(folder))
        if target in ("android", "all"):
            android(Path(folder))
