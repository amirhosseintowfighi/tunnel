/* The tunnels of one exit, managed from here: list, add, replace, path test, history, automatic mode. */
Object.assign(I18N.fa, {
  tn_tab: 'تانل‌ها', tn_h: 'هر تغییر اول کنار تانل‌های فعلی امتحان می‌شود. اگر کار نکند یا ارتباط قطع شود، سرور خارج خودش به حالت قبل برمی‌گردد.',
  tn_load: 'در حال پرسیدن از سرور خارج…', tn_off1: 'سرور خارج هنوز اجازه‌ی تغییر از این پنل را نداده است. یک بار روی سرور خارج اجرا کنید:', tn_off2: 'فقط وقتی اجازه بدهید که هر دو سرور دست خودتان است. SSH لازم نیست و رمزی هم جایی ذخیره نمی‌شود.',
  tn_noask: 'از سرور خارج جوابی نیامد. فهرست زیر چیزی است که همین سرور می‌داند.', tn_retry: 'دوباره بپرس',
  tn_add: 'افزودن تانل', tn_replace: 'تعویض', tn_remove: 'حذف', tn_on: 'روشن', tn_offb: 'خاموش', tn_is_off: 'خاموش', tn_runs: 'روی سرور خارج فعال', tn_bad: 'روی سرور خارج اجرا نمی‌شود', tn_port: 'پورت', tn_same: 'پورت خودکار',
  tn_dir: 'چه کسی وصل می‌شود؟', tn_dir_f: 'این سرور به خارج وصل شود (معمول)', tn_dir_r: 'خارج به این سرور وصل شود (معکوس)', tn_dir_h: 'معکوس برای وقتی است که از ایران به سرور خارج راهی نیست ولی برعکسش باز است. سرعت و محدودیت‌ها فرقی نمی‌کند.', tn_port_r: 'پورت همین سرور. خالی = یک پورت آزاد. باید در فایروال همین سرور باز باشد و پورت مشتری‌ها نباشد.', tn_ip_r: 'اگر خالی بماند، همان آدرسی که سرور خارج می‌داند.', tn_sni_r: 'یک سایت واقعی HTTPS که از همین سرور باز می‌شود و به شما ربطی ندارد.', tn_rev_tag: 'معکوس',
  tn_via: 'روش عبور', tn_cdn: 'دامنه‌ی CDN (اختیاری)', tn_cdn_h: 'دامنه‌ای از خودتان که با پروکسی CDN به سرور خارج اشاره می‌کند. خالی = اتصال مستقیم. در CDN حالت SSL را Full بگذارید و WebSocket یا gRPC را روشن کنید. پورت هم باید از پورت‌های آن CDN باشد. CDN فقط داده‌ی رمزشده می‌بیند، ولی قوانین استفاده‌اش را بخوانید.', tn_sni_c: 'نام سایت در گواهی', tn_sni_ch: 'هر نام سایتی مثل www.example.com. گواهی را خود FastLane می‌سازد و فقط همان را می‌پذیرد.',
  tn_t_: 'معمول', tn_t_tcpmux: 'اتصال‌های TCP کمتر', tn_t_kcp: 'KCP روی UDP', tn_t_quic: 'QUIC روی UDP', tn_t_ws: 'WebSocket', tn_t_wss: 'WebSocket با TLS', tn_t_wsmux: 'WebSocket با اتصال‌های کمتر', tn_t_wssmux: 'WebSocket با TLS و اتصال‌های کمتر', 'tn_t_reality-xhttp': 'Reality با XHTTP', 'tn_t_reality-grpc': 'Reality با gRPC', tn_t_httpupgrade: 'HTTPUpgrade با TLS', tn_t_xhttp: 'XHTTP با TLS', tn_t_grpc: 'gRPC با TLS',
  tn_ti_tcpmux: 'برای جایی که تعداد زیاد اتصال جلب توجه می‌کند. با افت بسته کندتر می‌شود.', tn_ti_kcp: 'برای مسیری که بسته گم می‌کند. پهنای باند بیشتری مصرف می‌کند و فقط وقتی کار می‌کند که UDP باز باشد.', tn_ti_quic: 'در ایران بیشتر وقت‌ها بسته است. اول با آزمایش مسیر، UDP را امتحان کنید.', tn_ti_ws_frp: 'بدون TLS بیرونی، برای مسیری که HTTP ساده را رد می‌کند.', tn_ti_ws_backhaul: 'داخل رمزنگاری FastLane است و در مسیر شبیه WebSocket دیده نمی‌شود.', tn_ti_tls: 'مثل بازدید کروم از یک سایت دیده می‌شود. بیگانه‌ها یک سایت ساده می‌بینند.', tn_ti_cdn: 'مثل بازدید یک سایت دیده می‌شود و می‌تواند از CDN هم رد شود.',
  tn_wp: 'مسیر WebSocket (اختیاری)', tn_wp_h: 'مثلاً ‎/live/feed. خالی = یک مسیر تصادفی. بازدیدکنندهٔ دیگر در هر مسیری فقط یک nginx معمولی می‌بیند.', tn_hh: 'نام در سرآیند Host (اختیاری)', tn_hh_h: 'خالی = همان نام سایت.',
  tn_kind: 'نوع تانل', tn_port_h: 'خالی = خودکار. در فایروال سرور خارج هم باید باز باشد.', tn_sni: 'خود را شبیه این سایت نشان بده', tn_sni_h: 'یک سایت واقعی HTTPS که از ایران باز می‌شود و به شما ربطی ندارد.',
  tn_ip: 'IP عمومی این سرور (ورودی)', tn_ip6: 'IPv6 عمومی این سرور (ورودی)', tn_x6: 'IPv6 عمومی سرور خارج', tn_fe: 'آدرس مبدأ جعلی این سرور', tn_fx: 'آدرس مبدأ جعلی سرور خارج', tn_secs: 'مهلت امتحان (ثانیه)', tn_secs_h: 'اگر تا این مدت تأیید نشود، سرور خارج برمی‌گردد. ۲۰ تا ۳۰۰.',
  tn_cannot: 'روی این سرور خارج اجرا نمی‌شود', tn_try: 'امتحان کن', tn_rm_q: 'تانل {0} از هر دو سرور حذف شود؟ تا ۵ تغییر بعدی از تاریخچه قابل برگشت است.', tn_off_q: 'تانل {0} در هر دو سرور خاموش شود؟',
  tn_p_asking: 'پرسیدن از سرور خارج', tn_p_starting: 'بالا آوردن تانل جدید', tn_p_testing: 'تست سرعت و اتلاف', tn_p_confirming: 'تأیید روی سرور خارج', tn_p_done: 'انجام شد', tn_p_failed: 'نشد؛ همه چیز مثل قبل است', tn_p_undone: 'لغو شد؛ همه چیز مثل قبل است', tn_stop: 'لغو', tn_left: 'برگشت خودکار تا {0} ثانیه‌ی دیگر',
  tn_dif: 'فهرست تانل‌های سرور خارج با این سرور فرق دارد (احتمالاً آن‌جا عوض شده).', tn_sync: 'فهرست سرور خارج را بگیر', tn_pend: 'روی سرور خارج تغییری در حال امتحان است:',
  tn_hist: 'تاریخچه', tn_back: 'برگشت به قبل از این', tn_nohist: 'هنوز از این پنل تغییری داده نشده.', tn_back_q: 'فهرست تانل‌ها به قبل از «{0}» برگردد؟ اول امتحان می‌شود.', tn_was: 'قبل از آن:',
  tn_path: 'تست مسیر', tn_path_h: 'چند بسته بین دو سرور می‌رود و هر دو طرف می‌شمارند. نتیجه فقط درباره‌ی همین بسته‌هاست: ممکن است فیلترینگ با خود تانل جور دیگری رفتار کند.', tn_run: 'شروع تست', tn_rev: 'از خارج به ایران', tn_ports: 'پورت‌ها',
  tn_v_ok: 'می‌رسد', tn_v_lossy: 'با اتلاف', tn_v_small: 'فقط بسته‌ی کوچک', tn_v_cut: 'وصل می‌شود ولی داده قطع می‌شود', tn_v_noanswer: 'می‌رسد، جواب برنمی‌گردد', tn_v_blocked: 'نمی‌رسد', tn_v_closed: 'رد شد', tn_v_failed: 'این سرور نتوانست بفرستد', tn_v_used: 'پورت مشغول است', tn_v_err: 'خطا',
  tn_x_blocked: 'یا در مسیر بسته است یا فایروال سرور مقابل (ufw، پنل دیتاسنتر) آن را می‌بندد.', tn_x_noanswer: 'مسیر رفت باز است ولی برگشت بسته است.', tn_x_small: 'بسته‌های بزرگ گم می‌شوند؛ MTU مسیر کم است.', tn_x_cut: 'معمولاً نشانه‌ی فیلترینگ بعد از برقراری اتصال است.', tn_x_closed: 'به سرور رسید ولی فایروالش رد کرد.', tn_x_used: 'سرور خارج این پورت را به {0} داده است؛ وضعیت همان تانل را ببینید.',
  tn_auto: 'انتخاب خودکار تانل', tn_auto_h: 'اگر چند دقیقه هیچ تانلی خوب کار نکند، نوع بعدی این فهرست اول با تست مسیر سنجیده و بعد امتحان می‌شود. تانل‌هایی که خودتان ساخته‌اید هرگز حذف نمی‌شوند. تانل‌های پرریسک واردش نمی‌شوند.',
  tn_a_on: 'روشن باشد', tn_a_list: 'به ترتیب اولویت', tn_a_list_h: 'هر خط یک نوع، با پورت دلخواه بعد از دونقطه. مثلاً sayeh یا ssh:2222', tn_a_max: 'حداکثر تغییر در ساعت', tn_a_rest: 'فاصله‌ی دو تغییر (دقیقه)', tn_a_bad: 'صبر پیش از اقدام (دقیقه)',
  tn_n_ok: 'الان یک تانل خوب کار می‌کند.', tn_n_unreachable: 'سرور خارج در دسترس نیست؛ فقط صبر می‌کند تا یکی از تانل‌ها برگردد.', tn_n_watching: 'هیچ تانلی خوب نیست؛ کمی دیگر صبر می‌کند.', tn_n_resting: 'تازه تغییری داده؛ فعلاً صبر می‌کند.', tn_n_limit: 'به سقف تغییر در ساعت رسیده.', tn_n_exhausted: 'همه‌ی فهرست امتحان شد و کمکی نکرد؛ تا ۶ ساعت دوباره امتحان نمی‌شوند.', tn_n_path: 'مسیر نوع قبلی بسته بود؛ سراغ بعدی می‌رود.', tn_n_trying: 'در حال امتحان…',
  tn_e_manage: 'سرور خارج هنوز اجازه نداده است: sudo fastlane manage on', tn_e_old: 'نسخه‌ی FastLane سرور خارج قدیمی است؛ اول آن را به‌روز کنید.', tn_e_noway: 'الان هیچ تانل رمزنگاری‌شده‌ای به سرور خارج کار نمی‌کند و تغییر فقط از داخل آن ممکن است.', tn_e_up: 'تانل جدید بالا نیامد.', tn_e_last: 'دست‌کم یک تانل رمزنگاری‌شده باید بماند.', tn_e_port: 'این پورت را تانل دیگری دارد؛ پورت دیگری انتخاب کنید یا همان را تعویض کنید.', tn_e_changed: 'فهرست سرور خارج در این فاصله عوض شد؛ دوباره امتحان کنید.', tn_e_noip: 'سرور خارج آدرس عمومی این سرور را ندارد. هنگام افزودن تانلی مثل vxlan می‌توانید آن را وارد کنید.',
});
Object.assign(I18N.en, {
  tn_tab: 'Tunnels', tn_h: 'Each change is first tried next to the tunnels that run. If it does not work, or the connection is lost, the exit goes back by itself.',
  tn_load: 'Asking the exit…', tn_off1: 'The exit does not allow changes from this panel yet. Run this once on the exit:', tn_off2: 'Allow it only if both servers are yours. No SSH is needed and no password is stored.',
  tn_noask: 'The exit did not answer. This list is what this server knows.', tn_retry: 'Ask again',
  tn_add: 'Add a tunnel', tn_replace: 'Replace', tn_remove: 'Remove', tn_on: 'Turn on', tn_offb: 'Turn off', tn_is_off: 'Off', tn_runs: 'Runs on the exit', tn_bad: 'Does not run on the exit', tn_port: 'Port', tn_same: 'automatic port',
  tn_dir: 'Who connects?', tn_dir_f: 'This server connects to the exit (usual)', tn_dir_r: 'The exit connects to this server (reversed)', tn_dir_h: 'Reversed is for when the exit cannot be reached from Iran but the other way is open. Speed and limits stay the same.', tn_port_r: 'A port of this server. Empty = a free one. Open it in this server’s firewall; it cannot be a port of your customers.', tn_ip_r: 'Empty = the address the exit knows already.', tn_sni_r: 'A real HTTPS site that opens from this server and has nothing to do with you.', tn_rev_tag: 'reversed',
  tn_via: 'How it travels', tn_cdn: 'CDN domain (optional)', tn_cdn_h: 'A domain of yours that points at the exit through a CDN. Empty = a direct connection. In the CDN set SSL to Full and turn WebSocket or gRPC on. The port must be one that the CDN serves. The CDN sees only encrypted data, but read its terms of use.', tn_sni_c: 'Site name in the certificate', tn_sni_ch: 'Any site name like www.example.com. FastLane makes the certificate and accepts no other.',
  tn_t_: 'Usual', tn_t_tcpmux: 'Fewer TCP connections', tn_t_kcp: 'KCP over UDP', tn_t_quic: 'QUIC over UDP', tn_t_ws: 'WebSocket', tn_t_wss: 'WebSocket with TLS', tn_t_wsmux: 'WebSocket, fewer connections', tn_t_wssmux: 'WebSocket with TLS, fewer connections', 'tn_t_reality-xhttp': 'Reality with XHTTP', 'tn_t_reality-grpc': 'Reality with gRPC', tn_t_httpupgrade: 'HTTPUpgrade with TLS', tn_t_xhttp: 'XHTTP with TLS', tn_t_grpc: 'gRPC with TLS',
  tn_ti_tcpmux: 'For places where many connections attract attention. Slower when packets are lost.', tn_ti_kcp: 'For a path that loses packets. Uses more bandwidth, and works only where UDP is open.', tn_ti_quic: 'Often blocked in Iran. Try UDP with the path test first.', tn_ti_ws_frp: 'No TLS outside, for a path that lets plain HTTP through.', tn_ti_ws_backhaul: 'Runs inside the encryption of FastLane: on the way it does not look like WebSocket.', tn_ti_tls: 'Looks like Chrome visiting a site. Strangers get a plain web site.', tn_ti_cdn: 'Looks like a visit to a site, and can go through a CDN.',
  tn_wp: 'WebSocket path (optional)', tn_wp_h: 'For example /live/feed. Empty = a random one. Any other visitor sees an ordinary nginx on every path.', tn_hh: 'Name in the Host header (optional)', tn_hh_h: 'Empty = the same as the site.',
  tn_kind: 'Kind of tunnel', tn_port_h: 'Empty = automatic. The exit’s firewall has to let it in, too.', tn_sni: 'Look like this site', tn_sni_h: 'A real HTTPS site that opens in Iran and has nothing to do with you.',
  tn_ip: 'Public IP of this server (entry)', tn_ip6: 'Public IPv6 of this server (entry)', tn_x6: 'Public IPv6 of the exit', tn_fe: 'Forged source address of this server', tn_fx: 'Forged source address of the exit', tn_secs: 'Time for the trial (seconds)', tn_secs_h: 'Without a confirmation by then, the exit goes back. 20 to 300.',
  tn_cannot: 'Cannot run on this exit', tn_try: 'Try it', tn_rm_q: 'Remove the tunnel {0} from both servers? The history can bring it back for the next 5 changes.', tn_off_q: 'Turn the tunnel {0} off on both servers?',
  tn_p_asking: 'Asking the exit', tn_p_starting: 'Bringing up the new tunnel', tn_p_testing: 'Testing speed and loss', tn_p_confirming: 'Confirming on the exit', tn_p_done: 'Done', tn_p_failed: 'It did not work; everything is as before', tn_p_undone: 'Stopped; everything is as before', tn_stop: 'Stop', tn_left: 'Goes back by itself in {0} s',
  tn_dif: 'The exit’s tunnels differ from the ones used here (they were probably changed there).', tn_sync: 'Take over the exit’s list', tn_pend: 'A change is on trial on the exit:',
  tn_hist: 'History', tn_back: 'Back to before this', tn_nohist: 'Nothing has been changed from this panel yet.', tn_back_q: 'Bring back the tunnels from before “{0}”? It is tried first.', tn_was: 'Before it:',
  tn_path: 'Path test', tn_path_h: 'A few packets go between the servers and both sides count. The result is about these packets only: a filter may treat the real tunnel differently.', tn_run: 'Start the test', tn_rev: 'From abroad to Iran', tn_ports: 'Ports',
  tn_v_ok: 'Gets through', tn_v_lossy: 'With losses', tn_v_small: 'Small packets only', tn_v_cut: 'Connects, then the data stops', tn_v_noanswer: 'Arrives, no answer back', tn_v_blocked: 'Does not arrive', tn_v_closed: 'Refused', tn_v_failed: 'This server could not send', tn_v_used: 'Port in use', tn_v_err: 'Error',
  tn_x_blocked: 'Blocked on the way, or by the other server’s firewall (ufw, the provider’s panel).', tn_x_noanswer: 'The way there is open, the way back is not.', tn_x_small: 'Large packets get lost: the path has a small MTU.', tn_x_cut: 'Usually a filter that acts once the connection stands.', tn_x_closed: 'It reached the server, whose firewall refused it.', tn_x_used: 'The exit uses this port for {0}; look at that tunnel instead.',
  tn_auto: 'Automatic tunnels', tn_auto_h: 'If no tunnel works well for some minutes, the next kind in this list gets a path test and is then tried. Tunnels that you made are never removed. Risky kinds are left out.',
  tn_a_on: 'Turned on', tn_a_list: 'In this order', tn_a_list_h: 'One kind per line, with a port after a colon if you like. For example sayeh or ssh:2222', tn_a_max: 'Most changes in an hour', tn_a_rest: 'Minutes between two changes', tn_a_bad: 'Minutes to wait before acting',
  tn_n_ok: 'A tunnel works well now.', tn_n_unreachable: 'The exit cannot be reached; it only waits for a tunnel to come back.', tn_n_watching: 'No tunnel works well; it waits a little longer.', tn_n_resting: 'It just changed something and waits.', tn_n_limit: 'The limit of changes in an hour is reached.', tn_n_exhausted: 'Everything in the list was tried and did not help; it is not tried again for 6 hours.', tn_n_path: 'The path of the last kind was blocked; the next one follows.', tn_n_trying: 'Trying one…',
  tn_e_manage: 'The exit does not allow it yet: sudo fastlane manage on', tn_e_old: 'The exit runs an older FastLane; update it first.', tn_e_noway: 'No encrypted tunnel to the exit works now, and changes only go through one.', tn_e_up: 'The new tunnel did not come up.', tn_e_last: 'At least one encrypted tunnel has to stay.', tn_e_port: 'Another tunnel has this port; choose another one or replace that tunnel.', tn_e_changed: 'The exit’s list changed meanwhile; try again.', tn_e_noip: 'The exit does not know this server’s public address. You can enter it when you add a tunnel such as vxlan.',
});

