# مهندسی معکوس عمیق — موتورهای تونل «رخش» و «سپند»

> استخراج با REA 7.0.0 + Ghidra 12.2 (دی‌کامپایل کامل namespaceهای خودِ برنامه).
> Ghidra از اطلاعات panic/stacktrace گو، **نام فایل و شمارهٔ خط سورس** را هم بازیابی کرد (در ادامه ارجاع داده شده).
> سپند: ۱۷۳ تابعِ `main.*` دی‌کامپایل شد (باینری strip‌نشده). رخش: ۱۶۰ تابعِ `pxcloud-next/*`.

---

# بخش ۱ — رخش (Rakhsh) = باینری `pxcloud-next`

**هویت:** engine «Rakhsh» نسخهٔ `0.1.1-license-rc.1` · Go 1.26.11 · `CGO_ENABLED=0` · ماژول `pxcloud-next/cmd/pxcloud-next`.
اقتباس‌شده از ایدهٔ DaggerConnect ولی بازنویسی مستقل. پروفایل‌ها: **Rakhsh Standard / Rakhsh Gaming**.

## ۱.۱ پشتهٔ پروتکل
تونل روی **UDP** با این لایه‌ها (از license manifest + سمبل‌ها):
- **DTLS v3** (`pion/dtls`) با mTLS — هندشیک و رمزنگاری. حتی لیز لایسنس داخل هندشیک رد و بدل می‌شود (`dtls.recvHandshakeLease`).
- **KCP** (`xtaci/kcp-go` v5) — انتقال قابل‌اعتماد روی UDP؛ پارامترهای `nodelay`, `interval`, `fastresend`, `resendts`, `rtt_ms`, `rto_ms`.
- **Reed-Solomon FEC** (`klauspost/reedsolomon`) + شتاب `templexxx/xorsimd` — ترمیم خطا بدون ارسال مجدد.
- `tjfoc/gmsm` — رمزهای چینی SM (گزینهٔ اضافی).
- دستگاه **TUN**: `/dev/net/tun`.

## ۱.۲ پکیج‌های داخلی (`internal/`)
| پکیج | نقش | توابع کلیدی (با خط سورس) |
|---|---|---|
| `tunnel` | هستهٔ اجرا | `Run`, `Handshake` (tunnel.go)، `LoadConfig`, `Config.Validate`, `Config.DTLSConfig`, `Config.OpenCarrier`, `OpenTUN`, `NewIdentity`, `classifyLane` (packet.go:38), `newMux`/`muxPC`, schedulerها (`packetScheduler`, `inputScheduler`, `nextPacedSend`), صف‌ها (`inputQueue`, `receiveQueue`, `bulkQueueCapacity`), `Stats` (تله‌متری) |
| `carrier` | لایهٔ سیم روی UDP | `Open`, `BatchUDP`/`batchUDPConn` (ارسال/دریافت دسته‌ای UDP), `rawConn` (سوکت خام), `marshalSegment`/`parseSegment` (codec.go:18), `checksum`/`tcpChecksum`, `parseIPv4`, `orderDTLSBatch`/`dtlsOrderKey`, `endpoint.checkPeer` |
| `entitlement` | لایسنس | `canonical` (:28), `verify` (:136), `check` (:221), `decode`, `Guard`, `readLimited` |
| `socketbuffer` | تنظیم بافر سوکت | `ConfigureReceive` |

## ۱.۳ اسکیمای کانفیگ (فیلدهای واقعی JSON)
```json
{
  "listen": "...", "address": "...", "peer": "...",
  "tun": "...", "mtu": 0, "profile": "standard|gaming",
  "owner": "...", "license_key": "...",
  "certificate_pem": "...", "private_key_pem": "...",
  "peer_certificate_pem": "..."   // peer cert پین‌شده → mTLS
}
```

## ۱.۴ فرمت سیم (مهم) — `carrier.marshalSegment` (codec.go:18)
هر سگمنت یک **هدر ۲۰ بایتی (0x14)** جلوی payload می‌گذارد و فیلدها را **big-endian** می‌نویسد:
- `len = payload + 0x14`؛ **حداکثر payload = 0x578 = ۱۴۰۰ بایت** (سازگار با MTU).
- یک `u16` + دو `u32` big-endian (sequence/flags).
- توابع `tcpChecksum`, `parseIPv4`, `rawConn` کنار این یعنی: لایهٔ carrier بسته‌ها را **شبیه ترافیک TCP/IP** جا می‌زند (هدر ۲۰ بایتی = اندازهٔ هدر IP/TCP، چک‌سام TCP محاسبه می‌شود). این یک لایهٔ مخفی‌سازی اضافه روی UDP است.

