/* DNS failover: the names that are kept on healthy servers, and where they are changed. */
Object.assign(I18N.fa, {
  dns: 'DNS', dns_sub: 'دامنه‌ای که کاربران با آن وصل می‌شوند همیشه روی سروری می‌ماند که کار می‌کند.',
  dn_none: 'هنوز رکوردی نیست', dn_none_h: 'اگر چند سرور ورودی دارید، آدرس‌هایشان را به ترتیب اولویت بدهید. وقتی یکی قطع شود، رکورد DNS به بعدی می‌رود و کاربر چیزی را عوض نمی‌کند.',
  dn_first: 'اول بگویید DNS دامنه کجاست', dn_addp: 'افزودن ارائه‌دهنده', dn_addr: 'افزودن رکورد', dn_recs: 'رکوردها', dn_provs: 'ارائه‌دهنده‌ها', dn_hist: 'تاریخچه', dn_nohist: 'هنوز چیزی عوض نشده است.',
  dn_now: 'الان روی', dn_unknown: 'هنوز معلوم نیست', dn_up: 'سالم', dn_dn: 'قطع', dn_wait: 'در حال بررسی', dn_held: 'انتخاب دستی', dn_here: 'فعال', dn_move: 'ببر اینجا', dn_release: 'لغو انتخاب دستی', dn_last: 'آخرین تغییر {0}', dn_off: 'خاموش', dn_from: 'فقط به درخواست {0} عوض می‌شود',
  dn_retry: 'تلاش بعدی {0}', dn_waiting: 'باید به {0} برود', dn_person: 'این رکورد را خودتان روی {0} بگذارید، بعد تأیید کنید.', dn_did: 'انجام دادم', dn_err: 'خطا', dn_via: 'از داخل تانل {0}',
  dn_k_cloudflare: 'Cloudflare', dn_k_arvancloud: 'ابر آروان', dn_k_webhook: 'وب‌هوک امضاشده', dn_k_manual: 'دستی',
  dn_kh_cloudflare: 'در داشبورد Cloudflare یک توکن API با دسترسی Zone.DNS:Edit فقط برای همین دامنه بسازید. کلید سراسری حساب را ندهید.', dn_kh_arvancloud: 'در پنل آروان یک کاربر ماشین بسازید که فقط به DNS همین دامنه دسترسی دارد و کلید API آن را اینجا بگذارید.',
  dn_kh_webhook: 'یک پیام JSON امضاشده به این آدرس فرستاده می‌شود و گیرنده خودش رکورد را عوض می‌کند. گیرنده می‌تواند برنامه‌ی خودتان باشد یا پنل FastLane دیگری که با حساب خودش کار را انجام می‌دهد.', dn_kh_manual: 'پنل و هشدارها می‌گویند رکورد باید روی چه آدرسی برود و شما آن را عوض می‌کنید.',
  dn_kind: 'نوع', dn_pname: 'نام', dn_token: 'توکن API', dn_key: 'کلید امضا (هر دو طرف یکی)', dn_keep: 'خالی = همان قبلی', dn_new_key: 'ساخت کلید', dn_url: 'آدرس گیرنده', dn_url_h: 'برای پنل FastLane: آدرس کامل آن پنل با مسیر مخفی و در آخر /hook/dns',
  dn_direct: 'فقط مستقیم، نه از داخل تانل', dn_direct_h: 'اگر اینترنت این سرور به API نرسد، درخواست از داخل تانل و از طریق سرور خارج می‌رود. رمزنگاری TLS تا خود ارائه‌دهنده است و سرور خارج توکن را نمی‌بیند.',
  dn_test: 'آزمایش', dn_test_zone: 'دامنه برای آزمایش', dn_test_ok: 'کار می‌کند', dn_pin: 'گواهی این پنل را هیچ مرجع عمومی امضا نکرده است. اثر انگشت آن را با آنچه در تنظیمات آن پنل نوشته مقایسه کنید:', dn_pin_ok: 'همین است، بپذیر',
  dn_askers: 'سرورهایی که اجازه‌ی درخواست دارند', dn_askers_h: 'اگر سرور دیگری به ارائه‌دهنده دسترسی نداشته باشد، می‌تواند با یک پیام امضاشده از این سرور بخواهد رکورد را عوض کند. این سرور با حساب خودش و فقط به آدرس‌هایی که همین‌جا نوشته شده این کار را می‌کند. توکنی جابه‌جا نمی‌شود.', dn_adda: 'افزودن سرور', dn_aname: 'نام سرور', dn_akey: 'این کلید و آدرس را در آن سرور، در یک ارائه‌دهنده از نوع وب‌هوک بگذارید. کلید دیگر نشان داده نمی‌شود.',
  dn_name: 'نام کامل رکورد', dn_zone: 'دامنه (زون)', dn_prov: 'کجا عوض شود', dn_targets: 'آدرس سرورها، به ترتیب اولویت', dn_targets_h: 'هر خط یک آدرس. آدرس‌های IPv6 رکورد AAAA می‌سازند.', dn_targets_w: 'در حالت «همه‌ی سرورهای سالم» روی آروان می‌توانید بعد از آدرس یک وزن بنویسید: 192.0.2.10 5',
  dn_mode: 'رکورد روی چه باشد؟', dn_mode_: 'یک سرور: اولین سالم', dn_mode_spread: 'همه‌ی سرورهای سالم با هم', dn_fb: 'وقتی سرور بهتر برگشت', dn_fb_: 'بماند تا خودم جابه‌جا کنم (کاربر دوباره قطع نمی‌شود)', dn_fb_auto: 'خودکار برگردد', dn_after: 'بعد از چند دقیقه سالم بودن',
  dn_check: 'بررسی سلامت', dn_c_tcp: 'اتصال TCP', dn_c_http: 'صفحه‌ی HTTP', dn_c_https: 'صفحه‌ی HTTPS با گواهی معتبر', dn_c_icmp: 'پینگ', dn_c_tunnel: 'تانل سالم دارد (سرورهای صفحه‌ی «سرورها»)', dn_port: 'پورت', dn_path: 'مسیر', dn_chost: 'نام میزبان', dn_every: 'هر چند ثانیه', dn_bad: 'چند شکست = قطع', dn_good: 'چند موفق = سالم',
  dn_more: 'تنظیمات بیشتر', dn_ttl: 'TTL (ثانیه)', dn_proxied: 'از CDN ارائه‌دهنده رد شود', dn_backup: 'راه دوم، اگر ارائه‌دهنده در دسترس نبود', dn_nobackup: 'ندارد', dn_asker: 'چه کسی تصمیم بگیرد؟', dn_me: 'همین سرور', dn_on: 'روشن', dn_delr: 'رکورد از اینجا برداشته شود؟ خود رکورد در DNS دست نمی‌خورد.', dn_delp: 'این ارائه‌دهنده حذف شود؟',
  dn_w_health: 'سلامت', 'dn_w_moved back': 'برگشت خودکار', 'dn_w_by hand': 'دستی', 'dn_w_the first time': 'بار اول', 'dn_w_changed elsewhere': 'جای دیگری عوض شده', 'dn_w_asked by': 'به درخواست',
});
Object.assign(I18N.en, {
  dns: 'DNS', dns_sub: 'The name that users connect to always stays on a server that works.',
  dn_none: 'No record yet', dn_none_h: 'If you have several entry servers, list their addresses with the most wanted one first. When one goes down, the DNS record moves to the next and users change nothing.',
  dn_first: 'First say where the DNS of the domain is', dn_addp: 'Add a provider', dn_addr: 'Add a record', dn_recs: 'Records', dn_provs: 'Providers', dn_hist: 'History', dn_nohist: 'Nothing has changed yet.',
  dn_now: 'Now at', dn_unknown: 'not known yet', dn_up: 'healthy', dn_dn: 'down', dn_wait: 'checking', dn_held: 'chosen by hand', dn_here: 'in use', dn_move: 'Move here', dn_release: 'Undo the choice', dn_last: 'last change {0}', dn_off: 'off', dn_from: 'changes only when {0} asks',
  dn_retry: 'next try {0}', dn_waiting: 'should move to {0}', dn_person: 'Set this record to {0} yourself, then confirm.', dn_did: 'I did it', dn_err: 'Error', dn_via: 'through the tunnel of {0}',
  dn_k_cloudflare: 'Cloudflare', dn_k_arvancloud: 'ArvanCloud', dn_k_webhook: 'Signed webhook', dn_k_manual: 'By hand',
  dn_kh_cloudflare: 'Create an API token with Zone.DNS:Edit for this domain only. Never give the global key of the account.', dn_kh_arvancloud: 'Create a machine user that may change the DNS of this domain only, and put its API key here.',
  dn_kh_webhook: 'A signed JSON message is sent to this address, and the receiver changes the record. That can be a program of your own, or another FastLane panel that does it with its own account.', dn_kh_manual: 'The panel and the alerts say where the record has to point, and you change it.',
  dn_kind: 'Kind', dn_pname: 'Name', dn_token: 'API token', dn_key: 'Signing key (the same on both sides)', dn_keep: 'empty = as it is', dn_new_key: 'Make a key', dn_url: 'Address of the receiver', dn_url_h: 'For a FastLane panel: its full address with the secret path, and /hook/dns at the end',
  dn_direct: 'Straight only, never through a tunnel', dn_direct_h: 'If this server’s internet does not reach the API, requests go through the tunnel and the exit. TLS reaches to the provider itself, so the exit does not see the token.',
  dn_test: 'Test', dn_test_zone: 'Domain to test with', dn_test_ok: 'It works', dn_pin: 'No public authority signed the certificate of this panel. Compare its fingerprint with the one in the settings of that panel:', dn_pin_ok: 'It is the same, accept it',
  dn_askers: 'Servers that may ask', dn_askers_h: 'When another server cannot reach the provider, it can ask this one with a signed message to change a record. This server does it with its own account, and only to addresses that are listed here. No token travels.', dn_adda: 'Add a server', dn_aname: 'Name of the server', dn_akey: 'Put this key and address into a provider of the kind webhook on that server. The key is not shown again.',
  dn_name: 'Full name of the record', dn_zone: 'Domain (zone)', dn_prov: 'Where to change it', dn_targets: 'Addresses of the servers, the most wanted first', dn_targets_h: 'One address on each line. IPv6 addresses make an AAAA record.', dn_targets_w: 'With “all healthy servers” at ArvanCloud a weight may follow the address: 192.0.2.10 5',
  dn_mode: 'What should the record hold?', dn_mode_: 'One server: the first healthy one', dn_mode_spread: 'All healthy servers together', dn_fb: 'When a better server comes back', dn_fb_: 'Stay until I move it (users are not cut off twice)', dn_fb_auto: 'Move back by itself', dn_after: 'After how many healthy minutes',
  dn_check: 'Health check', dn_c_tcp: 'TCP connection', dn_c_http: 'HTTP page', dn_c_https: 'HTTPS page with a valid certificate', dn_c_icmp: 'Ping', dn_c_tunnel: 'Has a tunnel that works (servers of the page “Servers”)', dn_port: 'Port', dn_path: 'Path', dn_chost: 'Host name', dn_every: 'Every … seconds', dn_bad: 'Failures until down', dn_good: 'Successes until healthy',
  dn_more: 'More settings', dn_ttl: 'TTL (seconds)', dn_proxied: 'Through the CDN of the provider', dn_backup: 'Second way, when the provider cannot be reached', dn_nobackup: 'none', dn_asker: 'Who decides?', dn_me: 'This server', dn_on: 'On', dn_delr: 'Take this record off the list? The record itself stays as it is in the DNS.', dn_delp: 'Remove this provider?',
  dn_w_health: 'health', 'dn_w_moved back': 'moved back', 'dn_w_by hand': 'by hand', 'dn_w_the first time': 'the first time', 'dn_w_changed elsewhere': 'changed elsewhere', 'dn_w_asked by': 'asked by',
});

