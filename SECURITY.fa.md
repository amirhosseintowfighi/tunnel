# امنیت

[English](SECURITY.md)

## گزارش مشکل
لطفاً issue عمومی نسازید. در گیت‌هاب *Security → Report a vulnerability* را بزنید
(https://github.com/amirhosseintowfighi/tunnel/security/advisories/new). نسخه، چیزی که مهاجم لازم دارد و روش تکرار را بنویسید.
invite، کلید یا `config.json` واقعی نفرستید.

## نسخه‌های پشتیبانی‌شده
فقط آخرین ریلیز اصلاح می‌گیرد. **در v1.2.0 و قدیمی‌تر یک invite دستکاری‌شده می‌تواند روی سرور ایران با root دستور اجرا کند** و
آسیب‌پذیری‌های دیگری هم هست؛ [CHANGELOG.md](CHANGELOG.md) را ببینید.

## بررسی ریلیز
```bash
sha256sum -c --ignore-missing SHA256SUMS
```
```bash
gh attestation verify fastlane-vX.Y.Z-linux-amd64.tar.gz --repo amirhosseintowfighi/tunnel
```
ریلیزی که `SHA256SUMS.sig` دارد با کلید داخل `lane/internal/update/release.pub` امضا شده است:
```bash
openssl base64 -d -A -in SHA256SUMS.sig -out sig && openssl dgst -sha256 -verify release.pub -signature sig SHA256SUMS
```
تا وقتی آن فایل کلید ندارد ریلیزها امضا نمی‌شوند و فقط checksum وجود دارد.

## چه انتظاری داشته باشید
FastLane در برابر چه چیزی محافظت می‌کند و چه چیزی نه: [docs/threat-model.md](docs/threat-model.md). خلاصه:
- کسی که روی سرور root است همهٔ کلیدهای آن را دارد؛
- `vxlan`، `gre`، `6to4` و `4in6` **رمزنگاری ندارند**، و `backhaul` ساخته‌شده با v1.2.0 یا قدیمی‌تر هم تا seal نشود ندارد؛
- telemetry وجود ندارد. برنامه فقط به گیت‌هاب (به‌روزرسانی و برنامه‌های جانبی) و سرویس‌هایی که خودتان تنظیم کرده‌اید وصل می‌شود.