## ۱.۵ تقسیم مسیر (lane) — `tunnel.classifyLane` (packet.go:38)
قلبِ تفاوت پروفایل Standard/Gaming. برای هر بستهٔ خروجی از TUN:
1. هدر IPv4 را اعتبارسنجی می‌کند: نسخه = ۴، `IHL*4 ≥ 20`، طول کل با فیلد total-length (byteswap) بخواند، طول ≥ 20.
2. بر اساس **بایت پروتکل**:
   - `1` = ICMP → یک lane.
   - `4` = IP-in-IP → اگر fragment داشت (`flags & 0x3fff != 0`) جداگانه؛ وگرنه بازگشتی وارد هدر داخلی می‌شود (`ptr += IHL`).
   - `6` = TCP → **lane پرحجم (bulk)**.
   - (UDP/17 در مسیر direct/reliable).
3. نتیجه: TCP→bulk (توان بالا)، بقیه→direct/reliable (تأخیر کم). **Gaming** یعنی ترافیک UDP بازی روی مسیر کم‌تأخیر، جدا از دانلود TCP.

## ۱.۶ لایسنس — `internal/entitlement` (`native-signed-lease-v1`)
- **`canonical` (:28):** یک `bytes.Buffer` از فیلدهای لیز می‌سازد = پیام قانونیِ قابل‌امضا.
- **`verify` (:136):** لیز را **base64-decode** و با **Ed25519** امضا را چک می‌کند (`crypto/ed25519`, `encoding/base64`). یعنی مدل `native-signed-lease-v1` = لیزِ Ed25519-امضاشدهٔ base64.
- **`check` (:221):** endpoint را با آدرس/CIDRهای مجازِ لیز می‌سنجد (`net.SplitHostPort`, `net.ParseCIDR`, `net.IPNet`) → لیز تونل را به سرورهای مشخص **می‌بندد**.
- فیلدهای لیز/کانفیگ: `license_key`, `owner`, `profile`, `signature`, `private_key_pem`؛ مفاهیم `lease_until`, `grace_seconds`, `invalid owner`.
- **نتیجه:** بدون لیزِ معتبرِ امضاشده، موتور Go راه نمی‌افتد (`license rejected`). این مستقل از چک لایسنس در لایهٔ Python است (دفاع در عمق).

---

# بخش ۲ — سپند (Sepand) = باینری `sepand/native-server`

**هویت:** ماژول `sepand/native-server` · Go 1.27 · `CGO_ENABLED=0` · دو نسخه `sepand-iran` و `sepand-foreign` (دو سرِ تونل). باینری **strip‌نشده** (تحلیل تمیز).

## ۲.۱ معماری: تونلِ چندحامله که شبیه HTTPS است
- **`NativeServer`**: یک سرور HTTP(S) واقعی. ترافیک تونل داخل اتصالات TLS پنهان می‌شود.
  - `Serve`, `ServeHTTP`, `web`, `loadCertificate`, `monitor`, `snapshot`, `attachLane`.
- **mTLS + کتابخانهٔ uTLS**: اثرانگشت TLS را شبیه مرورگر واقعی جا می‌زند؛ گواهی کلاینت لازم است.
- **`Router` / `PoolRouter`**: مسیریاب بستهٔ بین TUN و چند «carrier/lane».

## ۲.۲ `NativeServer.authorized` (گیت احراز هویت لایهٔ HTTP)
دی‌کامپایل نشان می‌دهد: هدرهای درخواست HTTP را می‌خواند (`net/textproto.CanonicalMIMEHeaderKey`, map روی `r.Header`)، `Content-Length` و یک هدر سفارشی (توکن/پروتکل) را چک می‌کند. یعنی قبل از پذیرش اتصالِ مبدلِ تونل، **یک توکن سطح HTTP** لازم است — تا اسکنرها نتوانند تونل را از یک سرور وب معمولی تشخیص دهند.

## ۲.۳ `Policy.Permits` — فیلتر خروجی (egress ACL) «fail-closed»
دقیق دی‌کامپایل شد. برای هر بسته:
1. `p != nil`، `20 ≤ len ≤ p.mtu`، نسخهٔ IP = ۴.
2. `IHL*4 ≥ 20`، طول با فیلد total-length (byteswap) هم‌خوان، بایت پروتکل ≠ 0.
3. **چک‌سام هدر IPv4 را خودش محاسبه و تطبیق می‌دهد** (حلقهٔ جمع ۱۶بیتی byteswap).
4. سپس IP مقصد/مبدأ را با `net/netip.Prefix`های مجاز می‌سنجد.
→ فقط بسته‌های IPv4ِ معتبرِ در محدودهٔ مجاز اجازهٔ عبور دارند؛ بقیه drop. این همان گزینهٔ منوی «Disable tunnel egress (fail closed)» است.

