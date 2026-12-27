<div align="center">
  <img src="app/assets/logo.png" width="92" alt="InstaVPN">
  <h1>InstaVPN</h1>
  <p>Windows x64 · Android 7+ · فارسی / English</p>
  <p><a href="https://github.com/Sadra662/InstaVPN/releases/download/v1.0.24-insta.4/InstaVPN.exe"><b>Windows EXE</b></a> &nbsp; · &nbsp; <a href="https://github.com/Sadra662/InstaVPN/releases/download/v1.0.24-insta.4/InstaVPN.apk"><b>Android APK</b></a> &nbsp; · &nbsp; <a href="https://github.com/Sadra662/InstaVPN/releases/download/v1.0.24-insta.4/SHA256SUMS.txt">SHA-256</a></p>
</div>

## راهنمای فارسی

InstaVPN نسخه‌ای مستقل و آزمایشی بر پایهٔ [Arman VPN](https://github.com/armanlife/arman-vpn-client) است. رابط فارسی، تم روشن و تیره و پنل وب دارد. برای استفاده، به حساب موزیلا و دسترسی به سرویس آن نیاز دارید. دسترسی، سهمیه و سرعت اتصال به سرویس و شبکهٔ شما بستگی دارد.

- **ویندوز** — نسخهٔ قبلی را کاملاً ببندید و فایل EXE را اجرا کنید. برنامه در اولین اجرا فایل‌هایش را در `%LOCALAPPDATA%\InstaVPN` باز می‌کند. فایل اجرایی امضای دیجیتال ناشر ندارد.
- **اندروید** — فایل APK شامل سه معماری است. شناسهٔ برنامه `app.instavpn.android` است و می‌تواند کنار Arman VPN نصب شود. این نسخه با همان کلید محلی نسخهٔ قبلی InstaVPN امضا شده است. چهار تم و لوگوهای هماهنگ از «تنظیمات ← عمومی ← ظاهر» در دسترس‌اند.
- **به‌روزرسانی** — در بخش «درباره» لینک نسخه‌های همین مخزن را باز کنید. به‌روزرسانی دستی است. پیش از تغییر نسخه از اطلاعات حساب پشتیبان بگیرید و آن را خصوصی نگه دارید.

بررسی موفق اتصال زودتر گزارش می‌شود و تشخیص شهر و IP در پس‌زمینه ادامه می‌یابد. برنامه هنگام تغییر شبکه نتیجهٔ قدیمی را کنار می‌گذارد و بعد از اختلال موقت، اتصال به سرور را با فاصلهٔ کوتاه‌تری تکرار می‌کند. رلهٔ اشتراکی ناشر اصلی در این نسخه فعال نیست. شبکه‌هایی که به آن وابسته‌اند ممکن است نتوانند وارد حساب شوند.

<p align="center">
  <img src="art/home.png" width="49%" alt="صفحهٔ اتصال در حالت تیره">
  <img src="art/appearance.png" width="49%" alt="انتخاب از میان چهار تم و لوگو">
</p>

## About this fork

InstaVPN is an independent, experimental client based on [Arman VPN 1.0.24](https://github.com/armanlife/arman-vpn-client/tree/d42be7573ae36d512dd178b54b61304174a53c3e). Mozilla, Fastly and the upstream developers have no role in publishing this fork. Bring your own Mozilla account. Service eligibility, quota and availability depend on the provider.

The current release uses a rectangular connection control, four selectable palettes and a logo that follows the selection inside the app. Windows taskbar pins use a dedicated InstaVPN launcher and keep the same user profile. The web console retains its original palette. The Go core shares concurrent checks, moves optional exit lookups off the connection confirmation path and ignores stale network results. It also distinguishes a late response from a silent HTTP/2 link. These changes do not guarantee a faster connection on every network.

## Installation and testing

Download the files from [Releases](https://github.com/Sadra662/InstaVPN/releases). Windows is a single unsigned x64 launcher. It verifies and extracts its local runtime before starting the application with a separate data folder. Close other VPN clients before using system proxy or TUN mode. The locally signed universal APK supports arm64-v8a, armeabi-v7a and x86_64. This fork uses manual updates and omits the upstream shared API relay credentials.

Windows startup, local dashboard responses, package contents, Android signatures, native exports and alignment were checked. The Go test run had 944 passes including subtests and five environment-dependent skips after repeating Windows permission-dependent tests. Neither a signed-in VPN session nor execution on a physical Android device was tested for this release.

Never post account backups, access tokens, private keys or unredacted logs in public issues.

## Source and credits

- [Build instructions](BUILDING.md) and [changes from upstream](CHANGES.md)
- [Original Arman VPN project](https://github.com/armanlife/arman-vpn-client) and [pinned upstream release](https://github.com/armanlife/arman-vpn-client/releases/tag/v1.0.24)
- [GPLv3 license](LICENSE). Original copyright notices are retained. The included third-party software, fonts, flags and platform components keep their own licenses.