const DNS = {
  d: null, err: '', at: 0,
  enter() { DNS.load(); },
  async load() {
    DNS.at = Date.now();
    try { DNS.d = await api('dns'); DNS.err = ''; } catch (e) { DNS.err = e.message; }
    if (S.page === 'dns') paint();
  },
  unix: s => Date.parse(s) / 1000,
  why(w) {
    const a = w.startsWith('asked by ') ? 'asked by' : w;
    return I18N.en['dn_w_' + a] ? t('dn_w_' + a) + (a === w ? '' : ` <span class="ltr">${esc(w.slice(9))}</span>`) : esc(w);
  },
  ips: l => l.map(x => `<span class="ltr">${esc(x)}</span>`).join(LANG === 'fa' ? '، ' : ', '),

  html() {
    if (Date.now() - DNS.at > 4000) DNS.load();
    const d = DNS.d, adm = (S.ov?.role || 'admin') === 'admin';
    let h = head(t('dns'), t('dns_sub'), adm && d?.plan.providers.length ? `<button class="btn pri" data-dn="rec">${icon('plus')}${t('dn_addr')}</button>` : '');
    if (!d) return h + `<div class="panel empty">${DNS.err ? esc(DNS.err) : t('loading')}</div>`;
    const P = d.plan;
    if (!P.providers.length && !P.askers.length) return h + `<div class="panel empty">${art('servers')}<h3>${t('dn_none')}</h3><div>${t('dn_none_h')}</div>${adm ? `<button class="btn pri" data-dn="prov">${icon('plus')}${t('dn_first')}</button>` : ''}</div>`;
    h += P.records.length ? `<div class="dnrecs">${P.records.map((r, i) => DNS.record(r, i, d, adm)).join('')}</div>` : `<div class="panel empty"><h3>${t('dn_none')}</h3><div>${t('dn_none_h')}</div></div>`;
    h += `<div class="split" style="margin-top:20px"><section class="panel"><header><h2>${t('dn_hist')}</h2></header><div class="body">${d.history.length ? `<ul class="timeline">${d.history.slice(0, 30).map(c =>
      `<li>${signal(!c.err, c.err ? 'bad' : 'ok')}<span><span class="ltr">${esc(c.name)}</span> <span class="faint">${esc(c.type)}</span><br>${c.from?.length ? DNS.ips(c.from) + (LANG === 'fa' ? ' ← ' : ' → ') : ''}<b>${DNS.ips(c.to)}</b><small>${DNS.why(c.why)}${c.by ? GAP + esc(c.by) : ''}${c.err ? `<br><span dir="ltr">${esc(c.err)}</span>` : ''}</small></span><time>${dtStr(DNS.unix(c.at))}</time></li>`).join('')}</ul>` : `<p class="mute" style="margin:0">${t('dn_nohist')}</p>`}</div></section>
      <div class="dnside"><section class="panel"><header><h2>${t('dn_provs')}</h2><span class="sp"></span>${adm ? `<button class="btn sm" data-dn="prov">${icon('plus')}${t('dn_addp')}</button>` : ''}</header><div class="body"><ul class="dnlist">${P.providers.map((p, i) =>
        `<li><span><b class="ltr">${esc(p.name)}</b> <span class="faint">${t('dn_k_' + p.kind)}</span>${p.url ? `<small class="ltr">${esc(p.url)}</small>` : ''}</span>${adm ? `<span class="acts"><button class="btn sm ghost" data-dn="prov" data-i="${i}" aria-label="${t('edit')} ${esc(p.name)}">${icon('edit')}</button><button class="btn sm ghost danger" data-dn="delp" data-i="${i}" aria-label="${t('remove')} ${esc(p.name)}">${icon('trash')}</button></span>` : ''}</li>`).join('')}</ul>${d.way ? `<p class="hint">${t('dn_via', `<span class="ltr">${esc(d.way)}</span>`)}</p>` : ''}</div></section>
      ${adm ? `<section class="panel"><header><h2>${t('dn_askers')}</h2><span class="sp"></span><button class="btn sm" data-dn="ask">${icon('plus')}${t('dn_adda')}</button></header><div class="body"><p class="hint" style="margin-top:0">${t('dn_askers_h')}</p><ul class="dnlist">${P.askers.map((a, i) => `<li><b class="ltr">${esc(a)}</b><span class="acts"><button class="btn sm ghost danger" data-dn="dela" data-i="${i}" aria-label="${t('remove')} ${esc(a)}">${icon('trash')}</button></span></li>`).join('')}</ul></div></section>` : ''}</div></div>`;
    return h;
  },

  record(r, i, d, adm) {
    const key = r.name + '@' + r.provider, st = d.state.filter(s => s.key === key);
    const one = s => {
      const at = k => `data-k="${esc(key)}" data-t="${s.type}"${k ? ` data-ip="${esc(k)}"` : ''}`;
      const row = x => {
        const here = s.holds.includes(x.ip), w = r.targets.find(y => y.ip === x.ip)?.weight;
        return `<tr><td>${signal(x.up, !x.known ? 'none' : x.up ? 'ok' : 'bad')}</td><td class="ltr">${esc(x.ip)}${w > 1 ? ` <span class="faint">× ${w}</span>` : ''}</td><td class="mute">${t(!x.known ? 'dn_wait' : x.up ? 'dn_up' : 'dn_dn')}${x.known ? ` <span class="faint">${ago(DNS.unix(x.since))}</span>` : ''}</td>
          <td class="end">${s.hold === x.ip ? `<span class="tag warn">${t('dn_held')}</span>` : here ? `<span class="tag ok">${t('dn_here')}</span>` : adm && !r.mode && !r.asker && !r.off && x.up ? `<button class="btn sm" data-dn="move" ${at(x.ip)}>${t('dn_move')}</button>` : ''}</td></tr>`;
      };
      return `<div class="dnset"><div class="dnnow"><span class="faint">${s.type}</span><span class="faint">${t('dn_now')}</span><b>${s.holds.length ? DNS.ips(s.holds) : t('dn_unknown')}</b>${s.changes ? `<span class="faint">${t('dn_last', ago(DNS.unix(s.changed)))}</span>` : ''}${s.hold && adm ? `<button class="btn sm ghost" data-dn="move" ${at('')}>${t('dn_release')}</button>` : ''}</div>
        ${s.person.length ? `<p class="msg err">${t('dn_person', DNS.ips(s.person))} ${adm ? `<button class="btn sm pri" data-dn="done" ${at('')}>${t('dn_did')}</button>` : ''}</p>` : s.waiting.length ? `<p class="msg err">${t('dn_waiting', DNS.ips(s.waiting))}</p>` : ''}
        ${s.last_error ? `<p class="msg err"><span dir="ltr" class="found">${esc(s.last_error)}</span>${s.retry ? ` <span class="faint">${t('dn_retry', timeStr(DNS.unix(s.retry)))}</span>` : ''}</p>` : ''}${s.note ? `<p class="hint"><span dir="ltr">${esc(s.note)}</span></p>` : ''}
        ${r.asker ? '' : `<div class="scroll"><table class="tbl"><tbody>${s.targets.map(row).join('')}</tbody></table></div>`}</div>`;
    };
    return `<section class="panel"><header><h2 class="ltr">${esc(r.name)}</h2><span class="faint">${esc(r.provider)}${r.backup ? ' + ' + esc(r.backup) : ''}</span>${r.off ? `<span class="tag">${t('dn_off')}</span>` : ''}<span class="sp"></span>${adm ? `<span class="dnacts"><button class="btn sm ghost" data-dn="rec" data-i="${i}" aria-label="${t('edit')} ${esc(r.name)}">${icon('edit')}</button><button class="btn sm ghost danger" data-dn="delr" data-i="${i}" aria-label="${t('remove')} ${esc(r.name)}">${icon('trash')}</button></span>` : ''}</header>
      <div class="body">${r.asker ? `<p class="mute" style="margin:0 0 10px">${t('dn_from', `<span class="ltr">${esc(r.asker)}</span>`)}</p>` : ''}${st.map(one).join('') || `<p class="mute" style="margin:0">${t('dn_wait')}…</p>`}</div></section>`;
  },

  bind(root) {
    $$('[data-dn]', root).forEach(b => b.onclick = () => {
      const i = b.dataset.i === undefined ? -1 : +b.dataset.i, P = DNS.d.plan, q = { key: b.dataset.k, type: b.dataset.t, ip: b.dataset.ip || '' };
      switch (b.dataset.dn) {
        case 'rec': DNS.recForm(i); break;
        case 'prov': DNS.provForm(i); break;
        case 'ask': DNS.askForm(); break;
        case 'delr': DNS.sure(t('dn_delr'), P.records[i].name, p => p.records.splice(i, 1)); break;
        case 'delp': DNS.sure(t('dn_delp'), P.providers[i].name, p => p.providers.splice(i, 1)); break;
        case 'dela': DNS.sure(t('remove') + '?', P.askers[i], p => p.askers.splice(i, 1)); break;
        case 'move': case 'done': act(() => post('dns/' + b.dataset.dn, q), t('saved')).then(() => setTimeout(DNS.load, 1200)); break;
      }
    });
  },

  /* save sends the whole plan; a secret that is left out stays as it is */
  async save(fn) {
    const P = structuredClone(DNS.d.plan);
    P.askers = P.askers.map(name => ({ name }));
    fn(P);
    await post('dns', P);
    closeOverlay(); toast(t('saved'));
    await DNS.load(); setTimeout(DNS.load, 1500);
  },
  sure(q, what, fn) {
    modal(`<h2>${q}</h2><p class="ltr">${esc(what)}</p><div class="msg err" id="dm"></div><div class="foot"><button class="btn" id="dc">${t('cancel')}</button><button class="btn pri danger" id="dy">${t('remove')}</button></div>`, m => {
      $('#dc', m).onclick = closeOverlay;
      $('#dy', m).onclick = () => DNS.save(fn).catch(e => { $('#dm', m).textContent = e.message; });
    });
  },

  provForm(i) {
    const p = i < 0 ? { kind: 'cloudflare', name: '' } : DNS.d.plan.providers[i], zone = DNS.d.plan.records[0]?.zone || '';
    let pin = p.pin || '';
    modal(`<h2>${i < 0 ? t('dn_addp') : esc(p.name)}</h2><div class="form">
      <div class="row2"><div class="field"><label for="dk">${t('dn_kind')}</label><select id="dk" ${i < 0 ? '' : 'disabled'}>${['cloudflare', 'arvancloud', 'webhook', 'manual'].map(k => `<option value="${k}" ${k === p.kind ? 'selected' : ''}>${t('dn_k_' + k)}</option>`).join('')}</select></div>${fld('dn', t('dn_pname'), `type="text" dir="ltr" maxlength="32" value="${esc(p.name)}" ${i < 0 ? '' : 'disabled'}`)}</div>
      <p class="mute" id="dh" style="margin:0"></p>
      <div id="du">${fld('dur', t('dn_url'), `type="url" dir="ltr" value="${esc(p.url || '')}" placeholder="https://192.0.2.10:2244/path/hook/dns"`, t('dn_url_h'))}</div>
      <div id="dt"><div class="field"><label for="dto" id="dtl"></label><input id="dto" type="password" autocomplete="off" dir="ltr" ${i < 0 ? '' : `placeholder="${t('dn_keep')}"`}></div><button type="button" class="btn sm" id="dg" style="margin-top:8px">${t('dn_new_key')}</button></div>
      <div id="dd"><label class="chk"><input type="checkbox" id="ddi" ${p.direct ? 'checked' : ''}> ${t('dn_direct')}</label><span class="hint">${t('dn_direct_h')}</span></div>
      <div id="dz">${fld('dzo', t('dn_test_zone'), `type="text" dir="ltr" value="${esc(zone)}" placeholder="example.com"`)}</div>
      <div id="dpin"></div><div class="msg" id="dm"></div></div>
      <div class="foot"><button class="btn" id="dc">${t('cancel')}</button><button class="btn" id="dx">${t('dn_test')}</button><button class="btn pri" id="dy">${t('save')}</button></div>`, m => {
      const k = $('#dk', m), v = s => $(s, m).value.trim();
      const upd = () => {
        const x = k.value, hook = x === 'webhook', man = x === 'manual';
        $('#dh', m).textContent = t('dn_kh_' + x); $('#du', m).hidden = !hook; $('#dt', m).hidden = man; $('#dg', m).hidden = !hook; $('#dd', m).hidden = $('#dz', m).hidden = hook || man; $('#dx', m).hidden = man;
        $('#dtl', m).textContent = t(hook ? 'dn_key' : 'dn_token');
        if (i < 0 && (!v('#dn') || ['cloudflare', 'arvancloud', 'webhook', 'manual'].includes(v('#dn')))) $('#dn', m).value = x;
      };
      k.onchange = upd; upd();
      $('#dur', m).oninput = () => { pin = ''; };
      const get = () => ({ name: v('#dn'), kind: k.value, token: v('#dto'), url: k.value === 'webhook' ? v('#dur') : '', pin, direct: $('#ddi', m).checked });
      const say = (e, ok) => { const o = $('#dm', m); o.className = 'msg ' + (e ? 'err' : 'ok'); o.textContent = e ? e.message : ok; };
      $('#dg', m).onclick = async () => { try { const r = await post('dns/key'); $('#dto', m).type = 'text'; $('#dto', m).value = r.key; } catch (e) { say(e); } };
      $('#dx', m).onclick = async ev => {
        const b = ev.currentTarget; b.disabled = true; $('#dpin', m).innerHTML = ''; say(null, t('loading'));
        try { const r = await post('dns/test', Object.assign(get(), { zone: v('#dzo') })); say(null, t('dn_test_ok') + (r.way ? ` (${t('dn_via', r.way)})` : '')); } catch (e) {
          if (e.data?.pin) {
            say(null, '');
            $('#dpin', m).innerHTML = `<p class="msg err">${t('dn_pin')}</p><p class="ltr" style="overflow-wrap:anywhere">${esc(e.data.pin)}</p><button type="button" class="btn sm" id="dpa">${t('dn_pin_ok')}</button>`;
            $('#dpa', m).onclick = () => { pin = e.data.pin; $('#dx', m).click(); };
          } else say(e);
        }
        b.disabled = false;
      };
      $('#dc', m).onclick = closeOverlay;
      $('#dy', m).onclick = () => DNS.save(P => { if (i < 0) P.providers.push(get()); else P.providers[i] = get(); }).catch(e => say(e));
    });
  },

  recForm(i) {
    const P = DNS.d.plan, r = i < 0 ? { name: '', zone: '', provider: P.providers[0].name, targets: [], check: {} } : P.records[i], c = r.check || {};
    const sel = (id, label, list, cur) => `<div class="field"><label for="${id}">${label}</label><select id="${id}">${list.map(([v, l]) => `<option value="${esc(v)}" ${v === (cur || '') ? 'selected' : ''}>${l}</option>`).join('')}</select></div>`;
    const num = (id, label, v, ph) => fld(id, label, `type="number" dir="ltr" min="0" value="${v || ''}" placeholder="${ph}"`);
    modal(`<h2>${i < 0 ? t('dn_addr') : `<span class="ltr">${esc(r.name)}</span>`}</h2><div class="form">
      <div class="row2">${fld('rn', t('dn_name'), `type="text" dir="ltr" value="${esc(r.name)}" placeholder="tunnel.example.com"`)}${fld('rz', t('dn_zone'), `type="text" dir="ltr" value="${esc(r.zone)}" placeholder="example.com"`)}</div>
      ${sel('rp', t('dn_prov'), P.providers.map(p => [p.name, `${esc(p.name)} (${t('dn_k_' + p.kind)})`]), r.provider)}
      <div class="field"><label for="rt">${t('dn_targets')}</label><textarea id="rt" dir="ltr" rows="4" placeholder="192.0.2.10&#10;192.0.2.20">${esc(r.targets.map(x => x.ip + (x.weight > 1 ? ' ' + x.weight : '')).join('\n'))}</textarea><span class="hint">${t('dn_targets_h')}</span></div>
      ${sel('rm', t('dn_mode'), [['', t('dn_mode_')], ['spread', t('dn_mode_spread')]], r.mode)}<span class="hint" id="rw">${t('dn_targets_w')}</span>
      <div class="row2">${sel('rk', t('dn_check'), ['tcp', 'http', 'https', 'icmp', 'tunnel'].map(k => [k, t('dn_c_' + k)]), c.kind || 'tcp')}<div id="rpo">${num('rpp', t('dn_port'), c.port, '443')}</div></div>
      <div class="row2" id="rht">${fld('rho', t('dn_chost'), `type="text" dir="ltr" value="${esc(c.host || '')}" placeholder="${esc(r.name || 'tunnel.example.com')}"`)}${fld('rpa', t('dn_path'), `type="text" dir="ltr" value="${esc(c.path || '')}" placeholder="/"`)}</div>
      <div id="rfb">${sel('rf', t('dn_fb'), [['', t('dn_fb_')], ['auto', t('dn_fb_auto')]], r.failback)}<div id="rfm" style="margin-top:14px">${num('ra', t('dn_after'), r.failback_min, '5')}</div></div>
      <details><summary>${t('dn_more')}</summary><div class="form" style="margin-top:14px">
        <div class="row3">${num('re', t('dn_every'), c.every, '30')}${num('rb', t('dn_bad'), c.bad, '3')}${num('rg', t('dn_good'), c.good, '3')}</div>
        <div class="row2">${num('rl', t('dn_ttl'), r.ttl, '60')}${sel('ru', t('dn_backup'), [['', t('dn_nobackup')], ...P.providers.filter(p => p.kind === 'webhook').map(p => [p.name, esc(p.name)])], r.backup)}</div>
        ${P.askers.length ? sel('rs', t('dn_asker'), [['', t('dn_me')], ...P.askers.map(a => [a, esc(a)])], r.asker) : ''}
        <label class="chk"><input type="checkbox" id="rx" ${r.proxied ? 'checked' : ''}> ${t('dn_proxied')}</label><label class="chk"><input type="checkbox" id="ro" ${r.off ? '' : 'checked'}> ${t('dn_on')}</label></div></details>
      <div class="msg err" id="dm"></div></div>
      <div class="foot"><button class="btn" id="dc">${t('cancel')}</button><button class="btn pri" id="dy">${t('save')}</button></div>`, m => {
      const v = s => ($(s, m)?.value || '').trim(), n = s => +v(s) || 0;
      const upd = () => {
        const k = v('#rk'), web = k.startsWith('http'), spread = v('#rm') === 'spread';
        $('#rpo', m).hidden = k === 'icmp' || k === 'tunnel'; $('#rht', m).hidden = !web; $('#rfb', m).hidden = spread; $('#rw', m).hidden = !spread; $('#rfm', m).hidden = v('#rf') !== 'auto';
        $('#rpp', m).placeholder = k === 'http' ? '80' : '443';
      };
      ['#rk', '#rm', '#rf'].forEach(s => { $(s, m).onchange = upd; }); upd();
      // the zone follows the name until somebody writes one
      let own = !!r.zone;
      $('#rz', m).oninput = () => { own = !!v('#rz'); };
      $('#rn', m).oninput = () => { if (!own) $('#rz', m).value = v('#rn').split('.').slice(-2).join('.'); };
      $('#dc', m).onclick = closeOverlay;
      $('#dy', m).onclick = () => {
        const x = { name: v('#rn'), zone: v('#rz'), provider: v('#rp'), backup: v('#ru'), mode: v('#rm'), failback: v('#rf'), failback_min: n('#ra'), ttl: n('#rl'), proxied: $('#rx', m).checked, asker: v('#rs'), off: !$('#ro', m).checked,
          targets: v('#rt').split('\n').map(l => l.trim().split(/[\s,]+/)).filter(l => l[0]).map(l => ({ ip: l[0], weight: +l[1] || 0 })),
          check: { kind: v('#rk'), port: n('#rpp'), host: v('#rho'), path: v('#rpa'), status: c.status || 0, timeout: c.timeout || 0, every: n('#re'), bad: n('#rb'), good: n('#rg') } };
        DNS.save(p => { if (i < 0) p.records.push(x); else p.records[i] = x; }).catch(e => { $('#dm', m).textContent = e.message; });
      };
    });
  },

  askForm() {
    modal(`<h2>${t('dn_adda')}</h2><div class="form">${fld('dn', t('dn_aname'), 'type="text" dir="ltr" maxlength="32" placeholder="tehran-1"')}<div id="dk"></div><div class="msg err" id="dm"></div></div>
      <div class="foot"><button class="btn" id="dc">${t('cancel')}</button><button class="btn pri" id="dy">${t('save')}</button></div>`, m => {
      $('#dc', m).onclick = closeOverlay;
      $('#dy', m).onclick = async () => {
        const name = $('#dn', m).value.trim(), url = location.href.split('#')[0].replace(/\/?$/, '/') + 'hook/dns';
        try {
          const { key } = await post('dns/key'), P = structuredClone(DNS.d.plan);
          P.askers = P.askers.map(n => ({ name: n })).concat({ name, secret: key });
          await post('dns', P);
          $('#dk', m).innerHTML = `<p>${t('dn_akey')}</p>${fld('dka', t('dn_url'), `readonly dir="ltr" value="${esc(url)}"`)}${fld('dkk', t('dn_key'), `readonly dir="ltr" value="${esc(key)}"`)}<button type="button" class="btn sm" id="dcp" style="margin-top:8px">${icon('copy')}${t('copy')}</button>`;
          $('#dcp', m).onclick = () => copy(key);
          $('#dm', m).textContent = ''; $('#dn', m).disabled = true; $('#dy', m).remove(); $('#dc', m).textContent = t('close');
          DNS.load();
        } catch (e) { $('#dm', m).textContent = e.message; }
      };
    });
  },
};
