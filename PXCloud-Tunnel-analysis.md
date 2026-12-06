# تحلیل مهندسی معکوس — PXCloud-Tunnel 1.8.0 (linux-x86_64)

> هدف: بررسی اینکه **فایل‌های تونل** چطور نوشته شده‌اند.
> ابزار: REA 7.0.0 + Ghidra 12.2 + تحلیل سمبل‌های Go و استخراج ثابت‌ها.
> منبع: `PXCloud-Tunnel-1.8.0-linux-x86_64.tar.gz`
> SHA-256 بسته: `2701aa1f848e817efcb4534b410db646ff7afa9116d50d1b70f77bf3dbc46257`

---

## ۱) نمای کلی

PXCloud یک **لایهٔ مدیریت/مسیریابی** روی چند موتور تونل است؛ خودش پروتکل رمزنگاری نساخته.
مغز برنامه (`bin/pxcloud`) یک برنامهٔ **Python کامپایل‌شده با Nuitka** (کد ماشین، strip‌شده، CPython 3.12) است
که چهار موتور تونل را مدیریت می‌کند:

| موتور | فایل منبع (بازیابی‌شده) | باینری اجراکننده | پروتکل پایه |
|---|---|---|---|
| WireGuard مخفی‌کار | `engine_wg.py` | پکیج‌های رسمی AmneziaWG | AmneziaWG (WG + junk/obfs) |
| Lightway | `engine_light.py` | `bin/light/engine-client/server-x86_64` | Lightway + wolfSSL (ExpressVPN) |
| سپند | `engine_sepand.py` | `bin/sepand/sepand-{iran,foreign}` (Go) | mTLS چندخطه + شبیه‌سازی HTTP |
| نکست | `engine_next.py` | `bin/next/linux-amd64/pxcloud-next` (Go) | KCP + Reed-Solomon FEC + DTLS |
| تونل‌های کرنل | `native_tunnels.py` | ابزارهای iproute2 سیستم | GRE / VXLAN |

ماژول‌های جانبی: `license_core/guard/lifecycle/runtime/menu` (لایسنس با امضای دیجیتال از پکیج `cryptography`)،
`monitor.py` (پایش کیفیت). سرویس‌های systemd: `pxcloud-wg.service`، `pxcloud-monitor.service`،
`PXCloud Light Tunnel`، `PXCloud Tunnel Private Test Endpoint`، `PXCloud Tunnel Quality Monitor`.

---

## ۲) موتور AmneziaWG — `engine_wg.py`

این موتور یک **فایل کانفیگ AmneziaWG می‌سازد** و اینترفیس را بالا می‌آورد.
قالب کانفیگ با مقادیر پیش‌فرضِ واقعیِ استخراج‌شده:

```ini
[Interface]
PrivateKey = ...
Address = <ip>
ListenPort = <port>
MTU = 1280
# پارامترهای مخفی‌سازی AmneziaWG (junk packets):
Jc = 6          # تعداد بسته‌های junk
Jmin = 40       # حداقل اندازهٔ junk
Jmax = 1200     # حداکثر اندازهٔ junk
S1 = 57         # junk در پیام init هَندشیک
S2 = 83         # junk در پیام response هَندشیک
S3 = 32         # (پارامتر نسل جدید AWG)
S4 = 16

[Peer]
PublicKey = ...
PresharedKey = ...
Endpoint = <host:port>
AllowedIPs = ...
PersistentKeepalive = ...
```

نکات پیاده‌سازی که از کد بیرون آمد:
- نام اینترفیس `pxwg0` / کانفیگ `pxwg0.conf`؛ نام داخلی گروه قواعد: `awg-ab-owned`.
- **فایروال با idempotency**: قبل از افزودن قاعدهٔ iptables اول با `-C` چک می‌کند و فقط اگر نبود با `-I` اضافه می‌کند، و در `PostDown` با `-D` حذف می‌کند:
  ```
  PostUp   = iptables -w 5 -C ...  ||  iptables -w 5 -I ...
  PostDown = iptables -w 5 -D ...
  ```
  همهٔ قواعد با `-m comment --comment awg-ab-owned` برچسب می‌خورند تا موقع حذف فقط مال خودش را پاک کند (قاعدهٔ ICMP روی `/32` هم دارد).
- **محافظ overwrite**: اگر اینترفیس/کانفیگ awg-ab از قبل باشد، پیام می‌دهد
  «Existing awg-ab configuration/interface detected; refusing to overwrite it.» و بازنویسی نمی‌کند.
