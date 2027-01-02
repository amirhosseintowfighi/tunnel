'use strict';
/* FastLane panel. No framework: pages are template strings rendered into #root.
   Every exit has a route colour (--r0..--r5) used wherever that exit appears. */

const $ = (s, el = document) => el.querySelector(s);
const $$ = (s, el = document) => [...el.querySelectorAll(s)];
const esc = s => String(s ?? '').replace(/[&<>"']/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));

/* ---------------------------------------------------------------- i18n */
const I18N = {
  fa: {
    served_by: 'سرور خارج', one_exit: 'یک خروجی', pool_exits: 'چند خروجی (پول)', pool: 'پول', pool_mode: 'روش پخش', pool_members: 'خروجی‌های پول', pool_need: 'دست‌کم یک خروجی انتخاب کنید.',
    pool_members_hint: 'وزن: سهم هر خروجی. اولویت: در حالت جایگزین، عدد کمتر اول. سقف اتصال: بعد از آن اتصال تازه به بقیه می‌رود. پورت: اگر روی این خروجی پورت دیگری است. رزرو: فقط وقتی بقیه در دسترس نیستند.',
    pm_failover: 'جایگزین', pm_balance: 'تقسیم با وزن', pm_sticky: 'ثابت برای هر کاربر', pm_latency: 'کم‌پینگ‌ترین', pm_least: 'کم‌اتصال‌ترین',
    pmh_failover: 'همه از اولین خروجی سالم می‌روند؛ اگر قطع شد، بعدی جای آن را می‌گیرد.', pmh_balance: 'هر اتصال تازه به‌طور تصادفی به یکی از خروجی‌ها می‌رود، به نسبت وزن.',
    pmh_sticky: 'هر کاربر (IP) همیشه از یک خروجی ثابت می‌رود؛ برای سایت‌هایی که IP عوض‌شونده را دوست ندارند.', pmh_latency: 'همه از خروجی با کمترین پینگ می‌روند؛ فقط وقتی دیگری واضحاً سریع‌تر باشد جابه‌جا می‌شود.',
    pmh_least: 'اتصال تازه به خروجی‌ای می‌رود که کمترین اتصال باز را (به نسبت وزن) دارد؛ مناسب اتصال‌های طولانی مثل VLESS.',
    weight: 'وزن', priority: 'اولویت', standby: 'رزرو', svc_check: 'بررسی سرویس پشت تانل (TCP)', check_every_s: 'هر چند ثانیه',
    svc_check_hint: 'پنل از داخل تانل به همان پورت روی سرور خارج وصل می‌شود. اگر سرویس (مثلاً xray) از کار افتاده باشد، آن خروجی بعد از ۳ خطای پشت‌سرهم کنار می‌رود و بعد از ۳ موفقیت برمی‌گردد.',
    manual_failback: 'برگشت دستی: بعد از جابه‌جایی، روی خروجی رزرو بماند تا خودم برگردانم', failback_now: 'برگرداندن به خروجی اول',
    ms_active: 'فعال', ms_ready: 'آماده', ms_standby: 'رزرو', ms_drain: 'در حال تخلیه', ms_full: 'پر', ms_down: 'قطع', conns: 'اتصال',
    drain: 'تخلیه', resume: 'ادامه', make_standby: 'رزرو کن', make_normal: 'عادی کن', drain_hint: 'تخلیه: این خروجی اتصال تازه نمی‌گیرد و اتصال‌های باز تمام می‌شوند؛ برای تعمیر سرور بدون قطع کاربرها.',
    dash: 'نمای کلی', exits: 'خروجی‌ها', ports: 'پورت‌ها', stats: 'آمار', speed: 'تست سرعت', commands: 'دستورها', terminal: 'ترمینال', settings: 'تنظیمات', logs: 'گزارش‌ها', more: 'بیشتر',
    term_auth: 'برای باز کردن ترمینال، رمز و کد تازه‌ی برنامه‌ی تأیید را وارد کنید.', term_open: 'باز کردن ترمینال', bk_dl_pass: 'رمز فایل', bk_need_pass: 'خودکار متوقف است: یک رمز برای پشتیبان بگذارید.',
    srv_pin: 'گواهی آن پنل را مرجعی تأیید نکرده است. اثر انگشت زیر باید همانی باشد که در پنل آن سرور، تنظیمات، آدرس پنل، می‌بینید. توکن هنوز فرستاده نشده است.', srv_pin_ok: 'یکی است، اضافه کن', fp_title: 'اثر انگشت گواهی (SHA-256)', fp_hint: 'وقتی این سرور را به پنل دیگری اضافه می‌کنید، آن پنل باید همین را نشان دهد.',
    terminal_sub: 'یک پوسته‌ی root روی همین سرور، داخل مرورگر.',
    term_connect: 'در حال اتصال…', term_closed: 'نشست بسته شد', term_reconnect: 'اتصال دوباره',
    term_card: 'ترمینال وب', term_card_hint: 'یک پوسته‌ی کامل root روی این سرور داخل مرورگر. فقط از خود سرور و با دستور زیر روشن می‌شود، تا کسی که به پنل دست پیدا کند به سرور نرسد. برای باز کردنش ورود دو مرحله‌ای هم لازم است.', term_on: 'روشن کردن ترمینال', term_off: 'خاموش کردن ترمینال', term_is_on: 'ترمینال روشن است',
    live: 'زنده', paused: 'متوقف', pause_live: 'توقف به‌روزرسانی زنده', resume_live: 'ادامه‌ی به‌روزرسانی زنده', theme: 'تم روشن/تیره', lang_switch: 'English', signout: 'خروج',
    signin: 'ورود', username: 'نام کاربری', password: 'رمز عبور', login_sub: 'پنل مدیریت تانل‌ها',
    dash_sub: 'ترافیک این سرور الان از کدام خروجی می‌رود.',
    this_server: 'این سرور', no_exits_title: 'هنوز خروجی‌ای اضافه نشده', no_exits: 'روی سرور خارج «fastlane» را اجرا کنید، دعوت‌نامه‌ی FL2 را بگیرید و این‌جا اضافه کنید.',
    add_exit: 'افزودن خروجی', cpu: 'پردازنده', busiest_core: 'پرکارترین هسته', memory: 'حافظه', ping: 'پینگ تانل‌ها', nic: 'کارت شبکه', today: 'امروز', month: 'این ماه', last_month: 'ماه قبل', total: 'از ابتدا',
    avg: 'میانگین', min: 'کمترین', max: 'بیشترین', down: 'دانلود', up: 'آپلود', traffic_hour: 'ترافیک تانل‌ها، یک ساعت گذشته', events: 'رویدادها', no_events: 'هنوز رویدادی ثبت نشده.',
    server: 'سرور', uptime: 'روشن بودن سرور', service_uptime: 'روشن بودن سرویس', kernel: 'کرنل', bbr: 'BBR', on: 'روشن', off: 'خاموش', healthy: 'خروجی‌های سالم', forwarded: 'پورت‌های فوروارد',
    exits_sub: 'هر خروجی چند تانل آماده دارد؛ ترافیک روی بهترینِ سالم می‌رود و با قطع شدن، فوراً به بعدی منتقل می‌شود.',
    h_ok: 'سالم', h_degraded: 'بعضی تانل‌ها قطع', h_down: 'قطع', h_off: 'خاموش', h_quota: 'حجم ماه تمام شد',
    v_weak: 'ضعیف', v_cut: 'وصل است ولی ترافیک رد نمی‌کند',
    pr_test: 'اول امتحان کن', pr_wait: 'در حال وصل شدن', pr_run: 'در حال امتحان تانل‌ها؛ چیزی ذخیره نمی‌شود.', pr_good: '{0} تانل از {1} خوب کار می‌کند.', pr_none: 'هیچ تانلی کار نکرد. روی سرور خارج fastlane doctor را بزنید و فایروال ارائه‌دهنده را ببینید.',
    ri_btn: 'تعویض دعوت‌نامه', ri_title: 'دعوت‌نامه‌ی تازه برای {0}', ri_hint: 'کلیدها، آدرس و تانل‌ها از دعوت‌نامه‌ی تازه می‌آید؛ نام، پورت‌ها، مسیرها و سقف‌ها می‌ماند. اگر هیچ تانل تازه‌ای وصل نشود، قبلی خودش برمی‌گردد. در این مدت این خروجی کوتاه قطع می‌شود.', ri_go: 'تعویض', ri_wait: 'در حال امتحان؛ تا ۴۰ ثانیه طول می‌کشد…', ri_done: 'دعوت‌نامه عوض شد',
    sw_try: 'در حال امتحان…', sw_done: 'ترافیک حالا از {0} می‌رود', shaky: 'پشت سر هم قطع شده؛ فقط اگر تانل دیگری کار نکند استفاده می‌شود',
    pf_pick: 'پروفایل آماده', pf_save: 'ذخیره به نام…', pf_name: 'نام پروفایل (مثلاً ماهانه ۵۰ گیگ)', pf_hint: 'پروفایل فقط خانه‌های پایین را پر می‌کند؛ پورت‌های فروخته‌شده عوض نمی‌شوند.',
    risk_off: 'خاموش؛ تأیید می‌خواهد', risk_confirm: 'بدون تأیید شما کار می‌کند', risk_review: 'بررسی و تأیید', risk_title: 'پیش از روشن‌کردن {0} بخوانید', risk_accept: 'خواندم و مسئولیتش را می‌پذیرم', risk_on: 'روشن کن', risk_stop: 'خاموش کن', risk_exit: 'روی سرور خارج هم باید تأیید شده باشد:',
    carriers: 'تانل‌ها', active: 'فعال', in_use: 'در حال استفاده', pinned: 'ثابت‌شده', automatic: 'خودکار', switches: 'جابه‌جایی',
    test: 'تست', restart: 'ری‌استارت', turn_on: 'روشن کن', turn_off: 'خاموش کن', details: 'جزئیات',
    overview: 'نمای کلی', limits: 'محدودیت‌ها', routing: 'مسیریابی', manage: 'مدیریت',
    use_this: 'استفاده از این', back_auto: 'برگشت به خودکار', test_all: 'تست سرعت همه',
    rate_cap: 'سقف سرعت (Mbps، هر جهت)', quota_month: 'حجم ماهانه (GB)', limits_hint: 'سقف سرعت در خود کرنل اعمال می‌شود. وقتی حجم ماهانه پر شود، خروجی تا اول ماه بعد خاموش می‌ماند و بعد خودش برمی‌گردد. صفر یعنی بدون محدودیت.',
    save: 'ذخیره', saved: 'ذخیره شد', cancel: 'انصراف', remove: 'حذف', edit: 'ویرایش', close: 'بستن', confirm: 'تأیید', copy: 'کپی', copied: 'کپی شد',
    route_from: 'ترافیکِ از این آدرس‌ها (CIDR)', route_to: 'ترافیکِ به این آدرس‌ها (CIDR)', routing_hint: 'خالی بگذارید اگر این خروجی فقط برای فوروارد پورت است. چند آدرس را با ویرگول جدا کنید.',
    display_name: 'نام نمایشی', display_hint: 'به هر زبانی؛ شناسه‌ی خروجی و تانل‌ها عوض نمی‌شود.', remove_exit: 'حذف خروجی', remove_exit_q: 'خروجی «{0}» و همه‌ی تانل‌هایش از این سرور حذف شود؟',
    invite: 'دعوت‌نامه (FL2:...)', exit_id: 'شناسه (مثلاً de)', exit_added: 'خروجی اضافه شد؛ تانل‌ها در حال بالا آمدن‌اند.',
    addresses: 'آدرس‌ها', exit_address: 'آدرس خروجی', tunnel_addr: 'آدرس داخل تانل', last_check: 'آخرین بررسی',
    rtt: 'پینگ', loss: 'افت', speed_col: 'سرعت', restarts: 'ری‌استارت', not_running: 'خاموش است',
    ports_sub: 'هر پورت این سرور می‌تواند از یک خروجی جدا به سرور خارج برود؛ با حجم، مدت، سقف سرعت و تعداد کاربر.',
    new_forward: 'فوروارد جدید', no_ports_title: 'هنوز پورتی فوروارد نشده', no_ports: 'مثلاً پورت 443 این سرور را به 443 سرور آلمان بفرستید.',
    port: 'پورت', proto: 'پروتکل', via: 'مسیر', usage: 'مصرف', status: 'وضعیت', open: 'باز', closed_off: 'خاموش', closed_paused: 'متوقف', closed_expired: 'مدت تمام شد', closed_quota: 'حجم تمام شد',
    backup_via: 'از پشتیبان', no_tunnel: 'بدون تانل سالم',
    ports_label: 'پورت یا پورت‌ها', ports_hint: '443، یا 2053-2056، یا 8080,8443', dest_port: 'پورت مقصد روی خارج', dest_hint: 'خالی = همان پورت', exit_l: 'خروجی', backups: 'خروجی‌های پشتیبان', backups_hint: 'اگر خروجی اصلی هیچ تانل سالمی نداشت، به ترتیب از این‌ها.',
    note: 'یادداشت', random: 'پورت تصادفی', both: 'هر دو',
    plan: 'فروش', plan_t: 'فروش و محدودیت پورت', customer: 'مشتری', quota_gb: 'حجم (GB)', reset_days: 'تجدید حجم هر چند روز', reset_hint: '۰ = یک حجم برای کل مدت', expires: 'پایان', expires_hint: 'خالی = بدون پایان',
    rate_mbit: 'سقف سرعت (Mbps)', max_conns: 'حداکثر اتصال هم‌زمان', max_ips: 'حداکثر IP هم‌زمان', paused_l: 'متوقف', new_period: 'دوره‌ی تازه از همین الان (حجم کامل)', remove_plan: 'برداشتن همه‌ی محدودیت‌ها',
    renew: 'تمدید', renew_days: 'روز اضافه', renew_reset: 'حجم دوباره کامل شود', renewed: 'تمدید شد',
    clients: 'کاربران', clients_sub: 'IPهای وصل الان و IPهای ۲۴ ساعت گذشته', conns: 'اتصال', last_seen: 'آخرین بار', now: 'الان', no_clients: 'در ۲۴ ساعت گذشته کسی از این پورت استفاده نکرده.',
    period: 'دوره', left: 'مانده', unlimited: 'نامحدود', ends: 'پایان', days_left: '{0} روز مانده', ended: 'تمام شده',
    history_csv: 'دانلود مصرف روزانه (CSV)', reset_stats: 'صفر کردن آمار', reset_stats_q: 'آمار این مورد صفر شود؟ مصرف دوره‌ی خریدار دست نمی‌خورد.',
    remove_fwd_q: 'فوروارد پورت {0} حذف شود؟',
    stats_sub: 'هر نقطه میانگین بازه‌ی خودش است و سایه‌ی روشن تا اوج همان بازه می‌رسد؛ زمان‌های خاموش بودن سرویس خالی می‌مانند.',
    scope: 'نمایش', whole_server: 'کل سرور', traffic: 'ترافیک', nic_traffic: 'کارت شبکه', tunnels_traffic: 'همه‌ی تانل‌ها', daily: 'حجم روزانه', load: 'بار سیستم', peak: 'اوج', volume: 'حجم', cpu_mem: 'پردازنده و حافظه',
    speed_sub: 'پینگ، جیتر و افت، بعد دانلود و آپلود واقعی داخل خود تانل. ثانیه‌های اول (گرم شدن TCP) در نتیجه حساب نمی‌شوند.',
    run_test: 'شروع تست', stop: 'توقف', compare: 'مقایسه‌ی همه‌ی تانل‌ها', compare_sub: 'اول اتصال همه با هم، بعد سرعت فقط برای آن‌هایی که وصل‌اند.', duration: 'مدت هر جهت', streams: 'اتصال هم‌زمان', carrier: 'تانل', active_carrier: 'تانل فعال',
    jitter: 'جیتر', warmup: 'گرم شدن', result: 'نتیجه', ph_ping: 'پینگ', ph_download: 'دانلود', ph_upload: 'آپلود', ph_done: 'تمام', testing: 'در حال تست', waiting: 'در صف', failed: 'ناموفق', no_test: 'یک خروجی انتخاب کنید و تست را شروع کنید.', test_bytes: 'حجم مصرف‌شده‌ی تست',
    cmd_sub: 'همه‌ی کارهای اصلی از ترمینال هم انجام می‌شود. دستورها با مقادیر همین سرور آماده‌اند.',
    set_failover: 'انتخاب تانل', set_account: 'حساب', set_access: 'آدرس پنل', set_look: 'زبان و ظاهر', set_notify: 'اعلان‌ها', set_api: 'API و توکن‌ها', set_backup: 'پشتیبان', set_system: 'سیستم',
    auto_speed: 'تست سرعت خودکار', auto_speed_hint: 'روشن: ترافیک روی سریع‌ترین تانل. خاموش: روی کم‌پینگ‌ترین (جابه‌جایی هنگام قطعی همچنان کار می‌کند).',
    budget: 'سقف حجم تست در روز (GB، همه‌ی خروجی‌ها)', check_every: 'بررسی سلامت هر', speed_every: 'تست سرعت هر', speed_bytes: 'حجم هر تست (بایت)', hysteresis: 'جابه‌جایی فقط اگر این‌قدر سریع‌تر باشد', strategy: 'روش', s_fastest: 'سریع‌ترین', s_ordered: 'اولین تانل سالم به ترتیب',
    cur_pass: 'رمز فعلی', new_pass: 'رمز تازه', change_pass: 'تغییر رمز', pass_changed: 'رمز عوض شد؛ دوباره وارد شوید.', change_user: 'تغییر نام کاربری',
    code_l: 'کد تأیید', need_code: 'کد ۶ رقمی برنامه‌ی تأیید، یا یکی از کدهای بازیابی را وارد کنید.',
    set_users: 'کاربران', set_activity: 'فعالیت‌ها', two_step: 'ورود دو مرحله‌ای', two_on: 'روشن است', two_off: 'خاموش است',
    two_hint: 'بعد از رمز، یک کد ۶ رقمی از برنامه‌ی تأیید روی گوشی هم لازم می‌شود.', two_start: 'روشن کردن ورود دو مرحله‌ای',
    two_scan: 'این کلید را در Google Authenticator، Aegis یا هر برنامه‌ی TOTP وارد کنید (یا لینک را روی گوشی باز کنید)، بعد کدی که نشان می‌دهد را بنویسید.',
    two_secret: 'کلید', two_link: 'لینک برای برنامه', two_code: 'کد ۶ رقمی', two_enable: 'تأیید و روشن کردن', two_disable: 'خاموش کردن',
    rec_codes: 'کدهای بازیابی', rec_once: 'این کدها فقط همین یک بار نشان داده می‌شوند. هر کد یک بار به جای کد برنامه کار می‌کند؛ جایی امن نگهشان دارید.',
    rec_left: '{0} کد بازیابی باقی مانده', idle_l: 'خروج خودکار بعد از بی‌کاری (دقیقه)', idle_hint: 'از ۵ تا ۱۴۴۰ دقیقه، برای همه‌ی کاربران.',
    users_hint: 'مدیر همه کار می‌کند. ناظر فقط می‌بیند و چیزی را تغییر نمی‌دهد.', add_user: 'افزودن کاربر', role: 'نقش', r_admin: 'مدیر', r_viewer: 'ناظر',
    u_main: 'حساب اصلی', reset2: 'برداشتن ورود دو مرحله‌ای', viewer_ro: 'این حساب فقط خواندنی است.', two_tag: 'دو مرحله‌ای',
    act_when: 'زمان', act_who: 'کاربر', act_what: 'کار', act_ip: 'آی‌پی', act_res: 'نتیجه', no_activity: 'هنوز فعالیتی ثبت نشده.',
    activity_hint: 'هر ورود، خروج و هر تغییری که از پنل یا API انجام شود این‌جا ثبت می‌شود.', you: 'شما', sessions_l: 'نشست‌ها',
    chat_opt: 'برای اعلان در یک گروه یا کانال. با ربات روشن می‌توانید خالی بگذارید.', tg_route: 'راه رسیدن به تلگرام',
    rt_auto: 'خودکار', rt_direct: 'مستقیم', rt_tunnel: 'از تانل', tg_route_hint: 'خودکار: اول مستقیم، اگر بسته بود از تانل یکی از خروجی‌ها.',
    bot_on: 'ربات تعاملی', bot_on_hint: 'حساب‌های وصل‌شده از تلگرام وضعیت را می‌بینند، پورت‌ها را متوقف یا تمدید می‌کنند و تست سرعت می‌گیرند.',
    bot_running: 'ربات فعال است', bot_starting: 'در حال اتصال', bot_error: 'به تلگرام نمی‌رسد', bot_via: 'از راه',
    tg_accounts: 'حساب‌های تلگرام', tg_accounts_hint: 'برای هر نفر یک کد اتصال بسازید. کد ۱۵ دقیقه و فقط یک بار کار می‌کند. ناظر فقط می‌بیند.',
    pair_new: 'ساخت کد اتصال', pair_how: 'این را در چت خصوصی برای ربات بفرستید:', pair_open: 'باز کردن ربات در تلگرام', alerts: 'اعلان',
    no_tg_users: 'هنوز حسابی وصل نشده.',
    bk_restore_pass: 'رمز فایل پشتیبان', bk_restore_pass_hint: 'همان رمزی که موقع ساختن فایل گذاشتید.', bk_auto: 'پشتیبان خودکار', bk_every: 'هر چند وقت', bk_off: 'خاموش', bk_h: 'هر {0} ساعت', bk_day: 'هر روز', bk_d: 'هر {0} روز', bk_week: 'هر هفته',
    bk_keep: 'چند فایل نگه دارد', bk_pass: 'رمز برای رمزگذاری', bk_pass_hint: 'لازم است: پشتیبان همه‌ی کلیدها و رمزهای سرور را دارد و همیشه با AES-256 رمز می‌شود. بدون این رمز باز نمی‌شود، پس یادداشتش کنید.', bk_pass_keep: 'خالی = همان رمز قبلی', bk_clear_pass: 'برداشتن رمز (پشتیبان خودکار هم باید خاموش باشد)',
    bk_tg: 'فرستادن به تلگرام', bk_tg_hint: 'هر پشتیبان برای چت اعلان و مدیرهای وصل به ربات فرستاده می‌شود.', bk_now: 'همین حالا پشتیبان بگیر', bk_made: 'پشتیبان ساخته شد',
    bk_files: 'پشتیبان‌های روی سرور', bk_file: 'فایل', bk_size: 'حجم', bk_enc: 'رمزدار', bk_none: 'هنوز پشتیبانی روی سرور نیست.',
    update_now: 'به‌روزرسانی همین حالا', update_safe: 'فایل با SHA256SUMS نسخه بررسی می‌شود؛ اگر نسخه‌ی تازه بالا نیاید، نسخه‌ی فعلی خودکار برمی‌گردد.', update_q: 'نسخه‌ی {0} نصب و سرویس ری‌استارت شود؟ تانل‌ها چند ثانیه قطع می‌شوند.',
    update_started: 'به‌روزرسانی شروع شد…', update_or: 'یا روی سرور اجرا کنید:', update_done: 'به‌روزرسانی تمام شد',
    le_title: 'دامنه و گواهی Let\'s Encrypt', le_hint: 'با دامنه، پنل گواهی معتبر می‌گیرد و مرورگر هشدار نمی‌دهد. دامنه باید به IP همین سرور اشاره کند و پورت ۸۰ باز باشد. خالی = فقط گواهی خودامضا.',
    servers: 'سرورها', servers_sub: 'پنل‌های فست‌لین دیگرتان را از همین‌جا ببینید. هر ۲۰ ثانیه وضعیتشان خوانده می‌شود و اگر یکی از دسترس خارج شود اعلان می‌آید.',
    add_server: 'افزودن سرور', srv_url: 'آدرس پنل آن سرور', srv_url_hint: 'همان آدرسی که پنل را با آن باز می‌کنید، با مسیر مخفی.', srv_token: 'توکن API آن سرور',
    srv_token_hint: 'در پنل آن سرور: تنظیمات، API و توکن‌ها، یک توکن «فقط خواندن» بسازید.', srv_none_title: 'هنوز سروری اضافه نشده', srv_none: 'اگر چند سرور ایران دارید، همه را این‌جا یک‌جا ببینید.',
    srv_checking: 'در حال بررسی…', srv_unreach: 'در دسترس نیست', srv_some_down: 'بعضی خروجی‌ها قطع', srv_exits: 'خروجی‌های سالم', srv_of: '{0} از {1}', srv_closed_n: '{0} بسته',
    srv_old: 'نسخه‌ی قدیمی', srv_open: 'باز کردن پنل', srv_summary: '{0} از {1} سرور در دسترس', loading: 'در حال بارگذاری…',
    doctor: 'تشخیص', doctor_hint: 'خروجی را سر تا ته بررسی می‌کند: پایداری پینگ داخل تانل، بزرگ‌ترین بسته‌ای که رد می‌شود، ساعت سرور خارج، سرویس‌های پورت‌ها و مسیر تا خارج. نتیجه به زبان ساده گفته می‌شود.',
    sec: 'ثانیه', mins: 'دقیقه', d_run: 'شروع بررسی', d_ping: 'پایداری', d_mtu: 'بزرگ‌ترین بسته', d_clock: 'اختلاف ساعت', d_ports: 'سرویس‌ها روی خارج', d_route: 'مسیر',
    d_pinged: '{0} پینگ تا این‌جا', d_bytes: 'بایت', d_rtt_chart: 'پینگ در طول بررسی؛ خط قرمز = گم‌شده', d_p_open: 'باز', d_p_refused: 'سرویسی نیست', d_p_timeout: 'بی‌جواب', d_route_to: 'مسیر تا {0}',
    le_domain: 'دامنه', le_email: 'ایمیل (اختیاری)', le_email_hint: 'Let\'s Encrypt پیش از انقضا خبر می‌دهد.', le_wait: 'پنل ری‌استارت می‌شود. گرفتن گواهی در اولین بازدید چند ثانیه طول می‌کشد.', le_force: 'اگر سرور پشت NAT است و مطمئنید دامنه درست است، با این حال ذخیره شود؟',
    panel_port: 'پورت پنل', secret_path: 'مسیر مخفی', secret_hint: 'پنل فقط روی این مسیر باز می‌شود؛ بقیه‌ی آدرس‌ها ۴۰۴ می‌دهند. خالی = ریشه.', apply_restart: 'ذخیره و ری‌استارت پنل', new_addr: 'آدرس تازه‌ی پنل:',
    language: 'زبان پیش‌فرض پنل', theme_l: 'تم', dark: 'تیره', light: 'روشن',
    tg: 'تلگرام', tg_hint: 'از @BotFather یک ربات بسازید و توکنش را بدهید. شناسه‌ی چت را از @userinfobot بگیرید و یک بار به ربات پیام بدهید.', bot_token: 'توکن ربات', chat_id: 'شناسه‌ی چت', msg_lang: 'زبان پیام‌ها', send_test: 'ارسال آزمایشی', sent: 'فرستاده شد', disable: 'غیرفعال کردن',
    webhook: 'وب‌هوک', webhook_hint: 'هر رویداد با POST و امضای HMAC-SHA256 در هدر X-FastLane-Signature فرستاده می‌شود.', url: 'آدرس', sign_secret: 'رمز امضا (حداقل ۱۶ نویسه)', keep_secret: 'خالی = همان رمز قبلی',
    tokens_hint: 'برنامه‌ها (ربات فروش، مانیتورینگ) با توکن به API وصل می‌شوند: Authorization: Bearer <توکن>. هیچ توکنی به تنظیمات، پشتیبان و خود توکن‌ها دسترسی ندارد.', token_name: 'نام توکن', scope_l: 'دسترسی', sc_read: 'فقط دیدن', sc_ports: 'پورت‌ها', sc_full: 'کامل', create_token: 'ساختن توکن', token_once: 'این توکن فقط همین یک بار نشان داده می‌شود:', created: 'ساخته شده', last_used: 'آخرین استفاده', never: 'هرگز', no_tokens: 'هنوز توکنی ساخته نشده.',
    backup_hint: 'فایل پشتیبان همه‌ی تنظیمات، خروجی‌ها، کلیدها و پورت‌ها را دارد. جای امن نگهش دارید.', download_backup: 'دانلود پشتیبان', restore: 'بازگردانی از فایل', restore_q: 'تنظیمات فعلی با فایل جایگزین و سرویس ری‌استارت شود؟', restoring: 'بازگردانی شد؛ سرویس در حال ری‌استارت است…',
    boost: 'تنظیم شبکه (BBR و بافرها)', boost_hint: 'BBR، بافرهای بزرگ و MTU probing را روشن می‌کند؛ فقط بالا می‌برد، چیزی را کم نمی‌کند.', boost_done: 'اعمال شد', nothing_changed: 'همه‌چیز از قبل تنظیم بود',
    restart_service: 'ری‌استارت سرویس', restart_q: 'سرویس FastLane ری‌استارت شود؟ تانل‌ها چند ثانیه قطع می‌شوند.', restarting: 'در حال ری‌استارت…',
    version: 'نسخه', check_update: 'بررسی نسخه‌ی تازه', up_to_date: 'آخرین نسخه نصب است', update_avail: 'نسخه‌ی {0} آمده است', update_how: 'برای به‌روزرسانی روی سرور اجرا کنید:',
    logs_sub: 'آخرین ۵۰۰ خط گزارش سرویس.', refresh: 'تازه کردن', follow: 'دنبال کردن',
    cores: 'هسته', err_net: 'سرور جواب نداد', err_page: 'این صفحه نمایش داده نشد. متن خطا را گزارش کنید:', gb: 'GB', mbps: 'Mbps', ms: 'ms', days: 'روز', hours: 'ساعت', minutes: 'دقیقه', seconds: 'ثانیه',
    ago_s: 'همین الان', ago_m: '{0} دقیقه پیش', ago_h: '{0} ساعت پیش', ago_d: '{0} روز پیش',
  },
  en: {
    served_by: 'Served by', one_exit: 'One exit', pool_exits: 'Several exits (pool)', pool: 'Pool', pool_mode: 'How to spread', pool_members: 'Exits in the pool', pool_need: 'Choose at least one exit.',
    pool_members_hint: 'Weight: each exit\'s share. Priority: in failover, lowest first. Max connections: past it, new connections go to the others. Port: when this exit uses another port. Standby: only when the others cannot take traffic.',
    pm_failover: 'Failover', pm_balance: 'Balance by weight', pm_sticky: 'Sticky per user', pm_latency: 'Lowest ping', pm_least: 'Least connections',
    pmh_failover: 'Everything goes through the first healthy exit; if it fails, the next takes over.', pmh_balance: 'Each new connection goes to a random exit, in proportion to the weights.',
    pmh_sticky: 'Each user (IP) always goes through the same exit; for sites that dislike a changing IP.', pmh_latency: 'Everything goes through the exit with the lowest ping; it moves only when another is clearly faster.',
    pmh_least: 'New connections go to the exit with the fewest open connections (per weight); good for long connections such as VLESS.',
    weight: 'Weight', priority: 'Priority', standby: 'Standby', svc_check: 'Check the service behind the tunnel (TCP)', check_every_s: 'Every (seconds)',
    svc_check_hint: 'The panel connects through the tunnel to the same port on the exit. If the service (xray, for example) is down, that exit is taken out after 3 failures in a row and comes back after 3 passes.',
    manual_failback: 'Manual failback: after a switch, stay on the standby exit until I move it back', failback_now: 'Go back to the first exit',
    ms_active: 'active', ms_ready: 'ready', ms_standby: 'standby', ms_drain: 'draining', ms_full: 'full', ms_down: 'down', conns: 'Connections',
    drain: 'Drain', resume: 'Resume', make_standby: 'Make standby', make_normal: 'Make normal', drain_hint: 'Drain: the exit takes no new connections while open ones finish; for server maintenance without cutting users.',
    dash: 'Overview', exits: 'Exits', ports: 'Ports', stats: 'Statistics', speed: 'Speed test', commands: 'Commands', terminal: 'Terminal', settings: 'Settings', logs: 'Logs', more: 'More',
    term_auth: 'To open the terminal, enter your password and a new code from your authenticator app.', term_open: 'Open terminal', bk_dl_pass: 'Password for the file', bk_need_pass: 'Automatic backups are paused: set a backup password.',
    srv_pin: 'No authority vouches for that panel’s certificate. The fingerprint below must be the one you see in that server’s own panel under Settings, Panel address. The token has not been sent yet.', srv_pin_ok: 'It matches, add it', fp_title: 'Certificate fingerprint (SHA-256)', fp_hint: 'When you add this server to another panel, that panel must show exactly this.',
    terminal_sub: 'A root shell on this server, in your browser.',
    term_connect: 'connecting…', term_closed: 'session closed', term_reconnect: 'Reconnect',
    term_card: 'Web terminal', term_card_hint: 'A full root shell on this server in your browser. It can be turned on only on the server itself, with the command below, so that someone who gets into the panel does not get the server. Opening it also needs two-step sign-in.', term_on: 'Turn on terminal', term_off: 'Turn off terminal', term_is_on: 'Terminal is on',
    live: 'Live', paused: 'Paused', pause_live: 'Pause live updates', resume_live: 'Resume live updates', theme: 'Light/dark theme', lang_switch: 'فارسی', signout: 'Sign out',
    signin: 'Sign in', username: 'Username', password: 'Password', login_sub: 'Tunnel control panel',
    dash_sub: 'Where this server’s traffic is going right now.',
    this_server: 'This server', no_exits_title: 'No exits yet', no_exits: 'Run “fastlane” on the foreign server, copy its FL2 invite and add it here.',
    add_exit: 'Add exit', cpu: 'CPU', busiest_core: 'busiest core', memory: 'Memory', ping: 'Tunnel ping', nic: 'Network card', today: 'Today', month: 'This month', last_month: 'Last month', total: 'All time',
    avg: 'avg', min: 'min', max: 'max', down: 'Download', up: 'Upload', traffic_hour: 'Tunnel traffic, last hour', events: 'Events', no_events: 'Nothing has happened yet.',
    server: 'Server', uptime: 'Server uptime', service_uptime: 'Service uptime', kernel: 'Kernel', bbr: 'BBR', on: 'on', off: 'off', healthy: 'Healthy exits', forwarded: 'Forwarded ports',
    exits_sub: 'Each exit keeps several tunnels ready. Traffic uses the best working one and moves to the next the moment it fails.',
    h_ok: 'Healthy', h_degraded: 'Some tunnels down', h_down: 'Down', h_off: 'Off', h_quota: 'Monthly quota used',
    v_weak: 'weak', v_cut: 'connected, but traffic is cut',
    pr_test: 'Test first', pr_wait: 'connecting', pr_run: 'Trying the tunnels; nothing is saved.', pr_good: '{0} of {1} tunnels work well.', pr_none: 'No tunnel works. Run fastlane doctor on the exit and look at its provider’s firewall.',
    ri_btn: 'Replace invite', ri_title: 'New invite for {0}', ri_hint: 'Keys, address and tunnels come from the new invite; the name, ports, routes and limits stay. If none of the new tunnels connects, the old invite comes back by itself. This exit is interrupted for a moment meanwhile.', ri_go: 'Replace', ri_wait: 'Trying it; this takes up to 40 seconds…', ri_done: 'Invite replaced',
    sw_try: 'Trying…', sw_done: 'The traffic goes through {0} now', shaky: 'broke several times in a row; used only if no other tunnel works',
    pf_pick: 'Profile', pf_save: 'Save as…', pf_name: 'Name of the profile (e.g. Monthly 50 GB)', pf_hint: 'A profile only fills in the fields below; ports already sold do not change.',
    risk_off: 'Off, needs approval', risk_confirm: 'Runs without your approval', risk_review: 'Review and approve', risk_title: 'Read this before turning on {0}', risk_accept: 'I have read this and take responsibility', risk_on: 'Turn on', risk_stop: 'Turn off', risk_exit: 'It must be approved on the exit server too:',
    carriers: 'Tunnels', active: 'active', in_use: 'in use', pinned: 'pinned', automatic: 'automatic', switches: 'switches',
    test: 'Test', restart: 'Restart', turn_on: 'Turn on', turn_off: 'Turn off', details: 'Details',
    overview: 'Overview', limits: 'Limits', routing: 'Routing', manage: 'Manage',
    use_this: 'Use this', back_auto: 'Back to automatic', test_all: 'Speed-test all',
    rate_cap: 'Speed cap (Mbps, each direction)', quota_month: 'Monthly traffic (GB)', limits_hint: 'The speed cap is enforced in the kernel. When the monthly traffic is used up the exit turns off until the 1st, then comes back by itself. 0 means no limit.',
    save: 'Save', saved: 'Saved', cancel: 'Cancel', remove: 'Remove', edit: 'Edit', close: 'Close', confirm: 'Confirm', copy: 'Copy', copied: 'Copied',
    route_from: 'Traffic from these addresses (CIDR)', route_to: 'Traffic to these addresses (CIDR)', routing_hint: 'Leave empty if this exit only carries forwarded ports. Separate several with commas.',
    display_name: 'Display name', display_hint: 'Any language. The exit’s id and its tunnels stay the same.', remove_exit: 'Remove exit', remove_exit_q: 'Remove exit “{0}” and all its tunnels from this server?',
    invite: 'Invite (FL2:...)', exit_id: 'Id (e.g. de)', exit_added: 'Exit added; its tunnels are starting.',
    addresses: 'Addresses', exit_address: 'Exit address', tunnel_addr: 'Address inside the tunnel', last_check: 'Last check',
    rtt: 'Ping', loss: 'Loss', speed_col: 'Speed', restarts: 'restarts', not_running: 'is off',
    ports_sub: 'Each port of this server can go through its own exit to the foreign server, with traffic, time, speed and client limits.',
    new_forward: 'New forward', no_ports_title: 'No ports forwarded yet', no_ports: 'For example, send port 443 of this server to 443 on the German server.',
    port: 'Port', proto: 'Protocol', via: 'Route', usage: 'Usage', status: 'Status', open: 'open', closed_off: 'off', closed_paused: 'paused', closed_expired: 'expired', closed_quota: 'quota used',
    backup_via: 'via backup', no_tunnel: 'no working tunnel',
    ports_label: 'Port or ports', ports_hint: '443, or 2053-2056, or 8080,8443', dest_port: 'Port on the exit', dest_hint: 'empty = same port', exit_l: 'Exit', backups: 'Backup exits', backups_hint: 'Used in this order while the main exit has no working tunnel.',
    note: 'Note', random: 'Random port', both: 'both',
    plan: 'Plan', plan_t: 'Sell and limit this port', customer: 'Customer', quota_gb: 'Traffic (GB)', reset_days: 'Renew traffic every N days', reset_hint: '0 = one allowance for the whole plan', expires: 'Ends', expires_hint: 'empty = never',
    rate_mbit: 'Speed cap (Mbps)', max_conns: 'Max open connections', max_ips: 'Max client IPs', paused_l: 'Paused', new_period: 'Start a new period now (full traffic)', remove_plan: 'Remove all limits',
    renew: 'Renew', renew_days: 'Days to add', renew_reset: 'Refill the traffic', renewed: 'Renewed',
    clients: 'Clients', clients_sub: 'IPs connected now and in the last 24 hours', conns: 'conns', last_seen: 'Last seen', now: 'now', no_clients: 'Nobody used this port in the last 24 hours.',
    period: 'Period', left: 'left', unlimited: 'unlimited', ends: 'ends', days_left: '{0} days left', ended: 'ended',
    history_csv: 'Download daily usage (CSV)', reset_stats: 'Reset statistics', reset_stats_q: 'Reset these statistics? The buyer’s period usage is kept.',
    remove_fwd_q: 'Remove the forward of port {0}?',
    stats_sub: 'Each point is the mean of its interval; the light band reaches that interval’s peak. Times the service was off stay empty.',
    scope: 'Show', whole_server: 'Whole server', traffic: 'Traffic', nic_traffic: 'Network card', tunnels_traffic: 'All tunnels', daily: 'Daily traffic', load: 'System load', peak: 'peak', volume: 'volume', cpu_mem: 'CPU and memory',
    speed_sub: 'Ping, jitter and loss, then real download and upload inside the tunnel. The first seconds (TCP warm-up) are not counted.',
    run_test: 'Start test', stop: 'Stop', compare: 'Compare all tunnels', compare_sub: 'Connectivity of all at once, then speed for the ones that connect.', duration: 'Seconds per direction', streams: 'Parallel connections', carrier: 'Tunnel', active_carrier: 'Active tunnel',
    jitter: 'Jitter', warmup: 'warm-up', result: 'Result', ph_ping: 'Ping', ph_download: 'Download', ph_upload: 'Upload', ph_done: 'Done', testing: 'testing', waiting: 'waiting', failed: 'failed', no_test: 'Pick an exit and start a test.', test_bytes: 'Traffic used by the test',
    cmd_sub: 'Everything important also works from the terminal. Commands are filled in with this server’s values.',
    set_failover: 'Tunnel choice', set_account: 'Account', set_access: 'Panel address', set_look: 'Language and look', set_notify: 'Notifications', set_api: 'API and tokens', set_backup: 'Backup', set_system: 'System',
    auto_speed: 'Automatic speed tests', auto_speed_hint: 'On: traffic uses the fastest tunnel. Off: the lowest-latency one (failover still works).',
    budget: 'Daily speed-test traffic cap (GB, all exits)', check_every: 'Health check every', speed_every: 'Speed test every', speed_bytes: 'Bytes per test', hysteresis: 'Switch only if faster by', strategy: 'Strategy', s_fastest: 'Fastest', s_ordered: 'First working, in order',
    cur_pass: 'Current password', new_pass: 'New password', change_pass: 'Change password', pass_changed: 'Password changed. Sign in again.', change_user: 'Change username',
    code_l: 'Verification code', need_code: 'Enter the 6-digit code from your authenticator app, or one of your recovery codes.',
    set_users: 'Users', set_activity: 'Activity', two_step: 'Two-step sign-in', two_on: 'On', two_off: 'Off',
    two_hint: 'After your password, sign-in also asks for a 6-digit code from an authenticator app on your phone.', two_start: 'Turn on two-step sign-in',
    two_scan: 'Add this key to Google Authenticator, Aegis or any TOTP app (or open the link on your phone), then type the code it shows.',
    two_secret: 'Key', two_link: 'Link for the app', two_code: '6-digit code', two_enable: 'Verify and turn on', two_disable: 'Turn off',
    rec_codes: 'Recovery codes', rec_once: 'These codes are shown only this once. Each works one time in place of an app code. Keep them somewhere safe.',
    rec_left: '{0} recovery codes left', idle_l: 'Sign out after idle (minutes)', idle_hint: '5 to 1440 minutes, for every user.',
    users_hint: 'Admins can do everything. Viewers can look but cannot change anything.', add_user: 'Add user', role: 'Role', r_admin: 'Admin', r_viewer: 'Viewer',
    u_main: 'Main account', reset2: 'Remove two-step sign-in', viewer_ro: 'This account is read-only.', two_tag: 'Two-step',
    act_when: 'When', act_who: 'User', act_what: 'Action', act_ip: 'IP', act_res: 'Result', no_activity: 'No activity recorded yet.',
    activity_hint: 'Every sign-in, sign-out and change made from the panel or the API is recorded here.', you: 'you', sessions_l: 'Sessions',
    chat_opt: 'For alerts in a group or channel. With the bot on, you can leave it empty.', tg_route: 'Route to Telegram',
    rt_auto: 'Automatic', rt_direct: 'Direct', rt_tunnel: 'Through a tunnel', tg_route_hint: 'Automatic: direct first; if Telegram is blocked, through the tunnel of an exit.',
    bot_on: 'Interactive bot', bot_on_hint: 'Paired accounts check status, pause or renew ports and run speed tests from Telegram.',
    bot_running: 'Bot is running', bot_starting: 'Connecting', bot_error: 'Cannot reach Telegram', bot_via: 'via',
    tg_accounts: 'Telegram accounts', tg_accounts_hint: 'Make a pairing code for each person. A code works once, for 15 minutes. Viewers can only look.',
    pair_new: 'Make pairing code', pair_how: 'Send this to the bot in a private chat:', pair_open: 'Open the bot in Telegram', alerts: 'Alerts',
    no_tg_users: 'No accounts paired yet.',
    bk_restore_pass: 'Password of the backup file', bk_restore_pass_hint: 'The one you chose when the file was made.', bk_auto: 'Automatic backups', bk_every: 'How often', bk_off: 'Off', bk_h: 'Every {0} hours', bk_day: 'Every day', bk_d: 'Every {0} days', bk_week: 'Every week',
    bk_keep: 'Files to keep', bk_pass: 'Encryption password', bk_pass_hint: 'Required: a backup holds every key and password of the server and is always encrypted with AES-256. It cannot be opened without this password, so write it down.', bk_pass_keep: 'Empty = keep the current password', bk_clear_pass: 'Remove the password (automatic backups must be off)',
    bk_tg: 'Send to Telegram', bk_tg_hint: 'Each backup goes to the alert chat and to admins paired with the bot.', bk_now: 'Back up now', bk_made: 'Backup made',
    bk_files: 'Backups on this server', bk_file: 'File', bk_size: 'Size', bk_enc: 'Encrypted', bk_none: 'No backups on this server yet.',
    update_now: 'Update now', update_safe: 'The download is checked against the release SHA256SUMS; if the new version does not stay up, the current one is put back by itself.', update_q: 'Install {0} and restart the service? Tunnels drop for a few seconds.',
    update_started: 'Update started…', update_or: 'Or run on the server:', update_done: 'Update finished',
    le_title: 'Domain and Let\'s Encrypt certificate', le_hint: 'With a domain the panel gets a trusted certificate and browsers stop warning. The domain must point to this server and port 80 must be open. Empty = self-signed only.',
    servers: 'Servers', servers_sub: 'Watch your other FastLane panels from here. Each is read every 20 seconds, and you get an alert when one stops answering.',
    add_server: 'Add server', srv_url: 'Address of that panel', srv_url_hint: 'The address you open that panel with, including its secret path.', srv_token: 'API token of that panel',
    srv_token_hint: 'In that panel: Settings, API and tokens, create a "Read only" token.', srv_none_title: 'No servers added yet', srv_none: 'If you run several Iran servers, see them all here in one place.',
    srv_checking: 'Checking…', srv_unreach: 'Unreachable', srv_some_down: 'Some exits down', srv_exits: 'Healthy exits', srv_of: '{0} of {1}', srv_closed_n: '{0} closed',
    srv_old: 'older version', srv_open: 'Open panel', srv_summary: '{0} of {1} servers reachable', loading: 'Loading…',
    doctor: 'Diagnose', doctor_hint: 'Checks this exit end to end: ping stability through the tunnel, the largest packet that passes, the exit\'s clock, the services behind your ports, and the route to the exit. Findings are written in plain words.',
    sec: 's', mins: 'min', d_run: 'Run check', d_ping: 'Stability', d_mtu: 'Largest packet', d_clock: 'Clock difference', d_ports: 'Services on the exit', d_route: 'Route',
    d_pinged: '{0} pings so far', d_bytes: 'bytes', d_rtt_chart: 'Ping during the check; red line = lost', d_p_open: 'open', d_p_refused: 'nothing listens', d_p_timeout: 'no answer', d_route_to: 'Route to {0}',
    le_domain: 'Domain', le_email: 'Email (optional)', le_email_hint: 'Let\'s Encrypt writes before a certificate expires.', le_wait: 'The panel restarts. Getting the certificate takes a few seconds on the first visit.', le_force: 'If this server is behind NAT and you are sure the domain is right, save anyway?',
    panel_port: 'Panel port', secret_path: 'Secret path', secret_hint: 'The panel opens only under this path; every other address answers 404. Empty = root.', apply_restart: 'Save and restart the panel', new_addr: 'New panel address:',
    language: 'Default panel language', theme_l: 'Theme', dark: 'Dark', light: 'Light',
    tg: 'Telegram', tg_hint: 'Create a bot with @BotFather and paste its token. Get your chat id from @userinfobot, and send your bot one message first.', bot_token: 'Bot token', chat_id: 'Chat id', msg_lang: 'Message language', send_test: 'Send a test', sent: 'Sent', disable: 'Turn off',
    webhook: 'Webhook', webhook_hint: 'Each event is POSTed with an HMAC-SHA256 signature in the X-FastLane-Signature header.', url: 'Address', sign_secret: 'Signing secret (16+ characters)', keep_secret: 'empty = keep the current secret',
    tokens_hint: 'Programs (a sales bot, monitoring) use the API with a token: Authorization: Bearer <token>. No token can reach settings, backups or the tokens themselves.', token_name: 'Token name', scope_l: 'Access', sc_read: 'Read only', sc_ports: 'Ports', sc_full: 'Full', create_token: 'Create token', token_once: 'This token is shown only once:', created: 'Created', last_used: 'Last used', never: 'never', no_tokens: 'No tokens yet.',
    backup_hint: 'The backup holds every setting, exit, key and port. Keep it somewhere safe.', download_backup: 'Download backup', restore: 'Restore from file', restore_q: 'Replace the current settings with this file and restart the service?', restoring: 'Restored; the service is restarting…',
    boost: 'Network tuning (BBR and buffers)', boost_hint: 'Turns on BBR, large buffers and MTU probing. It only raises limits, never lowers them.', boost_done: 'Applied', nothing_changed: 'Everything was already set',
    restart_service: 'Restart service', restart_q: 'Restart FastLane? Tunnels drop for a few seconds.', restarting: 'Restarting…',
    version: 'Version', check_update: 'Check for updates', up_to_date: 'You have the latest version', update_avail: 'Version {0} is out', update_how: 'To update, run on the server:',
    logs_sub: 'The last 500 lines of the service log.', refresh: 'Refresh', follow: 'Follow',
    cores: 'cores', err_net: 'The server did not answer', err_page: 'This page could not be shown. Please report the error:', gb: 'GB', mbps: 'Mbps', ms: 'ms', days: 'days', hours: 'h', minutes: 'min', seconds: 's',
    ago_s: 'just now', ago_m: '{0} min ago', ago_h: '{0} h ago', ago_d: '{0} days ago',
  },
};
let LANG = document.documentElement.lang === 'en' ? 'en' : 'fa';
const t = (k, ...a) => (I18N[LANG][k] ?? I18N.en[k] ?? k).replace(/\{(\d)\}/g, (_, i) => a[i] ?? '');

/* ---------------------------------------------------------------- icons */
const ICONS = {
  dash: '<path d="M4 18c4 0 5-12 16-12"/><path d="M4 18c6 0 7-5 16-5"/><circle cx="4" cy="18" r="2"/>',
  exits: '<circle cx="12" cy="12" r="9"/><path d="M3 12h18M12 3c3 3.2 3 14.8 0 18M12 3c-3 3.2-3 14.8 0 18"/>',
  ports: '<path d="M4 7h10M4 12h16M4 17h10"/><path d="m17 4 3 3-3 3M17 14l3 3-3 3"/>',
  stats: '<path d="M4 20V10M10 20V4M16 20v-7M22 20H2"/>',
  speed: '<path d="M12 14l4-5"/><path d="M3.5 18a9 9 0 1 1 17 0"/>',
  commands: '<path d="m5 8 4 4-4 4M12 17h7"/>',
  terminal: '<rect x="2" y="4" width="20" height="16" rx="2"/><path d="m6 9 3 3-3 3M13 15h5"/>',
  servers: '<rect x="3" y="4" width="18" height="7" rx="2"/><rect x="3" y="13" width="18" height="7" rx="2"/><path d="M7 7.5h.01M7 16.5h.01"/>',
  dns: '<path d="M4 7h10l3 3-3 3H4zM20 13H10"/><path d="M8 13v8M4 21h8"/>',
  settings: '<circle cx="12" cy="12" r="3"/><path d="M19.4 15a1.7 1.7 0 0 0 .3 1.8l.1.1a2 2 0 1 1-2.8 2.8l-.1-.1a1.7 1.7 0 0 0-1.8-.3 1.7 1.7 0 0 0-1 1.5V21a2 2 0 1 1-4 0v-.1a1.7 1.7 0 0 0-1.1-1.5 1.7 1.7 0 0 0-1.8.3l-.1.1a2 2 0 1 1-2.8-2.8l.1-.1a1.7 1.7 0 0 0 .3-1.8 1.7 1.7 0 0 0-1.5-1H3a2 2 0 1 1 0-4h.1a1.7 1.7 0 0 0 1.5-1.1 1.7 1.7 0 0 0-.3-1.8l-.1-.1a2 2 0 1 1 2.8-2.8l.1.1a1.7 1.7 0 0 0 1.8.3H9a1.7 1.7 0 0 0 1-1.5V3a2 2 0 1 1 4 0v.1a1.7 1.7 0 0 0 1 1.5 1.7 1.7 0 0 0 1.8-.3l.1-.1a2 2 0 1 1 2.8 2.8l-.1.1a1.7 1.7 0 0 0-.3 1.8V9a1.7 1.7 0 0 0 1.5 1H21a2 2 0 1 1 0 4h-.1a1.7 1.7 0 0 0-1.5 1z"/>',
  logs: '<path d="M14 3H6a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V9z"/><path d="M14 3v6h6M8 13h8M8 17h5"/>',
  map: '<circle cx="5" cy="12" r="2.4"/><path d="M7.4 12c5 0 3-6 11.6-6M7.4 12H19M7.4 12c5 0 3 6 11.6 6"/>',
  health: '<path d="M18 8a6 6 0 1 0-12 0c0 7-3 8-3 8h18s-3-1-3-8"/><path d="M10 20a2.2 2.2 0 0 0 4 0"/>',
  more: '<circle cx="5" cy="12" r="1.5"/><circle cx="12" cy="12" r="1.5"/><circle cx="19" cy="12" r="1.5"/>',
  pause: '<path d="M9 5v14M15 5v14"/>',
  play: '<path d="M7 4.5v15l12-7.5z"/>',
  sun: '<circle cx="12" cy="12" r="4"/><path d="M12 2v2M12 20v2M4.9 4.9l1.4 1.4M17.7 17.7l1.4 1.4M2 12h2M20 12h2M4.9 19.1l1.4-1.4M17.7 6.3l1.4-1.4"/>',
  out: '<path d="M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4M16 17l5-5-5-5M21 12H9"/>',
  plus: '<path d="M12 5v14M5 12h14"/>',
  power: '<path d="M12 3v9"/><path d="M6.3 7.3a8 8 0 1 0 11.4 0"/>',
  restart: '<path d="M3 12a9 9 0 0 1 15.5-6.3L21 8M21 3v5h-5"/><path d="M21 12a9 9 0 0 1-15.5 6.3L3 16M3 21v-5h5"/>',
  gauge: '<path d="M12 14l4-5"/><path d="M3.5 18a9 9 0 1 1 17 0"/>',
  copy: '<rect x="9" y="9" width="12" height="12" rx="2"/><path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"/>',
  x: '<path d="M18 6 6 18M6 6l12 12"/>',
  edit: '<path d="M12 20h9"/><path d="M16.5 3.5a2.1 2.1 0 0 1 3 3L7 19l-4 1 1-4z"/>',
  trash: '<path d="M3 6h18M8 6V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2M19 6l-1 14a2 2 0 0 1-2 2H8a2 2 0 0 1-2-2L5 6"/>',
  users: '<path d="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2"/><circle cx="9" cy="7" r="4"/><path d="M23 21v-2a4 4 0 0 0-3-3.9M16 3.1a4 4 0 0 1 0 7.8"/>',
  tag: '<path d="M20.6 13.4 13.4 20.6a2 2 0 0 1-2.8 0L2 12V2h10l8.6 8.6a2 2 0 0 1 0 2.8z"/><circle cx="7" cy="7" r="1.5"/>',
  down: '<path d="M12 4v16M6 14l6 6 6-6"/>',
  globe: '<circle cx="12" cy="12" r="9"/><path d="M3 12h18"/>',
  pool: '<circle cx="5" cy="6" r="2"/><circle cx="5" cy="18" r="2"/><circle cx="19" cy="12" r="2"/><path d="M7 6c5 0 5 6 10 6M7 18c5 0 5-6 10-6"/>',
  lang: '<path d="M4 5h9M8.5 3v2M6 5c0 4 3 7 6 8M11 5c-1 4-4 7-7 8"/><path d="m13 21 4-9 4 9M14.5 18h5"/>',
};
const icon = (n, cls = '') => `<svg class="${cls}" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">${ICONS[n] || ''}</svg>`;

/* ---------------------------------------------------------------- formatting */
const fmtN = (v, d = 1) => (v >= 100 || d === 0 ? Math.round(v).toString() : v.toFixed(d));
function bytes(b) {
  b = +b || 0;
  const u = ['B', 'KB', 'MB', 'GB', 'TB', 'PB'];
  let i = 0;
  while (b >= 1024 && i < u.length - 1) { b /= 1024; i++; }
  return [fmtN(b, i ? 1 : 0), u[i]];
}
function bps(v) {
  v = +v || 0;
  const u = ['bps', 'Kbps', 'Mbps', 'Gbps'];
  let i = 0;
  while (v >= 1000 && i < u.length - 1) { v /= 1000; i++; }
  return [fmtN(v, i ? 1 : 0), u[i]];
}
const B = b => { const [v, u] = bytes(b); return `<span class="num">${v}<small> ${u}</small></span>`; };
const Bt = b => bytes(b).join(' ');
const R = v => { const [n, u] = bps(v); return `<span class="num">${n}<small> ${u}</small></span>`; };
const Rt = v => bps(v).join(' ');
function dur(s) {
  s = Math.max(0, Math.floor(s || 0));
  const d = Math.floor(s / 86400), h = Math.floor(s % 86400 / 3600), m = Math.floor(s % 3600 / 60);
  const p = (a, ua, b, ub) => (LANG === 'fa' ? `${a} ${ua} و ${b} ${ub}` : `${a}${ua} ${b}${ub}`);
  const [D, HH, M, SS] = LANG === 'fa' ? ['روز', 'ساعت', 'دقیقه', 'ثانیه'] : ['d', 'h', 'm', 's'];
  if (d) return p(d, D, h, HH);
  if (h) return p(h, HH, m, M);
  return p(m, M, s % 60, SS);
}
function ago(unix) {
  if (!unix) return t('never');
  const s = Date.now() / 1000 - unix;
  if (s < 60) return t('ago_s');
  if (s < 3600) return t('ago_m', Math.round(s / 60));
  if (s < 86400) return t('ago_h', Math.round(s / 3600));
  return t('ago_d', Math.round(s / 86400));
}
const loc = () => (LANG === 'fa' ? 'fa-IR-u-nu-latn' : 'en-GB');
const timeStr = unix => new Date(unix * 1000).toLocaleTimeString(loc(), { hour: '2-digit', minute: '2-digit' });
const dateStr = unix => new Date(unix * 1000).toLocaleDateString(loc(), { year: 'numeric', month: 'short', day: 'numeric' });
const dtStr = unix => new Date(unix * 1000).toLocaleString(loc(), { month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit' });

/* ---------------------------------------------------------------- api */
// The page asks for news every few seconds, which must not keep an abandoned
// session alive: requests say so unless the person did something since the last one.
let acted = true;
['pointerdown', 'keydown'].forEach(ev => addEventListener(ev, () => { acted = true; }, true));
async function api(path, opt = {}) {
  opt.headers = Object.assign({ 'X-FastLane': '1' }, opt.body ? { 'Content-Type': 'application/json' } : {}, opt.headers || {});
  if (!acted) opt.headers['X-FastLane-Poll'] = '1';
  acted = false;
  if (opt.body && typeof opt.body !== 'string') opt.body = JSON.stringify(opt.body);
  let r;
  try { r = await fetch('api/' + path, opt); } catch (e) { throw new Error(t('err_net')); }
  let j = {};
  try { j = await r.json(); } catch (e) {}
  if (r.status === 401 && path !== 'login') { if (!$('#lf')) showLogin(); throw new Error(j.error || 'login required'); }
  if (!r.ok) { const er = new Error(j.error || r.statusText); er.data = j; er.status = r.status; throw er; }
  return j;
}
const post = (p, body = {}) => api(p, { method: 'POST', body });

function toast(msg, err) {
  const el = document.createElement('div');
  el.className = 'toast' + (err ? ' err' : '');
  el.textContent = msg;
  $('#toasts').append(el);
  setTimeout(() => el.remove(), err ? 5000 : 2600);
}
async function act(fn, okMsg) {
  try { const r = await fn(); if (S.drawer) S.drawer.dirty = false; if (okMsg) toast(okMsg); await refresh(); return r; } catch (e) { toast(e.message, true); }
}
function copy(text) {
  (navigator.clipboard?.writeText(text) || Promise.reject()).then(() => toast(t('copied'))).catch(() => {
    const ta = document.createElement('textarea'); ta.value = text; document.body.append(ta); ta.select();
    try { document.execCommand('copy'); toast(t('copied')); } catch (e) {} ta.remove();
  });
}

/* ---------------------------------------------------------------- state */
const S = { ov: null, live: true, page: 'dash', timer: null, drawer: null, modal: null, stats: { range: '24h', scope: 'server' }, job: null, update: null };
const routeVar = name => { const i = (S.ov?.exits || []).findIndex(e => e.name === name); return `var(--r${(i < 0 ? 0 : i) % 6})`; };
const exitLabel = e => e?.label || e?.name || '';
const exitByName = n => (S.ov?.exits || []).find(e => e.name === n);
const PAGES = ['dash', 'exits', 'ports', 'stats', 'speed', 'servers', 'dns', 'commands', 'terminal', 'settings', 'logs', 'map', 'health'];
const NAVLESS = ['map', 'health']; // reached from the overview, the bell and the menu of the phone

/* ---------------------------------------------------------------- login */
function showLogin() {
  clearInterval(S.timer);
  closeOverlay();
  window.Term?.close();
  S.ov = null;
  S.page = ''; // stops the timers of the page that was open
  $('#root').innerHTML = `
  <div class="login"><div class="box">
    <form class="panel form" id="lf">
      <div class="mark">${logo(44)}<div><b>FastLane</b><span>${t('login_sub')}</span></div></div>
      <div class="field"><label for="lu">${t('username')}</label><input type="text" id="lu" autocomplete="username" dir="ltr" required></div>
      <div class="field"><label for="lp">${t('password')}</label><input type="password" id="lp" autocomplete="current-password" dir="ltr" required></div>
      <div class="field hide" id="lcw"><label for="lc">${t('code_l')}</label><input type="text" id="lc" autocomplete="one-time-code" inputmode="numeric" dir="ltr" maxlength="24" placeholder="123456"><span class="hint">${t('need_code')}</span></div>
      <button class="btn pri" style="justify-content:center">${t('signin')}</button>
      <div class="msg err" id="lm"></div>
      <div class="foot"><button type="button" class="btn ghost sm" id="llang">${icon('lang')}${t('lang_switch')}</button>
        <button type="button" class="btn ghost sm" id="ltheme">${icon('sun')}${t('theme')}</button></div>
    </form>
  </div></div>`;
  $('#lu').focus();
  $('#lf').onsubmit = async e => {
    e.preventDefault();
    $('#lm').textContent = '';
    const need = !$('#lcw').classList.contains('hide');
    try { await post('login', { user: $('#lu').value, pass: $('#lp').value, code: need ? $('#lc').value.trim() : '' }); start(); } catch (er) {
      if (er.data?.need_code && !need) { $('#lcw').classList.remove('hide'); $('#lc').focus(); return; }
      $('#lm').textContent = er.message;
      if (need) { $('#lc').value = ''; $('#lc').focus(); }
    }
  };
  $('#llang').onclick = () => { setLang(LANG === 'fa' ? 'en' : 'fa'); showLogin(); };
  $('#ltheme').onclick = toggleTheme;
}

function logo(sz = 30) { // a tunnel portal with the road going in
  return `<svg width="${sz}" height="${sz}" viewBox="0 0 32 32" aria-hidden="true"><path d="M2 28V16a14 14 0 0 1 28 0v12z" fill="var(--text)"/><path d="M13.5 11h5L25 28H7z" fill="var(--solid)"/><path d="M16 13v3M16 19v3.5M16 25v3" stroke="var(--lamp)" stroke-width="2.4"/></svg>`;
}

/* small vector scenes for empty pages */
function art(kind) {
  const hill = '<path d="M8 128 58 70l22 20 44-62 16-10 18 12 50 62 24-22 60 58z" fill="var(--mid)"/><path d="m140 18 18 12 50 62 24-22 60 58H176l-20-46 6-34z" fill="var(--mid2)"/><path d="m124 28 16-10 18 12 10 13-14 9-12-11-12 13-14-6z" fill="var(--snow)"/>';
  const ground = '<path d="M0 128h300v4H0z" fill="var(--line2)"/>';
  const tree = (x, h) => `<path d="M${x} 128C${x - h * .2} ${128 - h * .3} ${x - h * .14} ${128 - h * .74} ${x} ${128 - h}C${x + h * .14} ${128 - h * .74} ${x + h * .2} ${128 - h * .3} ${x} 128z" fill="var(--near)"/>`;
  const body = {
    exits: `${hill}<path d="M118 128V98a32 32 0 0 1 64 0v30z" fill="var(--far)"/><path d="M126 128V98a24 24 0 0 1 48 0v30z" fill="var(--road)"/>
      <path d="M96 106h108v9H96z" fill="var(--snow)"/><path d="M106 106h14l-7 9h-14zM134 106h14l-7 9h-14zM162 106h14l-7 9h-14zM190 106h14l-7 9h-14z" fill="var(--bad)"/><path d="M102 115h5v13h-5zM193 115h5v13h-5z" fill="var(--near)"/>${tree(40, 46)}${tree(252, 58)}`,
    ports: `${hill}<path d="M138 74h24l66 54H72z" fill="var(--road)"/><path d="M150 80v7M150 94v9M150 111v12" stroke="var(--lamp)" stroke-width="3.5"/><path d="M61 58h4v70h-4zM235 58h4v70h-4zM61 58h178v4H61z" fill="var(--near)"/><rect x="88" y="50" width="52" height="24" rx="4" fill="var(--btn)"/><rect x="160" y="50" width="52" height="24" rx="4" fill="var(--btn)"/><path d="M114 55v12m-5-5 5 5 5-5M186 55v12m-5-5 5 5 5-5" stroke="var(--btn-text)" stroke-width="2.4" fill="none"/>`,
    servers: `${hill}${[70, 150, 230].map(x => `<path d="M${x - 24} 128v-16a24 24 0 0 1 48 0v16z" fill="var(--far)"/><path d="M${x - 17} 128v-16a17 17 0 0 1 34 0v16z" fill="var(--road)"/><circle cx="${x}" cy="103" r="3" fill="var(--lamp)"/>`).join('')}`,
  }[kind];
  return `<svg class="art" viewBox="0 0 300 132" aria-hidden="true">${body}${ground}</svg>`;
}
/* state as a sign, not only a colour: a tick, a warning, a cross, or a plain dot */
const signal = (up, cls = up ? 'ok' : 'bad') => `<svg class="sig ${cls}" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="${cls === 'none' || cls === '' ? 'M8 8h.01' : !up ? 'm4 4 8 8M12 4l-8 8' : cls === 'warn' ? 'M8 3v6M8 13h.01' : 'm3 8.5 3.4 3.4L13 5'}"/></svg>`;
/* a tunnel mouth: lit and with a moving lane when traffic can pass */
function portal(col, open) {
  return `<svg class="portal" viewBox="0 0 104 72" aria-hidden="true"><path d="M0 72 22 34l14 10L56 8l8-4 9 6 31 62z" fill="var(--mid)"/><path d="m64 4 9 6 31 62H78L66 40z" fill="var(--mid2)"/><path d="m56 8 8-4 9 6 5 10-7 5-6-6-6 7-7-4z" fill="var(--snow)"/>
    <path d="M26 72V54a24 24 0 0 1 48 0v18z" fill="var(--far)"/><path d="M32 72V54a18 18 0 0 1 36 0v18z" fill="${open ? col : 'var(--road)'}"/>${open ? '<path d="M46 50h8l12 22H34z" fill="var(--road)"/><path d="M50 53v4M50 61v7" stroke="var(--snow)" stroke-width="2.4"/>' : '<path d="m43 50 14 14M57 50 43 64" stroke="var(--bad)" stroke-width="4" stroke-linecap="round"/>'}</svg>`;
}

function setLang(l) {
  LANG = l;
  localStorage.setItem('fl.lang', l);
  document.documentElement.lang = l;
  document.documentElement.dir = l === 'fa' ? 'rtl' : 'ltr';
}
function toggleTheme() {
  const n = document.documentElement.getAttribute('data-theme') === 'light' ? 'dark' : 'light';
  document.documentElement.setAttribute('data-theme', n);
  localStorage.setItem('fl.theme', n);
  if (S.ov) paint();
}

/* ---------------------------------------------------------------- shell */
function shell() {
  const admin = (S.ov?.role || 'admin') === 'admin';
  const nav = PAGES.filter(p => !NAVLESS.includes(p) && (p !== 'servers' || admin) && (p !== 'terminal' || (admin && S.ov?.terminal))).map(p => `<a href="#/${p}" data-p="${p}">${t(p)}</a>`).join('');
  const tabs = ['dash', 'exits', 'ports', 'stats'].map(p => `<a href="#/${p}" data-p="${p}">${icon(p)}<span>${t(p)}</span></a>`).join('') +
    `<a href="#" id="moreBtn">${icon('more')}<span>${t('more')}</span></a>`;
  $('#root').innerHTML = `
  <div class="shell">
    <header class="rail">
      <div class="brand">${logo(28)}<b>FastLane</b></div>
      <nav class="nav" aria-label="main">${nav}</nav>
      <div class="tools">
        <a class="iconbtn bell" href="#/health"></a>
        <button class="iconbtn" id="live"></button>
        <button class="iconbtn" id="lang" title="${t('lang_switch')}" aria-label="${t('lang_switch')}">${icon('lang')}</button>
        <button class="iconbtn" id="theme" title="${t('theme')}" aria-label="${t('theme')}">${icon('sun')}</button>
        <button class="iconbtn" id="out" title="${t('signout')}" aria-label="${t('signout')}">${icon('out')}</button>
      </div>
    </header>
    <header class="topbar">${logo(26)}<b>FastLane</b><span class="sp"></span><a class="iconbtn bell" href="#/health"></a><button class="iconbtn" id="live2"></button></header>
    <main id="main" tabindex="-1"></main>
  </div>
  <nav class="tabbar" aria-label="main">${tabs}</nav>
  <div id="overlay"></div>`;
  const liveBtn = () => {
    $$('#live,#live2').forEach(b => { b.classList.toggle('paused', !S.live); b.innerHTML = icon(S.live ? 'pause' : 'play'); b.title = S.live ? t('pause_live') : t('resume_live'); b.setAttribute('aria-label', b.title); });
  };
  $$('#live,#live2').forEach(b => b.onclick = () => { S.live = !S.live; liveBtn(); if (S.live) refresh(); });
  liveBtn();
  $('#lang').onclick = () => { setLang(LANG === 'fa' ? 'en' : 'fa'); shell(); paint(true); };
  $('#theme').onclick = toggleTheme;
  $('#out').onclick = async () => { try { await post('logout'); } catch (e) {} showLogin(); };
  $('#moreBtn').onclick = e => { e.preventDefault(); moreSheet(); };
}

function moreSheet() {
  const o = $('#overlay'), admin = (S.ov?.role || 'admin') === 'admin';
  o.innerHTML = `<div class="sheet" id="sh"><div class="in" role="menu">
    ${['map', 'health', 'speed', ...(admin ? ['servers'] : []), 'dns', 'commands', ...(admin && S.ov?.terminal ? ['terminal'] : []), 'settings', 'logs'].map(p => `<a href="#/${p}" role="menuitem">${icon(p)}${t(p)}</a>`).join('')}
    <button class="row" id="shl">${icon('lang')}${t('lang_switch')}</button>
    <button class="row" id="sht">${icon('sun')}${t('theme')}</button>
    <button class="row" id="sho">${icon('out')}${t('signout')}</button></div></div>`;
  const close = () => { o.innerHTML = ''; };
  $('#sh').onclick = e => { if (e.target.id === 'sh' || e.target.closest('a')) close(); };
  $('#shl').onclick = () => { close(); setLang(LANG === 'fa' ? 'en' : 'fa'); shell(); paint(true); };
  $('#sht').onclick = () => { close(); toggleTheme(); };
  $('#sho').onclick = async () => { close(); try { await post('logout'); } catch (e) {} showLogin(); };
}

function markNav() {
  $$('[data-p]').forEach(a => { if (a.dataset.p === (S.page === 'map' ? 'dash' : S.page)) a.setAttribute('aria-current', 'page'); else a.removeAttribute('aria-current'); });
  const n = S.ov?.alerts || 0;
  $$('.bell').forEach(a => {
    if (a.dataset.n === String(n) + LANG) return;
    a.dataset.n = n + LANG;
    a.innerHTML = icon('health') + (n ? `<i class="num">${n > 9 ? '9+' : n}</i>` : '');
    a.title = n ? t('al_bell', n) : t('health');
    a.setAttribute('aria-label', a.title);
  });
}

/* the page is repainted on every poll unless the user is typing in it */
function busy() {
  const a = document.activeElement;
  return a && (a.matches('input,textarea,select') || a.isContentEditable) && $('#root').contains(a);
}

function paint(force) {
  if (!S.ov) return;
  markNav();
  const main = $('#main');
  if (!main) return;
  const fn = PAGEFN[S.page] || PAGEFN.dash;
  const keepScroll = window.scrollY;
  if (force || !busy() || !main.contains(document.activeElement)) {
    if (!(S.page === 'settings' && !force) && !(S.page === 'logs' && !force) && !(S.page === 'terminal' && !force)) {
      try {
        main.innerHTML = fn.html();
        fn.bind?.(main);
      } catch (e) { // say so instead of leaving an empty page
        console.error(e);
        main.innerHTML = `<div class="panel empty"><h3>${t('err_page')}</h3><div class="ltr mute">${esc(e.message)}</div></div>`;
      }
      window.scrollTo(0, keepScroll);
    }
  }
  // a form that was changed but not saved keeps what was typed
  if (S.drawer && !S.drawer.dirty && !(busy() && $('#overlay').contains(document.activeElement))) S.drawer.update?.();
}

async function refresh() {
  try {
    S.ov = await api('overview');
    paint();
  } catch (e) { /* login screen or network trouble */ }
}

function go() {
  const p = (location.hash.match(/^#\/(\w+)/) || [])[1];
  S.page = PAGES.includes(p) ? p : 'dash';
  if (S.page !== 'terminal' && window.Term) window.Term.close();
  closeOverlay();
  PAGEFN[S.page]?.enter?.();
  paint(true);
  $('#main')?.focus({ preventScroll: true });
  window.scrollTo(0, 0);
}

async function start() {
  try { S.ov = await api('overview'); } catch (e) { return showLogin(); }
  if (!localStorage.getItem('fl.lang') && S.ov.lang && S.ov.lang !== LANG) setLang(S.ov.lang);
  document.body.dataset.role = S.ov.role || 'admin';
  shell();
  go();
  clearInterval(S.timer);
  if (!S.update) api('update').then(u => { S.update = u; }).catch(() => {}); // a new release? asked once per visit
  S.timer = setInterval(() => { if (S.live && !document.hidden) refresh(); }, 3000);
}
window.addEventListener('hashchange', () => { if (S.ov) go(); });

/* ---------------------------------------------------------------- overlays */
function closeOverlay() { S.drawer = null; S.modal = null; const o = $('#overlay'); if (o) o.innerHTML = ''; }
document.addEventListener('keydown', e => { if (e.key === 'Escape' && (S.drawer || S.modal)) closeOverlay(); });

function drawer(title, tabs, render, opts = {}) {
  S.modal = null;
  const d = { tab: tabs[0]?.[0], update: null };
  S.drawer = d;
  const o = $('#overlay');
  o.innerHTML = `<div class="scrim" id="scrim"><aside class="drawer" role="dialog" aria-modal="true" aria-label="${esc(title)}">
    <header><h2 id="dt">${title}</h2><span class="sp"></span>${opts.head || ''}<button class="iconbtn" id="dx" title="${t('close')}">${icon('x')}</button></header>
    ${tabs.length > 1 ? `<div class="tabs" role="tablist">${tabs.map(([k, l]) => `<button role="tab" data-tab="${k}">${l}</button>`).join('')}</div>` : ''}
    <div class="content" id="dc"></div></aside></div>`;
  $('#scrim').onclick = e => { if (e.target.id === 'scrim') closeOverlay(); };
  $('#dx').onclick = closeOverlay;
  $('#dc').addEventListener('input', () => { d.dirty = true; });
  d.update = () => {
    if (S.drawer !== d) return;
    d.dirty = false;
    $$('[data-tab]', o).forEach(b => b.setAttribute('aria-selected', b.dataset.tab === d.tab));
    const c = $('#dc');
    const st = c.scrollTop;
    c.innerHTML = render(d.tab);
    opts.bind?.(c, d.tab);
    c.scrollTop = st;
  };
  $$('[data-tab]', o).forEach(b => b.onclick = () => { d.tab = b.dataset.tab; d.update(); });
  d.update();
  $('#dx').focus();
  return d;
}

function modal(html, bind) {
  S.drawer = null;
  S.modal = true;
  const o = $('#overlay');
  o.innerHTML = `<div class="scrim center" id="scrim"><div class="modal" role="dialog" aria-modal="true">${html}</div></div>`;
  $('#scrim').onclick = e => { if (e.target.id === 'scrim') closeOverlay(); };
  bind?.($('.modal', o));
  ($('.modal input,.modal textarea,.modal select', o) || $('.modal button', o))?.focus();
}

function confirmBox(text, okLabel, danger) {
  return new Promise(res => {
    modal(`<h2>${t('confirm')}</h2><p>${esc(text)}</p><div class="foot"><button class="btn" id="cn">${t('cancel')}</button><button class="btn ${danger ? 'danger' : 'pri'}" id="cy">${okLabel || t('confirm')}</button></div>`, m => {
      $('#cn', m).onclick = () => { closeOverlay(); res(false); };
      $('#cy', m).onclick = () => { closeOverlay(); res(true); };
    });
  });
}

/* ---------------------------------------------------------------- charts */
// series: [{name, color, points:[{t,avg,max}], fmt}]
function lineChart(series, { height = 220, fmt = Rt, step = 60, band = true, yMax } = {}) {
  const H = height, P = { l: 66, r: 14, t: 12, b: 24 };
  const all = series.flatMap(s => s.points);
  if (!all.length) return `<div class="empty" style="padding:30px">—</div>`;
  const t0 = Math.min(...all.map(p => p.t)), t1 = Math.max(...all.map(p => p.t)) + step;
  const top = niceTop(yMax ?? Math.max(1e-9, ...all.map(p => band ? p.max : p.avg)));
  const id = 'c' + Math.random().toString(36).slice(2, 8);
  const draw = W => {
    const x = v => P.l + (v - t0) / Math.max(1, t1 - t0) * (W - P.l - P.r);
    const y = v => H - P.b - v / top * (H - P.t - P.b);
    const ticks = [0, .25, .5, .75, 1].map(f => f * top);
    let g = `<g class="grid">${ticks.map(v => `<line x1="${P.l}" x2="${W - P.r}" y1="${y(v)}" y2="${y(v)}"/>`).join('')}</g>`;
    g += ticks.map(v => `<text class="axis" x="${P.l - 8}" y="${y(v) + 4}" text-anchor="end">${esc(fmt(v))}</text>`).join('');
    const span = t1 - t0, nT = Math.max(2, Math.min(6, Math.floor(W / 130)));
    for (let i = 0; i <= nT; i++) {
      const tv = t0 + span * i / nT;
      const lab = span > 2 * 86400 ? new Date(tv * 1000).toLocaleDateString(loc(), { month: 'short', day: 'numeric' }) : timeStr(tv);
      g += `<text class="axis" x="${x(tv)}" y="${H - 6}" text-anchor="${i === 0 ? 'start' : i === nT ? 'end' : 'middle'}">${esc(lab)}</text>`;
    }
    for (const s of series) {
      for (const seg of splitGaps(s.points, step)) {
        if (band && seg.length > 1) {
          const up = seg.map(p => `${x(p.t + step / 2).toFixed(1)},${y(p.max).toFixed(1)}`).join(' ');
          const dn = seg.slice().reverse().map(p => `${x(p.t + step / 2).toFixed(1)},${y(p.avg).toFixed(1)}`).join(' ');
          g += `<polygon points="${up} ${dn}" fill="${s.color}" opacity=".14"/>`;
        }
        const d = seg.map((p, i) => `${i ? 'L' : 'M'}${x(p.t + step / 2).toFixed(1)},${y(p.avg).toFixed(1)}`).join('');
        g += seg.length > 1 ? `<path d="${d}" fill="none" stroke="${s.color}" stroke-width="2.2" stroke-linejoin="round"/>` : `<circle cx="${x(seg[0].t + step / 2)}" cy="${y(seg[0].avg)}" r="2.5" fill="${s.color}"/>`;
      }
    }
    CHARTS[id] = { series, x, t0, t1, step, fmt, W, P };
    return `<svg viewBox="0 0 ${W} ${H}" style="height:${H}px" role="img">${g}<line class="cursor" x1="0" x2="0" y1="${P.t}" y2="${H - P.b}" stroke="var(--mute)" stroke-dasharray="3 3" opacity="0"/></svg>`;
  };
  FIT[id] = draw;
  return `<div class="chart" id="${id}" data-fit="${id}">${draw(800)}</div>`;
}
/* Charts are drawn in real pixels so their text never stretches: each one is
   redrawn whenever its box changes width. */
const FIT = {};
function fitAll() {
  $$('[data-fit]').forEach(el => {
    const f = FIT[el.dataset.fit], w = Math.round(el.clientWidth);
    if (!f || w < 40 || el._w === w) return;
    el._w = w;
    const old = $('svg', el);
    const tmp = document.createElement('div');
    tmp.innerHTML = f(w);
    if (old) old.replaceWith(tmp.firstElementChild); else el.prepend(tmp.firstElementChild);
  });
  const live = new Set($$('[data-fit]').map(el => el.dataset.fit));
  for (const k of Object.keys(FIT)) if (!live.has(k)) { delete FIT[k]; delete CHARTS[k]; }
}
let fitQ = 0;
const fitSoon = () => { if (!fitQ) fitQ = requestAnimationFrame(() => { fitQ = 0; fitAll(); }); };
new MutationObserver(fitSoon).observe(document.documentElement, { childList: true, subtree: true });
addEventListener('resize', fitSoon);
function fitBox(cls, draw, w0 = 800) {
  const id = 'f' + Math.random().toString(36).slice(2, 8);
  FIT[id] = draw;
  return `<div class="${cls}" data-fit="${id}">${draw(w0)}</div>`;
}
const CHARTS = {};
function niceTop(v) {
  if (v <= 0) return 1;
  const e = Math.pow(10, Math.floor(Math.log10(v)));
  for (const m of [1, 1.2, 1.5, 2, 2.5, 3, 4, 5, 6, 8, 10]) if (m * e >= v) return m * e;
  return 10 * e;
}
function splitGaps(pts, step) {
  const out = [];
  let cur = [];
  for (const p of pts) {
    if (cur.length && p.t - cur[cur.length - 1].t > step * 2.5) { out.push(cur); cur = []; }
    cur.push(p);
  }
  if (cur.length) out.push(cur);
  return out;
}
function bindCharts(root) {
  $$('.chart', root).forEach(el => {
    const c = CHARTS[el.id];
    if (!c) return;
    let tip;
    el.onmousemove = e => {
      const c = CHARTS[el.id];
      if (!c) return;
      const svg = $('svg', el), cur = $('.cursor', el);
      tip = $('.tip', el);
      const r = svg.getBoundingClientRect();
      const vx = (e.clientX - r.left) / r.width * c.W;
      const tv = c.t0 + (vx - c.P.l) / (c.W - c.P.l - c.P.r) * (c.t1 - c.t0);
      if (tv < c.t0 || tv > c.t1) return;
      const rows = c.series.map(s => {
        let best = null;
        for (const p of s.points) if (!best || Math.abs(p.t - tv) < Math.abs(best.t - tv)) best = p;
        return best && Math.abs(best.t - tv) <= c.step * 1.5 ? [s, best] : null;
      }).filter(Boolean);
      if (!rows.length) return;
      const pt = rows[0][1].t;
      cur.setAttribute('x1', c.x(pt + c.step / 2)); cur.setAttribute('x2', c.x(pt + c.step / 2)); cur.setAttribute('opacity', '1');
      if (!tip) { tip = document.createElement('div'); tip.className = 'tip'; el.append(tip); }
      tip.innerHTML = `<b>${esc(c.t1 - c.t0 > 2 * 86400 ? dtStr(pt) : timeStr(pt))}</b>` + rows.map(([s, p]) =>
        `<div><span class="swatch" style="background:${s.color}"></span> ${esc(s.name)}: <span class="num">${esc(c.fmt(p.avg))}</span>${p.max > p.avg * 1.05 ? ` <span class="faint">(${t('peak')} <span class="num">${esc(c.fmt(p.max))}</span>)</span>` : ''}</div>`).join('');
      const x = e.clientX - el.getBoundingClientRect().left;
      tip.style.left = Math.min(Math.max(0, x + 14), el.clientWidth - tip.offsetWidth) + 'px';
      tip.style.top = '6px';
    };
    el.onmouseleave = () => { $('.tip', el)?.remove(); tip = null; $('.cursor', el)?.setAttribute('opacity', '0'); };
  });
}
function sparkline(points, color, h = 36) {
  if (!points?.length) return '';
  const W = 200, mx = Math.max(1e-9, ...points.map(p => p.avg)), t0 = points[0].t, t1 = points[points.length - 1].t || t0 + 1;
  const d = points.map((p, i) => `${i ? 'L' : 'M'}${((p.t - t0) / Math.max(1, t1 - t0) * W).toFixed(1)},${(h - 2 - p.avg / mx * (h - 6)).toFixed(1)}`).join('');
  return `<svg class="spark" viewBox="0 0 ${W} ${h}" preserveAspectRatio="none" aria-hidden="true"><path d="${d}" fill="none" stroke="${color}" stroke-width="1.6"/></svg>`;
}
function dailyBars(rx, tx) {
  const H = 150, P = { b: 22, t: 8 };
  const n = rx.length;
  const mx = niceTop(Math.max(1, ...rx.map((d, i) => d.bytes + tx[i].bytes)));
  const draw = W => {
    const bw = Math.max(2, Math.min(28, (W / n) * .66));
    const every = Math.max(1, Math.ceil(n / Math.max(2, Math.floor(W / 70))));
    let g = '';
    rx.forEach((d, i) => {
      const x = i * W / n + (W / n - bw) / 2;
      const hr = d.bytes / mx * (H - P.b - P.t), ht = tx[i].bytes / mx * (H - P.b - P.t);
      const tt = `<title>${d.day}: ↓ ${Bt(d.bytes)} ↑ ${Bt(tx[i].bytes)}</title>`;
      g += `<rect x="${x}" y="${H - P.b - hr}" width="${bw}" height="${hr}" rx="2" fill="var(--r0)">${tt}</rect>`;
      g += `<rect x="${x}" y="${H - P.b - hr - ht}" width="${bw}" height="${ht}" rx="2" fill="var(--r1)" opacity=".85">${tt}</rect>`;
      if (i % every === 0) g += `<text class="axis" x="${x + bw / 2}" y="${H - 6}" text-anchor="middle">${d.day.slice(5)}</text>`;
    });
    return `<svg viewBox="0 0 ${W} ${H}" style="height:${H}px">${g}</svg>`;
  };
  return fitBox('bars', draw) + `
  <div class="legend" style="margin-top:6px"><span><i class="swatch" style="background:var(--r0)"></i>${t('down')}</span><span><i class="swatch" style="background:var(--r1)"></i>${t('up')}</span><span class="faint">${t('max')}: <span class="num">${Bt(mx)}</span></span></div>`;
}
