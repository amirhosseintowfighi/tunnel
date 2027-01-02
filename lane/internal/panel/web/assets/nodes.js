/* Servers that connect to this panel by themselves: the last part of the page "servers". */
Object.assign(I18N.fa, {
  nd_title: 'مدیریت بدون SSH', nd_sub: 'خود سرور به این پنل وصل می‌شود؛ پشت NAT هم کار می‌کند و پنل هیچ رمز یا کلید ورودی از آن ندارد. اگر پنل از دست برود، تانل‌ها به کارشان ادامه می‌دهند.',
  nd_add: 'افزودن بدون SSH', nd_center: 'آدرس پنل', nd_none: 'یک دستور روی سرور اجرا کنید تا از همین‌جا به‌روز شود، پشتیبان بدهد و با بقیه تانل بسازد.',
  nd_addrs: 'آدرس‌های این پنل از دید سرورها', nd_addrs_h: 'هر خط یک IP یا دامنه با پورت. سرورها به ترتیب امتحان می‌کنند.',
  nd_listen: 'پورت جداگانه برای سرورها', nd_listen_h: 'اگر پنل فقط روی همین سرور باز است یا HTTPS ندارد، مثلاً ‎0.0.0.0:2245. در غیر این صورت خالی بگذارید.',
  nd_unreach: 'سرورهای دیگر به این پنل نمی‌رسند: یا فقط روی همین سرور باز است یا HTTPS ندارد. یک پورت جداگانه بدهید.',
  nd_want: 'چه کاری بتواند بکند؟', nd_want_h: 'صاحب سرور هنگام اجرای دستور این‌ها را می‌بیند و می‌تواند کمتر اجازه بدهد. دیدن وضعیت و لاگ همیشه مجاز است.',
  nd_g_update: 'به‌روزرسانی، راه‌اندازی دوباره و تعمیر', nd_g_backup: 'گرفتن و برگرداندن پشتیبان (همه‌ی کلیدها در آن است)', nd_g_tunnels: 'ساختن و حذف تانل', nd_g_move: 'سپردن سرور به پنل دیگر',
  nd_make: 'ساخت توکن', nd_cmd: 'روی سرور این را اجرا کنید و وقتی پرسید، توکن را بدهید:', nd_tok: 'توکن فقط یک بار نشان داده می‌شود، یک بار کار می‌کند و تا {0} دقیقه اعتبار دارد.', nd_tok_wait: 'منتظر سرور…', nd_joined: '{0} وصل شد',
  nd_online: 'وصل', nd_offline: 'قطع', nd_waiting: 'منتظر اجرای دستور روی سرور', nd_norole: 'هنوز راه‌اندازی نشده', nd_role_entry: 'ورودی', nd_role_exit: 'خروجی', nd_role: 'نقش', nd_seen: 'آخرین تماس', nd_agent: 'عامل نود', nd_may: 'اجازه‌ها', nd_lookonly: 'فقط دیدن',
  nd_exits: 'خروجی‌ها', nd_clients: 'ورودی‌ها', nd_pick: 'انتخاب {0}', nd_all: 'همه‌ی وصل‌ها', nd_picked: '{0} سرور انتخاب شده', nd_tunnel: 'تانل بین دو سرور', nd_more: 'کارها',
  nd_k_update: 'به‌روزرسانی', nd_k_rollback: 'برگشت به نسخه‌ی قبل', nd_k_restart: 'راه‌اندازی دوباره', nd_k_repair: 'تعمیر', nd_k_tune: 'بهینه‌سازی شبکه', nd_k_doctor: 'بررسی', 'nd_k_path-test': 'تست مسیر', nd_k_tunnel: 'ساخت تانل', nd_k_untunnel: 'حذف تانل',
  nd_q_update: 'نسخه‌ی {0} یکی‌یکی روی این سرورها نصب می‌شود و هر بار تانل‌هایشان چند ثانیه قطع می‌شوند. سرور بعدی وقتی شروع می‌شود که قبلی سالم برگشته باشد. اگر یکی خراب شد، بقیه هم به نسخه‌ی قبل برمی‌گردند.',
  nd_q_rollback: 'نسخه‌ی قبلی FastLane روی این سرورها برگردد؟ تانل‌ها چند ثانیه قطع می‌شوند.', nd_q_restart: 'FastLane روی این سرورها یکی‌یکی دوباره راه بیفتد؟ تانل‌ها چند ثانیه قطع می‌شوند.',
  nd_q_repair: 'مشکل‌های شناخته‌شده روی این سرورها برطرف شود؟ فقط تعمیرهایی انجام می‌شود که تانل را قطع نمی‌کنند و قابل برگشت هستند.', nd_q_tune: 'تنظیم‌های شبکه‌ی لینوکس برای مسیر طولانی و پرافت روی این سرورها گذاشته شود؟',
  nd_keep: 'اگر یکی خراب شد، بقیه روی نسخه‌ی تازه بمانند', nd_no_up: 'این نسخه‌ی پنل ریلیز امضاشده‌ای ندارد که بفرستد.',
  nd_s_queued: 'در صف', nd_s_running: 'در حال اجرا', nd_s_done: 'انجام شد', nd_s_skipped: 'انجام نشد', nd_s_failed: 'ناموفق', nd_s_undone: 'برگشت داده شد', nd_s_stuck: 'برنگشت',
  'nd_w_exit-setup': 'راه‌اندازی خروجی', 'nd_w_invite-add': 'ساخت دعوت', 'nd_w_exit-add': 'افزودن خروجی', 'nd_w_exit-state': 'بالا آمدن تانل', 'nd_w_exit-remove': 'حذف خروجی', 'nd_w_invite-remove': 'لغو کلید ورودی',
  nd_jobs: 'کارهای اخیر', nd_here: 'همین سرور', nd_log: 'لاگ', nd_doctor: 'بررسی', nd_last: 'آخرین دستورها', nd_nolast: 'هنوز دستوری فرستاده نشده.', nd_ask: 'در حال پرسیدن از سرور…', nd_manage: 'مدیریت',
  nd_backup: 'پشتیبان', nd_backup_h: 'فایل پشتیبان با این رمز رمزنگاری می‌شود. رمز را جایی نگه دارید؛ بدون آن فایل باز نمی‌شود.', nd_pass: 'رمز پشتیبان', nd_get: 'گرفتن پشتیبان', nd_put: 'برگرداندن از فایل', nd_put_q: 'کانفیگ {0} با این فایل عوض شود؟ اگر با آن بالا نیاید، کانفیگ فعلی برمی‌گردد.', nd_put_ok: 'برگردانده شد',
  nd_ident: 'هویت', nd_rotate: 'تعویض کلید', nd_rotate_h: 'سرور کلید تازه‌ای می‌سازد و کلید قبلی بی‌اعتبار می‌شود.', nd_rotated: 'کلید عوض شد', nd_revoke: 'ابطال کلید', nd_revoke_h: 'اگر سرور یا کلیدش دست کس دیگری افتاده. اتصال فوراً قطع می‌شود و برگشتن توکن تازه می‌خواهد.', nd_revoke_q: 'کلید {0} باطل شود؟ تانل‌هایش کار می‌کنند ولی پنل دیگر به آن دسترسی ندارد.', nd_revoked: 'کلید باطل شد',
  nd_move: 'سپردن به پنل دیگر', nd_move_h: 'در پنل تازه برای همین سرور توکن بسازید و این‌جا بگذارید. سرور اول به پنل تازه وصل می‌شود، بعد این یکی را رها می‌کند.', nd_move_b: 'انتقال', nd_moved: 'سرور به پنل تازه می‌رود',
  nd_rm: 'حذف سرور', nd_rm_q: '{0} از این پنل جدا شود؟ FastLane و تانل‌هایش روی سرور می‌مانند.', nd_rm_f: 'سرور در دسترس نیست و از حذف خبردار نمی‌شود. با این حال حذف شود؟',
  nd_t_exit: 'سرور خروجی (خارج)', nd_t_entry: 'سرور ورودی (ایران)', nd_t_name: 'نام خروجی', nd_t_host: 'IP یا دامنه‌ی عمومی خروجی', nd_t_host_h: 'این سرور هنوز راه‌اندازی نشده؛ پنل آن را با حامل‌های پیشنهادی خروجی می‌کند.', nd_t_index: 'شماره‌ی خروجی (۱ تا ۲۵۰)', nd_t_h: 'دعوت‌نامه مستقیم بین دو سرور رد و بدل می‌شود. اگر تانل بالا نیاید، هر دو سرور به حالت قبل برمی‌گردند.', nd_t_other: 'این خروجی مشتری دیگری هم دارد. در هر لحظه فقط یک ورودی می‌تواند از یک خروجی استفاده کند.', nd_t_none: 'برای تانل، دست‌کم یک سرور وصل لازم است که ورودی نباشد.', nd_t_make: 'ساخت تانل', nd_t_un: 'حذف تانل', nd_t_un_q: 'تانل «{0}» از هر دو سرور حذف شود؟ پورت‌هایی که از آن رد می‌شوند قطع می‌شوند.',
  nd_p_kind: 'چه چیزی تست شود؟', nd_p_h: 'هر ورودی چند بسته به خروجی‌هایش می‌فرستد و هر دو طرف می‌شمارند.', nd_p_start: 'شروع تست',
  nd_key: 'کلید مرکز', nd_key_h: 'اگر این سرور از دست برود، با این فایل هر پنل FastLane دیگری جای آن را می‌گیرد و سرورها همان را می‌شناسند. پشتیبان کامل پنل هم این کلید را دارد.', nd_key_get: 'گرفتن کلید', nd_key_put: 'این پنل جای مرکز قبلی بیاید', nd_key_put_h: 'اگر آدرس عوض شده، روی هر سرور هم بزنید: sudo fastlane node move آدرس:پورت', nd_key_ok: 'این پنل حالا مرکز آن سرورهاست',
});
Object.assign(I18N.en, {
  nd_title: 'Managed without SSH', nd_sub: 'The server connects to this panel by itself. It works behind NAT, and the panel holds no login of it. If the panel is lost, the tunnels go on.',
  nd_add: 'Add without SSH', nd_center: 'Panel address', nd_none: 'Run one command on a server. Then update it, back it up and connect it to the others from here.',
  nd_addrs: 'Addresses of this panel, as servers reach it', nd_addrs_h: 'One IP or domain with its port on each line. Servers try them in this order.',
  nd_listen: 'A port of its own for servers', nd_listen_h: 'For a panel that is open on this server only, or without HTTPS. For example 0.0.0.0:2245. Otherwise leave it empty.',
  nd_unreach: 'Other servers cannot reach this panel: it is open on this server only, or has no HTTPS. Set a port of its own for them.',
  nd_want: 'What may the panel do?', nd_want_h: 'Whoever runs the command on the server sees this and can allow less. State and log can always be read.',
  nd_g_update: 'Update, restart and repair', nd_g_backup: 'Save and restore backups (they hold all keys)', nd_g_tunnels: 'Make and remove tunnels', nd_g_move: 'Hand the server over to another panel',
  nd_make: 'Make a token', nd_cmd: 'Run this on the server, and paste the token when it asks:', nd_tok: 'The token is shown once, works once, and is good for {0} minutes.', nd_tok_wait: 'Waiting for the server…', nd_joined: '{0} has joined',
  nd_online: 'Connected', nd_offline: 'Not connected', nd_waiting: 'Waiting for the command on the server', nd_norole: 'not set up yet', nd_role_entry: 'entry', nd_role_exit: 'exit', nd_role: 'Role', nd_seen: 'Last heard of', nd_agent: 'Agent', nd_may: 'Allowed', nd_lookonly: 'look only',
  nd_exits: 'Exits', nd_clients: 'Entries', nd_pick: 'Choose {0}', nd_all: 'All connected', nd_picked: '{0} chosen', nd_tunnel: 'Tunnel between two servers', nd_more: 'Actions',
  nd_k_update: 'Update', nd_k_rollback: 'Go back a version', nd_k_restart: 'Restart', nd_k_repair: 'Repair', nd_k_tune: 'Tune the network', nd_k_doctor: 'Check', 'nd_k_path-test': 'Path test', nd_k_tunnel: 'Make a tunnel', nd_k_untunnel: 'Remove a tunnel',
  nd_q_update: '{0} is installed on these servers one by one, and the tunnels of each drop for a few seconds. The next one starts when the one before is back and healthy. If one fails, the others go back to the version they had.',
  nd_q_rollback: 'Put the earlier version of FastLane back on these servers? Tunnels drop for a few seconds.', nd_q_restart: 'Restart FastLane on these servers, one by one? Tunnels drop for a few seconds.',
  nd_q_repair: 'Repair known problems on these servers? Only repairs that cut no tunnel and can be taken back are done.', nd_q_tune: 'Set the network settings of Linux for long, lossy paths on these servers?',
  nd_keep: 'If one fails, keep the new version on the others', nd_no_up: 'This build of the panel has no signed release to send.',
  nd_s_queued: 'waiting', nd_s_running: 'running', nd_s_done: 'done', nd_s_skipped: 'not done', nd_s_failed: 'failed', nd_s_undone: 'taken back', nd_s_stuck: 'could not be taken back',
  'nd_w_exit-setup': 'set up as an exit', 'nd_w_invite-add': 'make an invite', 'nd_w_exit-add': 'add the exit', 'nd_w_exit-state': 'tunnel comes up', 'nd_w_exit-remove': 'remove the exit', 'nd_w_invite-remove': 'withdraw the key',
  nd_jobs: 'Recent jobs', nd_here: 'this server', nd_log: 'Log', nd_doctor: 'Check', nd_last: 'Last commands', nd_nolast: 'No command was sent yet.', nd_ask: 'Asking the server…', nd_manage: 'Manage',
  nd_backup: 'Backup', nd_backup_h: 'The file is encrypted with this password. Keep the password: the file cannot be opened without it.', nd_pass: 'Backup password', nd_get: 'Save a backup', nd_put: 'Restore from a file', nd_put_q: 'Replace the configuration of {0} with this file? If it does not start with it, the present one comes back.', nd_put_ok: 'Restored',
  nd_ident: 'Identity', nd_rotate: 'Change the key', nd_rotate_h: 'The server makes a new key, and the old one is worth nothing.', nd_rotated: 'Key changed', nd_revoke: 'Revoke the key', nd_revoke_h: 'If somebody else has the server or its key. It is cut off at once and needs a new token to come back.', nd_revoke_q: 'Revoke the key of {0}? Its tunnels go on, but this panel can no longer reach it.', nd_revoked: 'Key revoked',
  nd_move: 'Hand over to another panel', nd_move_h: 'Make a token for this server in the new panel and paste it here. The server joins the new panel first, then leaves this one.', nd_move_b: 'Hand over', nd_moved: 'The server goes to the new panel',
  nd_rm: 'Remove the server', nd_rm_q: 'Take {0} off this panel? FastLane and its tunnels stay on the server.', nd_rm_f: 'The server cannot be reached, so it will not be told. Remove it anyway?',
  nd_t_exit: 'Exit server (abroad)', nd_t_entry: 'Entry server (Iran)', nd_t_name: 'Name of the exit', nd_t_host: 'Public IP or domain of the exit', nd_t_host_h: 'This server is not set up yet. The panel makes it an exit with the recommended carriers.', nd_t_index: 'Number of the exit (1 to 250)', nd_t_h: 'The invite goes straight from one server to the other. If the tunnel does not come up, both go back to what they were.', nd_t_other: 'This exit has another client too. Only one entry at a time can use an exit.', nd_t_none: 'A tunnel needs at least one connected server that is not an entry.', nd_t_make: 'Make the tunnel', nd_t_un: 'Remove the tunnel', nd_t_un_q: 'Remove the tunnel “{0}” from both servers? Ports that go through it stop.',
  nd_p_kind: 'What should be tested?', nd_p_h: 'Each entry sends a few packets to its exits, and both sides count.', nd_p_start: 'Start the test',
  nd_key: 'Key of the center', nd_key_h: 'If this server is lost, any other FastLane panel can take its place with this file, and the servers know it as the same. A full backup of the panel has this key too.', nd_key_get: 'Save the key', nd_key_put: 'Let this panel replace a lost center', nd_key_put_h: 'If the address changed, also run on each server: sudo fastlane node move ADDRESS:PORT', nd_key_ok: 'This panel is now the center of those servers',
});