- پیش‌نیازها را چک می‌کند: «Install iproute2, iptables and procps.»
- سرویس جداگانهٔ **port recovery**: «PXCloud wg-custome automatic port recovery» (توابع `awg_recovery`, `awg_port`, `awg_b_port`, `awg_peer_port`).

**نقطهٔ قوت:** مدیریت فایروال تمیز و قابل‌برگشت است (برچسب‌گذاری + چک قبل از درج). **ریسک:** اگر `awg_recovery` پورت را عوض کند باید با قاعدهٔ iptables هماهنگ بماند — ارزش بررسی دستی دارد.

---

## ۳) موتور Lightway — `engine_light.py`

- باینری‌های **رسمی و دست‌نخوردهٔ** ExpressVPN Lightway با بک‌اند wolfSSL، با چک‌سام ثابت:
  - client: `83cb1cbf…a31a5e`  ·  server: `878b1114…22efd85`  (commit بالادست: `5d088bf1…`)
- خود `engine_light.py` فقط **کانفیگ می‌سازد و پروسه را اجرا/مانیتور می‌کند** (مفهوم `configuration_session`).
- قابلیت‌های خود Lightway که در باینری دیده شد: نسخهٔ پروتکل تونل، تنظیم MTU داخلی از سرور،
  «Express Lane» (retransmit سریع)، تنظیم/بازگردانی DNS. اینها مال ExpressVPN است، نه کد PXCloud.

**جمع‌بندی:** اینجا PXCloud چیزی را دست‌کاری نکرده؛ فقط wrapper کانفیگ/سرویس است. اگر «چیزی که نوشتی» این بخش است، تمرکز باید روی ساختِ فایل کانفیگ و مدیریت سرویس باشد، نه رمزنگاری.

---

## ۴) موتور «سپند» — `engine_sepand.py` + باینری Go `sepand/native-server`

این **اختصاصی‌ترین و پیچیده‌ترین** موتور است. باینری Go **strip‌نشده** بود، پس ساختار دقیقش از سمبل‌ها بیرون آمد.
ماژول: `sepand/native-server` (Go 1.27، CGO خاموش، trimpath).

**معماری:** یک تونل **چندخطه (multi-lane)** که ترافیک را شبیه **HTTPS/وب** جا می‌زند:

- **`NativeServer`**: یک سرور HTTP(S) واقعی (`Serve`, `ServeHTTP`, `web`, `loadCertificate`, `monitor`, `snapshot`). ترافیک تونل داخل اتصالات TLS پنهان می‌شود.
- **احراز هویت mTLS**: `authorized` + `Policy.Permits` + `getClientCertificate`, `peerCertificates`, `certificateAuthorities`, `expectedPolicySet`, `processCertsFromClient` → TLS دوطرفه با گواهی کلاینت و یک «policy set» مجاز.
- **`Router` / `PoolRouter`**: هستهٔ مسیریابی بسته بین دستگاه **TUN** و چند «carrier» (خط):
  - هم **stream (TCP)** و هم **datagram (UDP)**: `listenStream`, `listenDatagram`.
  - carrierهای جدا: `inboundCarriers`, `outboundCarriers`, `bulkCarriers`.
  - **صف اولویت‌دار بر مبنای RFC 9218** (طرح اولویت HTTP): `rfc9218Priority`, `priorityH`/`priorityM`, `priorityAware`, `flowQueue`, `checkPriority`.
  - **خواندن دسته‌ای از TUN**: `ConfigureTunReadBatch`, `admitReadBatch`, `tunBatchBuffer`, `collectBatches`.
  - **کنترل جریان تطبیقی**: `adaptiveBudget.observe`, انتخاب `tcpCongestionChoice`، حسابداری drop (`dropCountsLocked`, `recordDropsLocked`, `rejectOverflow`).
  - **تله‌متری**: `telemetryRing`, `sendStatusSnapshotLocked` (شمارنده‌ها: `carrierReceivedBytes`, `carrierReceivedValidatedBytes`, `carrierDiscardedPackets`).
  - **`setUntraceable`**: تلاش برای کاهش ردپا/stealth.
- کتابخانه‌ها (از license manifest): `utls` (شبیه‌سازی اثرانگشت TLS مرورگر)، `reedsolomon` (FEC)، `kcp-go` (UDP قابل‌اعتماد)، `gmsm` (رمزهای چینی SM2/3/4)، `pion/dtls`.

