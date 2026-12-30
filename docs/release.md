# انتشار و ممیزی نهایی

[English](en/release.md)

## یک بار: کلید امضا

روی کامپیوتر خودتان، نه روی سرور و نه در CI:

```bash
lane/scripts/release-key.sh ~/fastlane-release.key
```

- محتوای آن فایل را در گیت‌هاب به‌عنوان secret با نام `RELEASE_KEY` بگذارید (*Settings، Secrets and variables، Actions*).
- دو فایلی را که اسکریپت تغییر داد کامیت کنید: `lane/internal/update/release.pub` و `lane/install.sh`.
- یک نسخه از کلید را جای امن دیگری نگه دارید. **اگر گم شود، سرورهای نصب‌شده دیگر به‌روزرسانی را نمی‌پذیرند** و باید `install.sh` را
  دستی اجرا کرد. اگر لو برود، کلید تازه بسازید و secret و هر دو فایل را عوض کنید.

## هر ریلیز

۱. در `CHANGELOG.md` بخشی با عنوان `## vX.Y.Z` بنویسید و روی `main` سبز شدن CI را ببینید.
۲. گیت‌هاب، *Actions، release، Run workflow*، شاخهٔ `main`، نسخه: اول `vX.Y.Z-rc.1`، بعد `vX.Y.Z`. تگ را خود workflow می‌سازد.

**ریلیز را از صفحهٔ Releases نسازید.** چنین ریلیزی خالی است و همان لحظه latest می‌شود؛ تا فایل‌ها برسند، نصب و `fastlane update` برای همه
خطای ۴۰۴ می‌دهد (برای v1.3.0 پیش آمد). مرحلهٔ `hold` حالا آن را در چند ثانیه pre-release می‌کند، ولی راه درست همان فرم است.

بعد خودکار:

| مرحله | اگر شکست بخورد |
|---|---|
| preflight: شکل نسخه، changelog، کلید | در چند ثانیه می‌ایستد. نسخهٔ نهایی بدون امضا ساخته نمی‌شود |
| checks، build، test روی amd64 و arm64 | چیزی منتشر نمی‌شود |
| release: SBOM، SHA256SUMS، امضا، provenance | — |
| انتشار به‌صورت pre-release | `fastlane update` هنوز آن را نمی‌بیند |
| verify روی ماشین تازه: checksum، provenance، نصب، ارتقا از v1.2.0، برگشت | pre-release می‌ماند |
| latest | از این لحظه `fastlane update` آن را نصب می‌کند |

نسخهٔ `-rc` هیچ‌وقت latest نمی‌شود. برای امتحانش: `sudo fastlane update -version vX.Y.Z-rc.1`.

## چک‌لیست ممیزی، ۲۰۲۶-۱۲-۲۸

| مورد | وضعیت | مدرک |
|---|---|---|
| gofmt، vet، race، govulncheck، mod verify، fuzz | ✔ | CI |
| e2e روی دو معماری، با دلیل skip | ✔ | artifact و خلاصهٔ هر اجرا |
| نصب و به‌روزرسانی با SHA-256 و امضا | ✔ با کلید واقعی در v1.3.0 | `test/install.sh`، `test/release.sh` |
| Actionها با SHA پین، دسترسی کمینه | ✔ | `.github/workflows/release.yml` |
| دانلودهای جانبی پین‌شده با هش | ✔ | `internal/addon` |
| راز خوانا در `config.json` یا لاگ نیست | ✔ | `test/install.sh` |
| رمز یا توکن پیش‌فرض، `StrictHostKeyChecking=no`، اجرای shell از ورودی وب | ✔ ندارد | جست‌وجو در کد |
| `InsecureSkipVerify` | ✔ چهار جا: سه جا با بررسی pin، و `sni-scan` که خودش زنجیره را می‌سنجد | `docs/plan.md` |
| ترمینال وب خاموش؛ حامل پرریسک با تأیید | ✔ | تست مرورگر و e2e |
| telemetry | ✔ ندارد | فهرست مقصدها در [architecture.md](architecture.md) |
| pprof | در برنامه نیست | — |
| LICENSE و notices در مخزن و بسته | ✔ | `scripts/notices.sh --check` |
| مستندات فارسی و انگلیسی | ✔ جز CHANGELOG (فقط انگلیسی)، plan و validation (فقط فارسی) | `docs/` |
| کلید امضا و ریلیز امضاشده | ✔ v1.3.0 | [اجرای 52777755782](https://github.com/amirhosseintowfighi/tunnel/actions/runs/52777755782) |
| **تست از داخل ایران** | **✘ اجرا نشد** | [validation.md](validation.md) |
| شباهت حقوقی موتورها به PXCloud | بررسی حقوقی نشده | D3 در [plan.md](plan.md) |