const Nodes = {
  d: null, pick: new Set(),
  async load() {
    Nodes.d = await api('nodes');
    for (const n of Nodes.pick) if (!Nodes.find(n)?.live.online) Nodes.pick.delete(n);
    clearTimeout(Nodes.iv); // a running job, or a server that is expected, is followed closely
    if (Nodes.d.jobs?.some(j => j.state === 'running') || Nodes.d.nodes.some(n => n.waiting)) Nodes.iv = setTimeout(() => { if (S.page === 'servers') Nodes.refresh(); }, 2000);
  },
  async refresh() { try { await Nodes.load(); if (S.page === 'servers') paint(true); } catch (e) {} },
  find: n => Nodes.d?.nodes.find(v => v.name === n),
  url: (n, a) => `nodes/${encodeURIComponent(n)}/${a}`,
  tag: s => `<span class="tag ${s === 'failed' || s === 'stuck' ? 'bad' : s === 'done' ? 'ok' : s === 'running' || s === 'undone' ? 'warn' : ''}">${t('nd_s_' + s)}</span>`,
  role: h => (h.status.role ? t('nd_role_' + h.status.role) : t('nd_norole')),
  busy: n => Nodes.d.jobs?.some(j => j.state === 'running' && j.steps.some(s => s.node === n)),
  what(op) { for (const k of ['nd_w_', 'nd_k_']) if (I18N.en[k + op]) return t(k + op); return esc(op); },

  card(v) {
    const l = v.live, h = l.hello, s = h.status || {}, n = esc(v.name);
    const pct = (a, b) => `<span class="num">${b ? Math.round(100 * a / b) : 0}%</span>`;
    const dot = !l.online ? (v.joined ? 'bad' : 'none') : s.version && s.service !== 'active' ? 'warn' : 'ok';
    const state = l.online ? t('nd_online') : v.waiting ? t('nd_waiting') : t('nd_offline');
    const list = a => `<dd class="ltr">${a.map(esc).join(', ')}</dd>`;
    return `<article class="panel exitcard srvcard" data-nd="${n}">
      <div><h3>${l.online ? `<label class="chk"><input type="checkbox" data-ndpick ${Nodes.pick.has(v.name) ? 'checked' : ''} aria-label="${t('nd_pick', n)}">${n}</label>` : n}</h3><div class="host"><span class="ltr">${esc(l.ip || '')}</span>${l.online ? `<span>${Nodes.role(h)}</span>` : ''}</div>
        <div class="state">${signal(l.online, dot)}${state}</div></div>
      ${l.online ? `<div class="figs"><div><span>${t('down')}</span><b>${R(s.rx_bps || 0)}</b></div><div><span>${t('up')}</span><b>${R(s.tx_bps || 0)}</b></div></div>
        <dl class="kv"><div><dt>${t('cpu')}</dt><dd class="num">${fmtN(s.cpu || 0, 0)}%</dd></div><div><dt>${t('memory')}</dt><dd>${pct(s.mem_used, s.mem_total)}</dd></div><div><dt>${t('fl_disk')}</dt><dd>${pct(s.disk_used, s.disk_total)}</dd></div>
          <div><dt>${t('version')}</dt><dd class="ltr">${esc(h.version)}</dd></div>
          ${h.exits.length ? `<div><dt>${t('nd_exits')}</dt>${list(h.exits)}</div>` : ''}${h.clients.length ? `<div><dt>${t('nd_clients')}</dt>${list(h.clients)}</div>` : ''}
          <div><dt>${t('nd_may')}</dt><dd>${h.allow.length ? h.allow.map(g => t('nd_g_' + g)).join(LANG === 'fa' ? '، ' : ', ') : t('nd_lookonly')}</dd></div></dl>`
        : l.seen ? `<p class="wide hint">${t('nd_seen')}: ${dtStr(l.seen)}</p>` : ''}
      <div class="acts"><button class="btn sm ghost" data-ndopen>${t('nd_manage')}</button><span class="sp"></span>
        <button class="btn sm ghost danger" data-ndrm aria-label="${t('nd_rm')}" ${Nodes.busy(v.name) ? 'disabled' : ''}>${icon('trash')}</button></div>
    </article>`;
  },
  job(j) {
    return `<article class="panel ndjob"><div class="ndjh"><b>${t('nd_k_' + j.kind)}</b>${j.what ? `<span class="ltr">${esc(j.what)}</span>` : ''}${Nodes.tag(j.state)}<span class="sp"></span><time>${dtStr(j.started)}</time></div>
      <ol>${j.steps.map(s => `<li><span class="ltr">${s.node ? esc(s.node) : t('nd_here')}</span>${Nodes.what(s.what) === t('nd_k_' + j.kind) ? '' : `<span class="faint">${Nodes.what(s.what)}</span>`}${Nodes.tag(s.state)}${s.note ? `<small class="ltr">${esc(s.note)}</small>` : ''}</li>`).join('')}</ol>
      ${j.error && !(j.steps.length === 1 && j.steps[0].note) ? `<p class="msg err ltr">${esc(j.error)}</p>` : ''}</article>`;
  },
  html() {
    const d = Nodes.d;
    if (!d) return '';
    const on = d.nodes.filter(v => v.live.online), k = Nodes.pick.size, dis = k ? '' : 'disabled';
    return `<div class="panel flhead"><div><h2>${t('nd_title')}</h2><p>${t('nd_sub')}</p></div><div class="acts"><button class="btn ghost" id="ndC">${t('nd_center')}</button>${on.length ? `<button class="btn" id="ndT">${t('nd_tunnel')}</button>` : ''}<button class="btn" id="ndA">${icon('plus')}${t('nd_add')}</button></div></div>
      ${d.listen_error ? `<p class="msg err ltr">${esc(d.listen_error)}</p>` : ''}
      ${on.length > 0 ? `<div class="panel ndbulk"><label class="chk"><input type="checkbox" id="ndAll" ${k === on.length ? 'checked' : ''}>${k ? t('nd_picked', k) : t('nd_all')}</label><span class="sp"></span>
        ${d.version ? `<button class="btn sm" data-ndjob="update" ${d.can_update ? dis : 'disabled'} ${d.can_update ? '' : `title="${t('nd_no_up')}"`}>${t('fl_update', d.version)}</button>` : ''}
        ${['path-test', 'tune', 'repair', 'doctor', 'restart', 'rollback'].map(x => `<button class="btn sm ghost" data-ndjob="${x}" ${dis}>${t('nd_k_' + x)}</button>`).join('')}</div>` : ''}
      ${d.nodes.length ? `<div class="exits">${d.nodes.map(Nodes.card).join('')}</div>` : `<div class="panel empty"><div>${t('nd_none')}</div></div>`}
      ${d.jobs?.length ? `<h2 class="ndh">${t('nd_jobs')}</h2><div class="exits ndjobs">${d.jobs.slice(0, 6).map(Nodes.job).join('')}</div>` : ''}`;
  },
  bind(root) {
    const on = (sel, fn) => $$(sel, root).forEach(b => b.onclick = () => fn(b.closest('[data-nd]')?.dataset.nd, b));
    on('#ndC', Nodes.center); on('#ndA', Nodes.add); on('#ndT', () => Nodes.tunnel());
    on('[data-ndopen]', Nodes.open); on('[data-ndrm]', Nodes.remove); on('[data-ndjob]', (_, b) => Nodes.bulk(b.dataset.ndjob));
    on('[data-ndpick]', (n, b) => { Nodes.pick[b.checked ? 'add' : 'delete'](n); paint(true); });
    on('#ndAll', (_, b) => { Nodes.pick = new Set(b.checked ? Nodes.d.nodes.filter(v => v.live.online).map(v => v.name) : []); paint(true); });
  },

  // form shows a dialog whose main button does something that can fail.
  form(title, body, ok, fn, bind, danger) {
    modal(`<h2>${title}</h2><div class="form">${body}<span class="msg" id="nm"></span></div><div class="foot"><button class="btn" id="nx">${t('cancel')}</button><button class="btn ${danger ? 'danger' : 'pri'}" id="ny">${ok}</button></div>`, m => {
      $('#nx', m).onclick = closeOverlay;
      $('#ny', m).onclick = async () => {
        const b = $('#ny', m); b.disabled = true; $('#nm', m).className = 'msg'; $('#nm', m).textContent = t('loading');
        try { await fn(m); } catch (e) { b.disabled = false; msgOut($('#nm', m), e); }
      };
      bind?.(m);
    });
  },
  addrField() {
    const a = Nodes.d.addrs || [], guess = location.protocol === 'https:' && !/^(localhost|127\.|\[::1)/.test(location.hostname) ? `${location.hostname}:${location.port || 443}` : '';
    return `${Nodes.d.reachable ? '' : `<p class="msg err">${t('nd_unreach')}</p>`}<div class="field"><label for="na">${t('nd_addrs')}</label><textarea id="na" dir="ltr" rows="2" spellcheck="false" placeholder="5.6.7.8:2244">${esc(a.length ? a.join('\n') : guess)}</textarea><span class="hint">${t('nd_addrs_h')}</span></div>
      <div class="field"><label for="nl">${t('nd_listen')}</label><input type="text" id="nl" dir="ltr" autocomplete="off" value="${esc(Nodes.d.listen || '')}"><span class="hint">${t('nd_listen_h')}</span></div>`;
  },
  saveAddr: m => post('nodes/center', { addrs: $('#na', m).value.split(/[\s,]+/).filter(Boolean), listen: $('#nl', m).value }),
  file(name, path, pass) { // POST answers with a file
    return fetch('api/' + path, { method: 'POST', headers: { 'X-FastLane': '1', 'Content-Type': 'application/json' }, body: JSON.stringify({ pass }) }).then(async r => {
      if (!r.ok) throw new Error((await r.json().catch(() => ({}))).error || r.statusText);
      const a = document.createElement('a'); a.href = URL.createObjectURL(await r.blob());
      a.download = (r.headers.get('Content-Disposition') || '').match(/filename="([^"]+)"/)?.[1] || name;
      a.click(); setTimeout(() => URL.revokeObjectURL(a.href), 10e3);
    });
  },

  center() {
    Nodes.form(t('nd_center'), `${Nodes.addrField()}<details><summary>${t('nd_key')}</summary><p class="hint">${t('nd_key_h')}</p>
      <div class="field"><label for="nk">${t('nd_pass')}</label><input type="password" id="nk" dir="ltr" autocomplete="new-password"></div>
      <div class="acts"><button class="btn sm" id="nkg">${t('nd_key_get')}</button><label class="btn sm ghost">${t('nd_key_put')}<input type="file" id="nkf" hidden></label></div><p class="hint">${t('nd_key_put_h')}</p></details>`, t('save'),
    async m => { await Nodes.saveAddr(m); closeOverlay(); toast(t('saved')); Nodes.refresh(); }, m => {
      const say = e => { msgOut($('#nm', m), e); if (!e) $('#nm', m).textContent = t('fl_done'); };
      $('#nkg', m).onclick = () => Nodes.file('fastlane-center.json.enc', 'nodes/export', $('#nk', m).value).then(() => say(), say);
      $('#nkf', m).onchange = async e => {
        const f = e.target.files[0];
        if (!f) return;
        try {
          await api('nodes/import', { method: 'POST', body: await f.text(), headers: { 'X-Backup-Pass': $('#nk', m).value, 'X-Addrs': $('#na', m).value.split(/[\s,]+/).filter(Boolean).join(',') } });
          closeOverlay(); toast(t('nd_key_ok')); Nodes.refresh();
        } catch (er) { say(er); }
        e.target.value = '';
      };
    });
  },
  add() {
    const first = !Nodes.d.addrs?.length || !Nodes.d.reachable;
    Nodes.form(t('nd_add'), `<div class="field"><label for="nn">${t('display_name')}</label><input type="text" id="nn" dir="ltr" maxlength="32" placeholder="de-1" autocomplete="off"></div>
      <div class="field"><label>${t('nd_want')}</label>${Nodes.d.groups.map(g => `<label class="chk"><input type="checkbox" class="ng" value="${g.id}" ${g.id === 'move' ? '' : 'checked'}><span>${t('nd_g_' + g.id)}</span></label>`).join('')}<span class="hint">${t('nd_want_h')}</span></div>
      ${first ? Nodes.addrField() : ''}`, t('nd_make'), async m => {
      const name = $('#nn', m).value.trim(), want = $$('.ng', m).filter(x => x.checked).map(x => x.value);
      if (first) await Nodes.saveAddr(m);
      const r = await post('nodes/token', { name, want });
      const box = (id, x) => `<div class="secret"><code class="ltr" id="${id}">${esc(x)}</code><button class="iconbtn" data-c="${id}" aria-label="${t('copy')}">${icon('copy')}</button></div>`;
      modal(`<h2>${t('nd_add')}: ${esc(name)}</h2><p>${t('nd_cmd')}</p>${box('nc', 'sudo fastlane node join')}<p class="hint">${t('nd_tok', r.minutes)}</p>${box('nt', r.token)}<p id="nw">${t('nd_tok_wait')}</p><div class="foot"><button class="btn" id="nx">${t('close')}</button></div>`, mm => {
        $('#nx', mm).onclick = closeOverlay;
        $$('[data-c]', mm).forEach(b => b.onclick = () => copy($('#' + b.dataset.c, mm).textContent));
        const iv = setInterval(() => {
          if (!mm.isConnected) return clearInterval(iv);
          if (Nodes.find(name)?.live.online) { clearInterval(iv); closeOverlay(); toast(t('nd_joined', name)); }
        }, 1000);
      });
      Nodes.refresh();
    });
  },

  async run(req) { // starts a job; the same request twice is one job
    await post('nodes/jobs', { id: [...crypto.getRandomValues(new Uint8Array(8))].map(x => x.toString(16).padStart(2, '0')).join(''), ...req });
    closeOverlay(); Nodes.refresh();
  },
  bulk(kind) {
    const nodes = [...Nodes.pick], title = t('nd_k_' + kind), who = `<p class="ltr">${nodes.map(esc).join(', ')}</p>`;
    if (kind === 'doctor') return Nodes.run({ kind, nodes }).catch(e => toast(e.message, true));
    if (kind === 'path-test') return Nodes.form(title, `${who}<p>${t('nd_p_h')}</p><div class="row2"><div class="field"><label for="pk">${t('nd_p_kind')}</label><select id="pk">${['tcp', 'udp', 'icmp', 'gre', 'esp'].map(x => `<option value="${x}">${x.toUpperCase()}</option>`).join('')}</select></div>
      <div class="field" id="ppb"><label for="pp">${t('port')}</label><input type="number" id="pp" dir="ltr" min="1" max="65535" value="443"></div></div>`, t('nd_p_start'),
    m => { const k = $('#pk', m).value; return Nodes.run({ kind, nodes, path: { kind: k, port: k === 'tcp' || k === 'udp' ? +$('#pp', m).value : 0 } }); },
    m => { $('#pk', m).onchange = e => $('#ppb', m).classList.toggle('hide', !['tcp', 'udp'].includes(e.target.value)); });
    const up = kind === 'update';
    Nodes.form(title, `${who}<p>${t('nd_q_' + kind, esc(Nodes.d.version))}</p>${up && nodes.length > 1 ? `<label class="chk"><input type="checkbox" id="nkp">${t('nd_keep')}</label>` : ''}`, title,
      m => Nodes.run({ kind, nodes, version: up ? Nodes.d.version : '', keep: !!$('#nkp', m)?.checked }), null, kind === 'rollback');
  },
  tunnel() {
    const on = Nodes.d.nodes.filter(v => v.live.online), ex = on.filter(v => v.live.hello.status.role !== 'entry'), en = on.filter(v => v.live.hello.status.role === 'entry');
    if (!ex.length) return toast(t('nd_t_none'), true);
    const opt = v => `<option value="${esc(v.name)}">${esc(v.name)}${v.live.hello.status.role ? '' : ` (${t('nd_norole')})`}</option>`;
    Nodes.form(t('nd_tunnel'), `<p>${t('nd_t_h')}</p><div class="row2"><div class="field"><label for="te">${t('nd_t_entry')}</label><select id="te"><option value="">${t('nd_here')}</option>${en.map(opt).join('')}</select></div>
      <div class="field"><label for="tx">${t('nd_t_exit')}</label><select id="tx">${ex.map(opt).join('')}</select></div></div>
      <div class="field"><label for="tn">${t('nd_t_name')}</label><input type="text" id="tn" dir="ltr" maxlength="32" autocomplete="off"></div>
      <div id="tnew"><div class="row2"><div class="field"><label for="th">${t('nd_t_host')}</label><input type="text" id="th" dir="ltr" autocomplete="off"></div><div class="field"><label for="ti">${t('nd_t_index')}</label><input type="number" id="ti" dir="ltr" min="1" max="250"></div></div><span class="hint">${t('nd_t_host_h')}</span></div>
      <p class="hint hide" id="toth">${t('nd_t_other')}</p>`, t('nd_t_make'), m => {
      const v = Nodes.find($('#tx', m).value), fresh = !v.live.hello.status.role;
      return Nodes.run({ kind: 'tunnel', entry: $('#te', m).value, exit: v.name, name: $('#tn', m).value.trim(), host: fresh ? $('#th', m).value.trim() : '', index: fresh ? +$('#ti', m).value : 0 });
    }, m => {
      const free = () => { const used = new Set(on.map(v => v.live.hello.index).concat((S.ov?.exits || []).map(e => e.index))); let i = 1; while (used.has(i)) i++; return i; };
      const see = () => {
        const v = Nodes.find($('#tx', m).value), h = v.live.hello, fresh = !h.status.role;
        $('#tnew', m).classList.toggle('hide', !fresh); $('#toth', m).classList.toggle('hide', !h.clients.length);
        $('#tn', m).value = v.name; if (fresh) { $('#th', m).value = v.live.ip || ''; $('#ti', m).value = free(); }
      };
      $('#tx', m).onchange = see; see();
    });
  },

  async remove(name) {
    const v = Nodes.find(name);
    if (!await confirmBox(t('nd_rm_q', name), t('remove'), true)) return;
    try { await post(Nodes.url(name, 'remove')); } catch (e) {
      if (!e.data?.unreached) toast(e.message, true);
      else if (await confirmBox(t('nd_rm_f'), t('remove'), true)) await post(Nodes.url(name, 'remove'), { force: true }).catch(e => toast(e.message, true));
    }
    Nodes.refresh();
  },
  open(name) {
    const got = {}, h = Nodes.find(name).live.hello;
    const ask = (tab, path, req) => { if (got[tab]) return; got[tab] = { wait: 1 }; post(Nodes.url(name, path), req).then(r => { got[tab] = { r }; }, e => { got[tab] = { e }; }).then(() => d.update()); };
    const wait = (tab, fn) => { const g = got[tab]; return !g || g.wait ? `<p class="hint">${t('nd_ask')}</p>` : g.e ? `<p class="msg err ltr">${esc(g.e.message)}</p>` : fn(g.r); };
    const d = drawer(esc(name), [['last', t('nd_last')], ['log', t('nd_log')], ['doctor', t('nd_doctor')], ['manage', t('nd_manage')]], tab => {
      const v = Nodes.find(name);
      if (!v) return '';
      if (tab === 'last') return v.last.length ? `<ul class="timeline">${v.last.map(k => `<li>${signal(k.state === 'done', k.state === 'failed' ? 'bad' : k.state === 'done' ? 'ok' : 'warn')}<span>${Nodes.what(k.op)} ${Nodes.tag(k.state)}<small class="ltr">${esc(k.error || k.by)}</small></span><time>${dtStr(k.started)}</time></li>`).join('')}</ul>` : `<p class="hint">${t('nd_nolast')}</p>`;
      if (tab === 'log') return wait(tab, r => `<pre class="ulog ltr ndlog">${esc(r.text)}</pre>`);
      if (tab === 'doctor') return wait(tab, r => `<ul class="timeline">${(r.report.checks || []).filter(c => c.level !== 'ok').concat((r.report.checks || []).filter(c => c.level === 'ok')).map(c => `<li>${signal(c.level === 'ok', c.level === 'ok' ? 'ok' : c.level === 'warn' ? 'warn' : 'bad')}<span class="ltr">${esc(c.text)}${c.fix ? `<small>${esc(c.fix)}</small>` : ''}</span><span></span></li>`).join('')}</ul>`);
      const may = g => h.allow.includes(g), no = v.live.online ? '' : 'disabled';
      const un = (role, list) => (may('tunnels') && h.status.role === role ? list : []);
      return `<div class="form">
        ${may('backup') ? `<section><h3>${t('nd_backup')}</h3><p class="hint">${t('nd_backup_h')}</p><div class="field"><label for="bp">${t('nd_pass')}</label><input type="password" id="bp" dir="ltr" autocomplete="new-password"></div>
          <div class="acts"><button class="btn sm" id="bg" ${no}>${t('nd_get')}</button><label class="btn sm ghost">${t('nd_put')}<input type="file" id="bf" hidden ${no}></label></div></section>` : ''}
        ${un('exit', h.clients).filter(c => c.startsWith('node-') || c.startsWith('panel-')).length ? `<section><h3>${t('nd_t_un')}</h3><div class="acts">${h.clients.filter(c => c.startsWith('node-') || c.startsWith('panel-')).map(c => `<button class="btn sm ghost danger" data-un="${esc(c)}">${esc(c)}</button>`).join('')}</div></section>` : ''}
        <section><h3>${t('nd_ident')}</h3><p class="hint">${t('nd_rotate_h')}</p><button class="btn sm" id="ir" ${no}>${t('nd_rotate')}</button><p class="hint">${t('nd_revoke_h')}</p><button class="btn sm danger" id="iv">${t('nd_revoke')}</button></section>
        ${may('move') ? `<section><h3>${t('nd_move')}</h3><p class="hint">${t('nd_move_h')}</p><div class="field"><label for="mt">Token</label><textarea id="mt" dir="ltr" rows="2" spellcheck="false" placeholder="FLN1:…"></textarea></div><button class="btn sm" id="mg" ${no}>${t('nd_move_b')}</button></section>` : ''}
        <span class="msg" id="nm"></span></div>`;
    }, { bind(c, tab) {
      if (tab === 'log') { ask(tab, 'logs', { lines: 200 }); const p = $('.ndlog', c); if (p) p.scrollTop = p.scrollHeight; }
      if (tab === 'doctor') ask(tab, 'doctor', {});
      if (tab !== 'manage') return;
      const say = e => { msgOut($('#nm', c), e); if (!e) $('#nm', c).textContent = t('fl_done'); }, doing = (sel, ok, fn) => { const b = $(sel, c); if (b) b.onclick = async () => { b.disabled = true; $('#nm', c).className = 'msg'; $('#nm', c).textContent = t('nd_ask'); try { await fn(); say(); if (ok) toast(ok); } catch (e) { say(e); } b.disabled = false; }; };
      doing('#bg', '', () => Nodes.file(`fastlane-${name}.json.enc`, Nodes.url(name, 'backup'), $('#bp', c).value));
      doing('#ir', t('nd_rotated'), () => post(Nodes.url(name, 'rotate')));
      doing('#mg', t('nd_moved'), () => post(Nodes.url(name, 'move'), { token: $('#mt', c).value.trim() }));
      $('#iv', c).onclick = async () => { if (await confirmBox(t('nd_revoke_q', name), t('nd_revoke'), true)) { await post(Nodes.url(name, 'revoke')).then(() => toast(t('nd_revoked')), e => toast(e.message, true)); Nodes.refresh(); } };
      if ($('#bf', c)) $('#bf', c).onchange = async e => {
        const f = e.target.files[0], pass = $('#bp', c).value;
        if (!f || !await confirmBox(t('nd_put_q', name), t('nd_put'), true)) return;
        toast(t('nd_ask'));
        await api(Nodes.url(name, 'restore'), { method: 'POST', body: await f.text(), headers: { 'X-Backup-Pass': pass } }).then(() => toast(t('nd_put_ok')), er => toast(er.message, true));
        Nodes.refresh();
      };
      $$('[data-un]', c).forEach(b => b.onclick = () => Nodes.untunnel(name, b.dataset.un));
    } });
  },
  // untunnel: the exit knows its entries as node-NAME, or panel-… for this panel
  async untunnel(exit, client) {
    const entry = client.startsWith('node-') ? client.slice(5) : '';
    const names = entry ? Nodes.find(entry)?.live.hello.exits || [] : (S.ov?.exits || []).map(e => e.name);
    Nodes.form(t('nd_t_un'), `<div class="field"><label for="un">${t('nd_t_name')}</label><select id="un">${names.map(n => `<option ${n === exit ? 'selected' : ''}>${esc(n)}</option>`).join('')}</select></div><p class="hint">${t('nd_t_un_q', esc(exit))}</p>`, t('nd_t_un'),
      m => Nodes.run({ kind: 'untunnel', entry, exit, name: $('#un', m).value }), null, true);
  },
};