const Tunnels = {
  st: {}, // by exit: { v: the exit's answer, at, busy, path: rows, testing }
  of(name) { return this.st[name] || (this.st[name] = {}); },
  running: v => v?.job && !['done', 'failed', 'undone'].includes(v.job.phase),
  /* errors that an administrator can do something about, in the panel's language */
  err(s) {
    const m = [[/manage on/, 'manage'], [/older FastLane/, 'old'], [/no encrypted tunnel/, 'noway'], [/did not come up/, 'up'], [/has to stay/, 'last'], [/at the same time/, 'port'], [/changed meanwhile/, 'changed'], [/public address of the entry/, 'noip']].find(([r]) => r.test(s));
    return (m ? `${esc(t('tn_e_' + m[1]))}<br>` : '') + `<span class="ltr faint" style="font-size:13.5px">${esc(s)}</span>`;
  },
  async load(name) {
    const st = this.of(name);
    if (st.busy) return;
    st.busy = true;
    try { st.v = await api(`exits/${encodeURIComponent(name)}/carriers`); } catch (e) { st.v = { error: e.message, carriers: [], auto: {} }; }
    st.busy = false; st.at = Date.now();
    this.draw(name);
    clearTimeout(st.timer);
    if (this.running(st.v)) st.timer = setTimeout(() => this.load(name), 1000);
    else if (st.was) { st.was = false; refresh(); }
    st.was = this.running(st.v);
  },
  /* what somebody types is not wiped, unless they asked for something new */
  draw(name, force) { if (S.drawer?.exit === name && S.drawer.tab === 'tun' && (force || !S.drawer.dirty)) S.drawer.update(); },

  view(e) {
    const st = this.of(e.name), v = st.v;
    if (!v) return `<section class="panel"><div class="body mute">${t('tn_load')}</div></section>`;
    const run = this.running(v), live = Object.fromEntries((e.carriers || []).map(c => [c.name, c]));
    const again = `<button class="btn sm" data-tn="load">${icon('restart')}${t('tn_retry')}</button>`;
    let h = '';
    if (v.error) h += `<section class="panel"><div class="body form"><p class="msg err" style="margin:0">${t('tn_noask')}<br>${this.err(v.error)}</p><div>${again}</div></div></section>`;
    else if (!v.on) return `<section class="panel"><div class="body form"><p style="margin:0">${t('tn_off1')}</p><code class="ltr" style="display:block">sudo fastlane manage on</code><p class="mute" style="margin:0">${t('tn_off2')}</p><div>${again}</div></div></section>`;
    if (v.job) h += this.job(v.job, run);
    if (v.differs && !run) h += `<section class="panel"><div class="body form"><p style="margin:0">${t('tn_dif')}</p><div><button class="btn pri" data-tn="sync">${t('tn_sync')}</button></div></div></section>`;
    if (v.pending && !run) h += `<section class="panel"><div class="body">${t('tn_pend')} <span class="ltr">${esc(v.pending)}</span></div></section>`;
    const can = v.on && !run;
    h += `<section class="panel"><header><h2>${t('tn_tab')}</h2><span class="sp"></span>${v.on ? `<button class="btn sm pri" data-tn="add" ${can ? '' : 'disabled'}>${icon('plus')}${t('tn_add')}</button>` : ''}</header>
      <div class="body form"><p class="mute" style="margin:0">${t('tn_h')}</p><div class="scroll"><table class="tbl stack"><tbody>${v.carriers.map(c => {
        const l = live[c.name], bad = !c.off && c.note;
        const tag = c.off ? `<span class="tag">${t('tn_is_off')}</span>` : bad ? `<span class="tag bad">${t('tn_bad')}</span>` : l?.up ? `<span class="tag ok">${l.name === e.active ? t('in_use') : t('open')}</span>` : v.error ? '' : `<span class="tag">${t('tn_runs')}</span>`;
        return `<tr><td><b class="ltr">${esc(c.name)}</b><div class="faint ltr" style="font-size:13.5px">${esc(c.proto)}${c.wire ? '/' + esc(c.wire) : ''}${c.port ? ' :' + c.port : ''}</div>${c.direction ? `<span class="tag">${t('tn_rev_tag')}</span>` : ''}${c.transport ? ` <span class="tag">${this.via(c.transport)}${c.cdn ? ' + CDN' : ''}</span>` : ''}${Ways.tag({ ...c, way: l?.way, way_note: l?.way_note })}</td><td>${tag}${bad ? `<div class="faint ltr" style="font-size:13.5px">${esc(c.note)}</div>` : ''}</td>
          <td class="end">${c.can_ride && !c.off ? `<button class="btn sm" data-tn="way" data-c="${esc(c.name)}" ${run ? 'disabled' : ''}>${t('wy_btn')}</button> ` : ''}${v.on ? `<button class="btn sm" data-tn="rep" data-c="${esc(c.name)}" ${can ? '' : 'disabled'}>${t('tn_replace')}</button> <button class="btn sm" data-tn="${c.off ? 'on' : 'off'}" data-c="${esc(c.name)}" ${can ? '' : 'disabled'}>${c.off ? t('tn_on') : t('tn_offb')}</button> <button class="btn sm danger" data-tn="rm" data-c="${esc(c.name)}" ${can ? '' : 'disabled'}>${t('tn_remove')}</button>` : ''}</td></tr>`;
      }).join('')}</tbody></table></div></div></section>`;
    if (!v.on) return h;
    h += this.pathView(st) + this.autoView(v);
    h += `<section class="panel"><header><h2>${t('tn_hist')}</h2></header><div class="body">${(v.history || []).length ? `<table class="tbl stack"><tbody>${v.history.map(x => `<tr><td><span class="ltr">${esc(x.what)}</span><div class="faint" style="font-size:13.5px">${esc(ago(x.at))}${GAP}<span class="ltr">${esc(x.by)}</span></div></td>
      <td class="faint" style="font-size:13.5px">${t('tn_was')} <span class="ltr">${(x.names || []).map(esc).join(', ')}</span></td><td class="end"><button class="btn sm" data-tn="back" data-id="${esc(x.id)}" data-w="${esc(x.what)}" ${can ? '' : 'disabled'}>${t('tn_back')}</button></td></tr>`).join('')}</tbody></table>` : `<span class="mute">${t('tn_nohist')}</span>`}</div></section>`;
    return h;
  },
  job(j, run) {
    const left = j.until ? Math.max(0, Math.round(j.until - Date.now() / 1000)) : 0;
    const steps = ['asking', 'starting', 'testing', 'confirming'], cur = steps.indexOf(j.phase);
    return `<section class="panel"><header><h2><span class="ltr">${esc(j.what)}</span></h2><span class="sp"></span>${run ? '' : `<span class="faint">${esc(ago(j.at))}</span>`}</header><div class="body form" role="status">${run ? `<ol class="dsteps">${steps.map((s, i) => `<li class="${i < cur ? 'done' : i === cur ? 'now' : ''}">${t('tn_p_' + s)}</li>`).join('')}</ol>
      <div style="display:flex;gap:10px;align-items:center">${left ? `<span class="mute">${t('tn_left', left)}</span>` : ''}<span class="sp" style="flex:1"></span>${j.phase !== 'confirming' ? `<button class="btn sm" data-tn="stop">${t('tn_stop')}</button>` : ''}</div>` :
      `<div><span class="tag ${j.phase === 'done' ? 'ok' : j.phase === 'failed' ? 'bad' : ''}">${t('tn_p_' + j.phase)}</span></div>${j.error ? `<div>${this.err(j.error)}</div>` : ''}`}</div></section>`;
  },

  kinds: [['tcp', 1], ['udp', 1], ['icmp', 0], ['gre', 0], ['ip41', 0], ['esp', 0]],
  pathView(st) {
    const p = st.pick || (st.pick = { kinds: ['tcp', 'udp', 'icmp'], ports: '443, 8443', rev: false });
    return `<section class="panel"><header><h2>${t('tn_path')}</h2></header><div class="body form"><p class="mute" style="margin:0">${t('tn_path_h')}</p>
      <div style="display:flex;gap:14px;flex-wrap:wrap">${this.kinds.map(([k]) => `<label style="display:flex;gap:6px;align-items:center"><input type="checkbox" data-pk="${k}" ${p.kinds.includes(k) ? 'checked' : ''}><span class="ltr">${{ ip41: '6in4 (41)', gre: 'GRE (47)', esp: 'ESP (50)' }[k] || k.toUpperCase()}</span></label>`).join('')}</div>
      <div class="row2"><div class="field"><label for="tnp">${t('tn_ports')}</label><input type="text" id="tnp" dir="ltr" value="${esc(p.ports)}"></div>
      <label style="display:flex;gap:6px;align-items:center"><input type="checkbox" id="tnr" ${p.rev ? 'checked' : ''}>${t('tn_rev')}</label></div>
      <div><button class="btn" data-tn="path" ${st.testing ? 'disabled' : ''}>${icon('gauge')}${t('tn_run')}</button></div>
      ${(st.path || []).length ? `<table class="tbl"><tbody>${st.path.map(r => `<tr><td class="ltr" style="text-align:start"><b>${esc(r.kind)}${r.port ? ' ' + r.port : ''}</b></td><td>${r.verdict ? `<span class="tag ${r.verdict === 'ok' ? 'ok' : ['lossy', 'small', 'used', 'err'].includes(r.verdict) ? 'warn' : 'bad'}">${t('tn_v_' + r.verdict)}</span>` : '…'}
        ${r.error ? `<div>${this.err(r.error)}</div>` : I18N.en['tn_x_' + r.verdict] ? `<div class="faint" style="font-size:13.5px">${esc(t('tn_x_' + r.verdict, r.used || ''))}</div>` : ''}</td><td class="num">${r.result?.rtt_ms ? fmtN(r.result.rtt_ms, 1) + ' ms' : ''}</td></tr>`).join('')}</tbody></table>` : ''}</div></section>`;
  },
  async runPath(name) {
    const st = this.of(name), p = st.pick, ports = (p.ports.match(/\d+/g) || []).map(Number).filter(x => x > 0 && x < 65536).slice(0, 6);
    st.path = this.kinds.flatMap(([k, has]) => !p.kinds.includes(k) ? [] : has ? ports.map(port => ({ kind: k, port })) : [{ kind: k, port: 0 }]);
    st.testing = true; this.draw(name, true);
    for (const r of st.path) {
      try { Object.assign(r, await post(`exits/${encodeURIComponent(name)}/carriers/path`, { kind: r.kind, port: r.port, reverse: p.rev })); } catch (e) { r.verdict = 'err'; r.error = e.message; }
      this.draw(name);
    }
    st.testing = false; this.draw(name);
  },

  autoView(v) {
    const a = v.auto;
    return `<section class="panel"><header><h2>${t('tn_auto')}</h2><span class="sp"></span><span class="tag ${a.on ? 'ok' : ''}">${a.on ? t('tn_a_on') : t('off')}</span></header><div class="body form"><p class="mute" style="margin:0">${t('tn_auto_h')}</p>
      ${a.on && v.auto_note ? `<p style="margin:0">${t('tn_n_' + v.auto_note)}</p>` : ''}
      <label style="display:flex;gap:6px;align-items:center"><input type="checkbox" id="tao" ${a.on ? 'checked' : ''}>${t('tn_a_on')}</label>
      <div class="field"><label for="tal">${t('tn_a_list')}</label><textarea id="tal" dir="ltr" rows="4" placeholder="sayeh&#10;web-tls:8443&#10;ssh:2222">${esc((a.list || []).join('\n'))}</textarea><span class="hint">${t('tn_a_list_h')}</span></div>
      <div class="field"><label for="tas">${t('tn_sni')}</label><input type="text" id="tas" dir="ltr" value="${esc(a.sni || '')}" placeholder="www.example.com"></div>
      <div class="row2"><div class="field"><label for="tam">${t('tn_a_max')}</label><input type="number" id="tam" min="1" max="6" value="${a.max_hour}" dir="ltr"></div><div class="field"><label for="tar">${t('tn_a_rest')}</label><input type="number" id="tar" min="5" max="240" value="${a.rest_min}" dir="ltr"></div></div>
      <div class="field"><label for="tab">${t('tn_a_bad')}</label><input type="number" id="tab" min="2" max="60" value="${a.bad_min}" dir="ltr"></div>
      <div><button class="btn pri" data-tn="auto">${t('save')}</button></div></div></section>`;
  },

  bind(c, name) {
    const st = this.of(name), enc = encodeURIComponent(name);
    if (!st.busy && (!st.at || Date.now() - st.at > 30000)) this.load(name);
    const change = async body => { if (S.drawer) S.drawer.dirty = false; try { await post(`exits/${enc}/carriers`, { ...body, version: st.v.version }); } catch (e) { toast(e.message, true); } this.load(name); };
    const again = fn => async (...x) => { const ok = await fn(...x); exitDrawer(name, 'tun'); if (ok) change(ok); };
    $$('[data-pk]', c).forEach(b => b.onchange = () => { st.pick.kinds = $$('[data-pk]', c).filter(x => x.checked).map(x => x.dataset.pk); });
    if ($('#tnp', c)) { $('#tnp', c).oninput = e => { st.pick.ports = e.target.value; }; $('#tnr', c).onchange = e => { st.pick.rev = e.target.checked; }; }
    const on = {
      load: () => { st.v = null; this.draw(name, true); this.load(name); },
      add: () => this.form(name, st.v, null, change),
      way: b => Ways.form(name, st.v, b.dataset.c),
      rep: b => this.form(name, st.v, b.dataset.c, change),
      on: b => change({ kind: 'on', name: b.dataset.c }),
      off: again(async b => (await confirmBox(t('tn_off_q', b.dataset.c), t('tn_offb'), true)) && { kind: 'off', name: b.dataset.c }),
      rm: again(async b => (await confirmBox(t('tn_rm_q', b.dataset.c), t('tn_remove'), true)) && { kind: 'remove', name: b.dataset.c }),
      back: again(async b => (await confirmBox(t('tn_back_q', b.dataset.w), t('tn_try'))) && { kind: 'back', back: b.dataset.id }),
      stop: () => act(() => post(`exits/${enc}/carriers/stop`)),
      sync: async () => { await act(() => post(`exits/${enc}/carriers/sync`), t('saved')); this.load(name); },
      path: () => this.runPath(name),
      auto: async () => {
        await act(() => post(`exits/${enc}/carriers/auto`, { on: $('#tao', c).checked, list: $('#tal', c).value.split(/[\s,،]+/).filter(Boolean), sni: $('#tas', c).value, max_hour: +$('#tam', c).value, rest_min: +$('#tar', c).value, bad_min: +$('#tab', c).value }), t('saved'));
        this.load(name);
      },
    };
    $$('[data-tn]', c).forEach(b => b.onclick = () => on[b.dataset.tn](b));
  },

  via: x => I18N.en['tn_t_' + x] ? t('tn_t_' + x) : esc(x),
  viaHint(k, x) {
    const id = x.cdn ? 'cdn' : x.name.startsWith('wss') ? 'tls' : x.name.startsWith('ws') ? 'ws_' + k.name : x.name;
    return I18N.en['tn_ti_' + id] ? t('tn_ti_' + id) : '';
  },
  /* the dialog for a new tunnel, or for one in the place of old */
  async form(name, v, old, change) {
    let risks = {};
    try { risks = await api('risks'); } catch { /* without the text nothing risky can be accepted */ }
    const field = (id, label, hint, val = '', type = 'text') => `<div class="field"><label for="${id}">${label}</label><input type="${type}" id="${id}" dir="ltr" value="${esc(val)}">${hint ? `<span class="hint">${hint}</span>` : ''}</div>`;
    modal(`<h2>${old ? `${t('tn_replace')}: <span class="ltr">${esc(old)}</span>` : t('tn_add')}</h2><div class="form">
      <div class="field"><label for="tk">${t('tn_kind')}</label><select id="tk" dir="ltr">${v.kinds.map(k => `<option value="${esc(k.name)}" ${k.why ? 'disabled' : ''}>${esc(k.name)}${k.risk ? ' ⚠' : ''}${k.why ? ' — ' + t('tn_cannot') : ''}</option>`).join('')}</select></div>
      <div id="tx" class="form"></div>${field('ts', t('tn_secs'), t('tn_secs_h'), '45', 'number')}<p class="msg err" id="te" hidden></p></div>
      <div class="foot"><button class="btn" id="tc">${t('cancel')}</button><button class="btn pri" id="ty">${t('tn_try')}</button></div>`, m => {
      const kind = () => v.kinds.find(k => k.name === $('#tk', m).value), val = id => $(id, m)?.value.trim() || undefined;
      const upd = () => {
        const k = kind(), rev = !!k.reverse && val('#td') === 'reverse', sni = val('#tsn') || '', cdn = val('#tcd') || '', pth = val('#tpa') || '', hh = val('#thh') || '';
        const vias = (k.via || []).filter(x => !(rev && x.udp)), x = vias.find(x => x.name === val('#tt')) || vias[0], cert = k.has_path || x && x.name && !x.name.startsWith('reality') && x.needs_sni;
        const site = x ? x.needs_sni : k.needs_sni, thru = !!x?.cdn && !rev;
        $('#tx', m).innerHTML = (k.reverse ? `<div class="field"><label for="td">${t('tn_dir')}</label><select id="td"><option value="">${t('tn_dir_f')}</option><option value="reverse" ${rev ? 'selected' : ''}>${t('tn_dir_r')}</option></select><span class="hint">${t('tn_dir_h')}</span></div>` : '') +
          (x ? `<div class="field"><label for="tt">${t('tn_via')}</label><select id="tt">${vias.map(y => `<option value="${esc(y.name)}" ${y === x ? 'selected' : ''}>${this.via(y.name)}</option>`).join('')}</select>${this.viaHint(k, x) ? `<span class="hint">${this.viaHint(k, x)}</span>` : ''}</div>` : '') +
          (k.port ? field('tp', t('tn_port'), t(rev ? 'tn_port_r' : 'tn_port_h'), '', 'number') : '') + (thru ? field('tcd', t('tn_cdn'), t('tn_cdn_h'), cdn) : '') + (site ? field('tsn', t(cert ? 'tn_sni_c' : 'tn_sni'), t(cert ? 'tn_sni_ch' : rev ? 'tn_sni_r' : 'tn_sni_h'), sni) : '') + (k.has_path ? field('tpa', t('tn_wp'), t('tn_wp_h'), pth) + field('thh', t('tn_hh'), t('tn_hh_h'), hh) : '') +
          (rev ? field('tip', t('tn_ip'), v.entry_ip ? t('tn_ip_r') : '') : k.needs_ip && !v.entry_ip ? field('tip', t('tn_ip')) : '') + (k.needs_v6 ? (v.entry_ip6 ? '' : field('ti6', t('tn_ip6'))) + field('tx6', t('tn_x6')) : '') + (k.needs_fake ? field('tfe', t('tn_fe')) + field('tfx', t('tn_fx')) : '') +
          (k.link ? `<p class="mute" style="margin:0">${esc(risks.link?.[LANG] || risks.link?.en || '')}</p>` : '') +
          (k.risk ? `<p style="margin:0">${esc(risks[k.risk]?.[LANG] || risks[k.risk]?.en || '')}</p><label style="display:flex;gap:8px;align-items:center"><input type="checkbox" id="tra"> <span>${t('risk_accept')}</span></label>` : '');
        if (k.reverse) $('#td', m).onchange = upd;
        if (x) $('#tt', m).onchange = upd;
        $('#ty', m).disabled = !!k.risk;
        if (k.risk) $('#tra', m).onchange = e => { $('#ty', m).disabled = !e.target.checked || !risks[k.risk]; };
      };
      $('#tk', m).onchange = upd; upd();
      $('#tc', m).onclick = () => { closeOverlay(); exitDrawer(name, 'tun'); };
      $('#ty', m).onclick = () => {
        const k = kind();
        if ($('#tsn', m) && !val('#tsn') && !val('#tcd')) { $('#tsn', m).focus(); return; }
        if (val('#td') && !v.entry_ip && !val('#tip')) { $('#tip', m).focus(); return; }
        const n = { template: k.name, direction: val('#td'), transport: val('#tt'), cdn: val('#tcd')?.toLowerCase(), port: +val('#tp') || 0, sni: val('#tsn')?.toLowerCase(), path: val('#tpa'), http_host: val('#thh')?.toLowerCase(), entry_ip: val('#tip'), entry_ip6: val('#ti6'), exit_v6: val('#tx6'), spoof_entry: val('#tfe'), spoof_exit: val('#tfx'), accept: k.risk || undefined };
        const secs = +val('#ts') || 0;
        closeOverlay(); exitDrawer(name, 'tun');
        change({ kind: old ? 'replace' : 'add', name: old || undefined, new: n, secs });
      };
    });
  },
};