## ۲.۴ هستهٔ مسیریاب `Router`
- چند carrier: `inboundCarriers`, `outboundCarriers`, `bulkCarriers`؛ هم **stream (TCP)** و هم **datagram (UDP)** (`listenStream`, `listenDatagram`).
- **صف اولویت‌دار بر پایهٔ RFC 9218** (طرح اولویت HTTP): `rfc9218Priority`, `priorityH`/`priorityM`, `priorityAware`, `flowQueue`, `checkPriority`, `rejectOverflow`.
- **خواندن دسته‌ای از TUN**: `ConfigureTunReadBatch`, `admitReadBatch`, `tunBatchBuffer`, `collectBatches`.
- **کنترل جریان تطبیقی**: `adaptiveBudget.observe`، انتخاب `tcpCongestion`/`priorityTcpCongestion`، حسابداری drop (`dropCountsLocked`, `recordDropsLocked`)، `telemetryRing` (شمارنده‌های `carrierReceivedBytes`, `carrierReceivedValidatedBytes`, `carrierDiscardedPackets`).
- `setUntraceable` — تلاش برای کاهش ردپا.

## ۲.۵ اسکیمای کانفیگ سپند (فیلدهای واقعی JSON)
```json
{
  "name": "...", "listen": "...", "tun": "...", "mtu": 0,
  "peer_ip": "...", "peer_sources": [...], "peer_destinations": [...],
  "pool_port": 0, "lane": "...",
  "cert": "...", "key": "...", "token": "...",
  "batches": 0, "batch_bytes": 0, "batch_size_buckets": [...],
  "queue_bytes": 0, "adaptive_queue_shrink": true,
  "tcp_congestion": "...", "priority_tcp_congestion": "..."
}
```
احراز هویت: `token` (لایهٔ HTTP) + `cert`/`key` (mTLS). کتابخانهٔ Ed25519 هم حاضر است (احتمالاً لیز مشابه رخش، ولی کمتر در رشته‌ها نمایان بود).

---

# بخش ۳ — مقایسه و جمع‌بندی

| ویژگی | رخش (Rakhsh / next) | سپند (Sepand) |
|---|---|---|
| حمل پایه | UDP + KCP + FEC + DTLS v3 | TCP و UDP، چندحامله، شبیه HTTPS |
| مبدل‌سازی | هدر ۲۰بایتیِ شبه‑TCP/IP روی UDP + DTLS | uTLS (اثرانگشت مرورگر) + گیت توکن HTTP |
| چند‑مسیری | lane بر اساس پروتکل بسته (TCP=bulk) | carrierهای in/out/bulk + صف اولویت RFC 9218 |
| کنترل جریان | KCP (nodelay/interval/resend) + pacing | adaptive budget + انتخاب congestion |
| احراز هویت | mTLS (peer cert پین) + لیز Ed25519 در هندشیک | mTLS + token؛ Ed25519 حاضر |
| فیلتر خروجی | اعتبارسنجی IPv4 در `classifyLane` | `Policy.Permits` (ACL + چک‌سام، fail-closed) |
| پروفایل | Standard / Gaming | lane/pool قابل‌تنظیم |
| کیفیت کد | بالغ، مدولار، تله‌متری‌دار | بالغ‌تر؛ batching/priority/adaptive پیشرفته |

**درستیِ پیاده‌سازی (پاسخ به «درست کار می‌کند یا نه»):**
- هر دو موتور **اعتبارسنجی هدر IPv4 را درست انجام می‌دهند** (نسخه، IHL، total-length با byteswap، چک‌سام) — مطابق RFCها.
- مبدل‌سازی چندلایه و معقول است (DTLS/uTLS + شبه‑TCP/HTTP).
- لایسنس با Ed25519 امضا می‌شود و endpoint را محدود می‌کند — طراحی درست؛ اما **امنیتش به مخفی‌ماندن کلید خصوصی امضا وابسته است** و چون چک سمت-کلاینت است، قابل patch/bypass در باینری است (ضعف ذاتی DRM سمت‌کلاینت).

**نکات قابل بررسی بیشتر (اگر خواستی عمیق‌تر برویم):**
1. محتوای دقیق پیام `canonical` لیز (ترتیب فیلدها) و کلید عمومی Ed25519 جاسازی‌شده.
2. منطق `tunnel.Run` رخش (حلقهٔ اصلی read/mux/send) و `tunnel.Handshake`.
3. `Router.Send/Receive` سپند (ترتیب دقیق صف اولویت و drop).

> تمام فایل‌های ‎.c دی‌کامپایل‌شده در `/tmp/.../dec2/{rakhsh,sepand}/functions` موجودند (۳۳۳ تابع). اگر خواستی، هر تابع خاصی را کامل اینجا می‌آورم.
