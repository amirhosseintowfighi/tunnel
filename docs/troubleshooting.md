# عیب‌یابی

[English](en/troubleshooting.md)

اول این را روی هر دو سرور بزنید. خودش می‌گوید چه چیزی خراب است و چه باید کرد؛ در خروجی کلید یا رمزی نیست:

```bash
sudo fastlane doctor
```

بعد وضعیت حامل‌ها روی سرور ایران، و لاگ:

```bash
sudo fastlane status
```
```bash
journalctl -u fastlane -n 100 --no-pager
```

## هیچ حاملی وصل نمی‌شود

۱. `fastlane doctor` روی سرور **خارج**: سرویس روشن است و پورت‌ها جواب می‌دهند؟
۲. فایروال ارائه‌دهندهٔ سرور خارج (در پنل خود او) پورت‌ها را باز می‌گذارد؟ doctor این را از داخل سرور نمی‌بیند.
۳. در پنل ایران: *افزودن خروجی، اول امتحان کن*، یا `sudo fastlane probe`. ستون دلیل را بخوانید.
۴. همان invite روی سرور دیگری هم استفاده می‌شود؟ هر invite فقط برای یک سرور است؛ `sudo fastlane invite NAME` یکی دیگر می‌سازد.

## پیام‌ها

| پیام | معنی و راه‌حل |
|---|---|
| `server returned decoy (bad secret?)` | سرور خارج این invite را دیگر نمی‌شناسد. invite تازه بگیرید و در پنل *تعویض دعوت‌نامه* را بزنید |
| `Alert Fatal: BadCertificate` | همان، برای حامل‌های fastlane |
| `invite is incomplete` | همهٔ متن `FL2:...` کپی نشده است |
| `no carrier of the new invite came up; the old one is back` | invite تازه کار نکرد و قبلی برگشت؛ چیزی خراب نشده است |
| `... was not switched to` | حاملی که خواستید سنجیده شد و کار نکرد؛ ترافیک جابه‌جا نشد |
| `broke several times in a row` | حامل ناپایدار است و موقتاً کنار رفته؛ اگر همیشه چنین است خاموشش کنید |
| `watchdog: ... systemd restarts the service` | بخشی از سرویس گیر کرده؛ لاگ قبل از آن را گزارش کنید |
| `port 443 is in use` | برنامهٔ دیگری پورت را دارد؛ نامش در همان خط است |
| `this kernel has no ... module` | این هسته حامل را پشتیبانی نمی‌کند؛ حامل دیگری انتخاب کنید |
| `the unit is of an older version` | `sudo fastlane service` |

## کند است

- پنل، *تست سرعت، مقایسهٔ همه*. اگر همه کندند مشکل از مسیر یا سرور است، نه از یک حامل.
- پنل، *تشخیص*: افت، بزرگ‌ترین بسته، و اختلاف ساعت.
- مصرف یک هستهٔ CPU نزدیک ۱۰۰٪ است؟ حامل سبک‌تری انتخاب کنید (جدول در [validation.md](validation.md)).

## برگشت به حالت سالم

| مشکل | دستور |
|---|---|
| نسخهٔ تازه بد کار می‌کند | `sudo fastlane update -rollback` |
| setup کانفیگ را خراب کرد | `sudo fastlane restore-config` |
| از پشتیبان | `sudo fastlane restore FILE` |
| رمز پنل فراموش شده | `sudo fastlane panel-passwd` و بعد `sudo systemctl restart fastlane` |

پیش از هر تغییر بزرگ: `sudo fastlane backup -o fastlane.backup` و کپی فایل روی یک دستگاه دیگر.

## گزارش مشکل

خروجی `fastlane version`، `fastlane doctor` و خط‌های آخر لاگ کافی است. invite، `config.json` و `config.secrets.*` را هیچ‌جا نفرستید.
مشکل امنیتی را خصوصی گزارش کنید: [SECURITY.fa.md](../SECURITY.fa.md).