**جمع‌بندی سپند:** یک تونلِ **mTLS + چند-حامله + اولویت‌دارِ شبیهِ HTTP** با FEC/KCP. مهندسی‌اش بالغ است (batching, priority, adaptive budget, telemetry). دو نسخه دارد: `sepand-iran` و `sepand-foreign` (دو سرِ تونل).

---

## ۵) موتور «نکست» — `engine_next.py` + باینری Go `pxcloud-next`

ماژول Go: `pxcloud-next/cmd/pxcloud-next` (strip‌شده، ولی اطلاعات build + سمبل‌های کتابخانه‌ها ماند).

**معماری:** تونل روی **UDP** با پشتهٔ زیر:
- **KCP** (`xtaci/kcp-go` v5): لایهٔ انتقال قابل‌اعتماد روی UDP (`AcceptKCP`, `kcp.UDPSession`, `KCP MTU rejected`, `kcp_session/process/receive`).
- **Reed-Solomon FEC** (`klauspost/reedsolomon`): ترمیم خطا بدون ارسال مجدد (`fecPacket`).
- **DTLS v3** (`pion/dtls`): هَندشیک رمزنگاری روی UDP (`MessageClientKeyExchange`, `Handshake`, mTLS).
- شتاب‌دهندهٔ XOR SIMD (`templexxx/xorsimd`) برای FEC، و `gmsm` برای رمزهای SM.
- دستگاه **TUN**: `/dev/net/tun`، پیام‌های `invalid TUN name`, `reconnecting`.
- دو کلاس ترافیک: **reliable** و **bulk** (`reliable_packets`, `bulk_tcp_packets`, `receive_bulk`, `input_queue_full`, `queue_drops`).
- تله‌متری با کلیدهای: `pxcloud_tunnel`, `check_interval`, `kcp_receive`, `wall_max_ms`, `actual_wait_ms`.

**لایسنس داخل باینری:** رشته‌های `license rejected`, `license: %w`, `lease_until`, `subscription` → هر دو موتور Go یک **چک لایسنس runtime** هم دارند (نه فقط بخش Python).

---

## ۶) تونل‌های کرنل — `native_tunnels.py`

از ابزارهای iproute2 سیستم برای ساخت تونل **GRE/VXLAN** استفاده می‌کند (طبق notice، الگو از `Tunnel-manager-Final.sh` نسخهٔ IRSupp 2.3.0 اقتباس شده). هیچ باینری جدا ندارد؛ `ip link add ... type gre/vxlan` و مسیریابی را روی کرنل اجرا می‌کند.

---

## ۷) نتیجه‌گیری — «چطور نوشته شده؟»

- **معماری تمیز و لایه‌ای:** مدیریت Python (Nuitka) + موتورهای بومی مجزا؛ هر موتور یک فایل `engine_*.py`.
- **دو موتور اختصاصیِ Go (سپند، نکست)** قلبِ کارند و مهندسی جدی دارند: چندخطه، FEC، KCP، DTLS/mTLS، صف اولویت‌دار، کنترل جریان تطبیقی، تله‌متری.
- **دو موتور دیگر (WG، Lightway)** wrapperِ ابزارهای رسمی‌اند؛ ارزش بررسی‌شان در ساختِ کانفیگ و مدیریت فایروال/سرویس است.
- **مخفی‌سازی چندلایه:** AmneziaWG junk packets، شبیه‌سازی HTTP/TLS در سپند، DTLS در نکست.
- **لایسنس** هم در Python و هم در هر دو باینری Go اعمال می‌شود (دفاع در عمق).

### پیشنهاد گام بعدی (برای تأیید «درست کار می‌کند یا نه»)
1. **سپند** (symbolها کامل‌اند): می‌توانم توابع کلیدی مثل `Router.Send/Receive`, `authorized`, `Policy.Permits`, `GoConfig.validate` را با Ghidra دی‌کامپایل کنم تا منطق دقیق صحت‌سنجی و مسیریابی را ببینیم.
2. **AmneziaWG**: صحت منطق idempotent فایروال و هماهنگی `awg_recovery` با قواعد.
3. **موتورهای Python**: دی‌کامپایل توابع Nuitkaی `engine_*.py` با Ghidra (سنگین‌تر) برای دیدن رشته‌های دستور که داینامیک ساخته می‌شوند.

بگو کدام را عمیق باز کنم.
