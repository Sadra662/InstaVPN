# Changes from Arman VPN

## v1.0.24-insta.4

- Redesigned the Flutter shell for Windows and Android.
- Added Blue, Pure White, Pure Black, and Copper palettes, with matching in-app logos and a saved preference. Android build code is 289.
- Fixed Windows taskbar pinning with a dedicated application identity and a stable launcher that uses the same profile.
- Reused the verified VPN core binaries and kept connection behavior unchanged.

## v1.0.24-insta.3 • 2026-12-21

This public snapshot derives from [armanlife/arman-vpn-client at d42be75](https://github.com/armanlife/arman-vpn-client/tree/d42be7573ae36d512dd178b54b61304174a53c3e). It includes the source used by the fork for the Windows x64 and Android release, including changes made during local testing.

### Interface

- Added InstaVPN artwork for the app, launcher, system tray, notifications, Android TV, themed icons and local web dashboard.
- Updated the light and dark palettes, welcome card, navigation, connection control and upload/download accents. The rings stay in a separate repaint boundary.
- Linked About to this repository and its manual downloads. Removed the upstream application update check at startup. Upstream network configuration and service endpoints are separate from application updates.

### Connection handling

- Return the initial connection result before optional latency retries and exit metadata. Concurrent callers share the same in-flight check. Discard results from superseded networks, controllers and sessions.
- Allow a direct attempt after 250 ms of operator detection in automatic mode. The shared lookup keeps its four-second budget. A failed lookup is cached briefly.
- Count consecutive HTTP/2 misses only during uninterrupted silence. Keep both four-second ping deadlines and use a 250 ms retry gap.
- Retry a transport with a previously working pass if it is still valid. Keep refusal and expiry checks. Redial waits now follow 0, 2, 10, 30 and 60 seconds. Pass issuance retains its own limits.

### Distribution

- Android package `app.instavpn.android` has build code 287. The desktop runtime retains version 1.0.24 for compatibility with the native host. Releases use an independent tag and signing identity.
- Added a Windows x64 launcher, file verification and separate per-user storage. The Go core and Flutter application code are compiled from the source here. The original platform host components are identified in [BUILDING.md](BUILDING.md).
- The public tree excludes the original project's automatic release workflows and deployment configuration. Older cross-platform scripts and technical notes under the component directories describe upstream development. Use the instructions for this fork when rebuilding these packages.
