/* What needs attention, and the doctor of this server with its repairs. */
Object.assign(I18N.fa, {
  health: 'سلامت و هشدارها', health_sub: 'آنچه الان باید به آن رسیدگی شود، و بررسی و تعمیر خود این سرور.',
  al_title: 'هشدارها', al_none: 'هیچ چیزی به رسیدگی نیاز ندارد.', al_bell: '{0} هشدار', al_go: 'رسیدگی',
  hc_title: 'بررسی این سرور', hc_run: 'بررسی دوباره', hc_wait: 'در حال بررسی…', hc_ok: '{0} مورد سالم', hc_bad: '{0} خراب', hc_warn: '{0} قابل توجه', hc_at: 'آخرین بررسی', hc_fix: 'کار دستی',
  rp_title: 'تعمیر', rp_none: 'چیزی که خود پنل بتواند تعمیر کند پیدا نشد.', rp_sub: 'فقط همین کارها انجام می‌شود. هیچ برنامه‌ی دیگری متوقف، هیچ فایلی حذف و هیچ فایروالی باز نمی‌شود.',
  rp_do: 'تعمیر {0} مورد', rp_cuts: 'تانل‌ها چند ثانیه قطع می‌شوند', rp_q: 'این کارها روی سرور انجام شود؟', rp_log: 'گزارش تعمیر', rp_last: 'آخرین تعمیر', rp_run: 'در حال تعمیر… اگر سرویس دوباره راه بیفتد، پنل چند ثانیه قطع می‌شود و باید دوباره وارد شوید.', rp_done: 'تعمیر تمام شد', rp_part: 'همه چیز تعمیر نشد؛ گزارش را ببینید',
  rp_packages: 'نصب بسته‌ی سیستمی لازم با apt', rp_module: 'بارگذاری ماژول کرنل (و نصب بسته‌ی آن، اگر لازم باشد)', rp_config: 'برگرداندن آخرین کانفیگ سالم؛ کانفیگ خراب نگه داشته می‌شود',
  rp_perms: 'فایل کانفیگ فقط برای root خواندنی شود', rp_clock: 'تنظیم خودکار ساعت (NTP)', 'rp_panel-port': 'بردن پنل به یک پورت آزاد؛ برنامه‌ی دیگری پورتش را گرفته. آدرس پنل عوض می‌شود',
  rp_unit: 'نصب سرویس systemd همین نسخه؛ اگر با آن بالا نماند، قبلی برمی‌گردد', rp_enable: 'روشن‌شدن سرویس با روشن‌شدن سرور', rp_forwarding: 'روشن‌کردن عبور بسته‌ها در کرنل',
  rp_nat: 'برگرداندن قانون ترجمه‌ی آدرس (NAT)', rp_route: 'برگرداندن مسیرهای داخل تانل', rp_restart: 'راه‌اندازی دوباره‌ی سرویس',
});
Object.assign(I18N.en, {
  health: 'Health and alerts', health_sub: 'What needs attention now, and the check and repair of this server.',
  al_title: 'Alerts', al_none: 'Nothing needs attention.', al_bell: '{0} alerts', al_go: 'Take care of it',
  hc_title: 'Check of this server', hc_run: 'Check again', hc_wait: 'Checking…', hc_ok: '{0} fine', hc_bad: '{0} broken', hc_warn: '{0} to look at', hc_at: 'Last check', hc_fix: 'By hand',
  rp_title: 'Repair', rp_none: 'Nothing was found that the panel can repair by itself.', rp_sub: 'Only these steps are done. No other program is stopped, no file deleted, no firewall opened.',
  rp_do: 'Repair {0}', rp_cuts: 'cuts the tunnels for some seconds', rp_q: 'Do this on the server?', rp_log: 'Repair log', rp_last: 'Last repair', rp_run: 'Repairing… If the service restarts, the panel is away for some seconds and you sign in again.', rp_done: 'The repair is done', rp_part: 'Not everything is repaired; see the log',
  rp_packages: 'Install the missing system package with apt', rp_module: 'Load the kernel module (and install its package if need be)', rp_config: 'Put back the last good config; the broken one is kept',
  rp_perms: 'Make the config readable by root only', rp_clock: 'Keep the clock in time (NTP)', 'rp_panel-port': 'Move the panel to a free port; another program has its port. The panel\'s address changes',
  rp_unit: 'Install the systemd unit of this version; the old one comes back if the service does not stay up', rp_enable: 'Start the service at boot', rp_forwarding: 'Let the kernel forward packets',
  rp_nat: 'Put back the address translation rule', rp_route: 'Put back the routes into the tunnel', rp_restart: 'Restart the service',
});

const Health = {
  alerts: null, data: null, err: '', busy: false, log: null, off: new Set(), timer: null,
  enter() { Health.loadAlerts(); if (!Health.data) Health.check(); Health.loadLog(); },
  async loadAlerts() {
    Health.alertsAt = Date.now();
    try { Health.alerts = await api('alerts'); if (S.page === 'health') paint(); } catch (e) {}
  },
  async loadLog() {
    try { Health.log = await api('health/log'); if (Health.log.running) Health.watch(null); else if (S.page === 'health') paint(); } catch (e) {}
  },
  async check(fresh) {
    if (Health.busy) return;
    Health.busy = true; Health.err = '';
    if (S.page === 'health') paint(true);
    try { Health.data = await api('health' + (fresh ? '?fresh=1' : '')); } catch (e) { Health.err = e.message; }
    Health.busy = false;
    if (S.page === 'health') paint(true);
  },
  find: () => (Health.data?.report.checks || []),
  chosen: () => (Health.data?.repairs || []).filter(a => !Health.off.has(a.id)),
  html() {
    if (Date.now() - (Health.alertsAt || 0) > 10000) Health.loadAlerts();
    const admin = (S.ov?.role || 'admin') === 'admin', al = Health.alerts, d = Health.data, L = Health.log;
    const lvl = { bad: 'bad', warn: 'warn', info: 'none', ok: 'ok' };
    let h = head(t('health'), t('health_sub'));
    h += `<section class="panel"><header><h2>${t('al_title')}</h2></header><div class="body">${!al ? `<p class="mute" style="margin:0">${t('loading')}</p>` : !al.length ? `<p class="mute" style="margin:0">${t('al_none')}</p>` :
      `<ul class="timeline alerts">${al.map(a => `<li>${signal(a.level !== 'bad', lvl[a.level])}<span>${esc(LANG === 'fa' ? a.text_fa : a.text)}</span><a class="btn sm ghost" href="#/${esc(a.page)}">${t(PAGES.includes(a.page) ? a.page : 'details')}</a></li>`).join('')}</ul>`}</div></section>`;
    h += `<section class="panel" style="margin-top:20px"><header><h2>${t('hc_title')}</h2><span class="sp"></span>${d ? `<span class="faint">${t('hc_at')} <span class="num">${timeStr(d.at)}</span></span>` : ''}<button class="btn sm" id="hcrun" ${Health.busy ? 'disabled' : ''}>${icon('restart')}${t(Health.busy ? 'hc_wait' : 'hc_run')}</button></header><div class="body">`;
    if (Health.err) h += `<p class="msg err">${esc(Health.err)}</p>`;
    if (d) {
      const f = Health.find(), n = k => f.filter(x => x.level === k).length;
      const line = x => `<li>${signal(x.level !== 'bad', lvl[x.level])}<span><span dir="ltr" class="found">${esc(x.text)}</span>${x.repair && LANG === 'fa' ? `<small>${t('rp_title')}: ${t('rp_' + x.repair)}</small>` : ''}${x.fix && !x.repair ? `<small>${t('hc_fix')}: <span class="ltr">${esc(x.fix)}</span></small>` : ''}</span></li>`;
      const bad = f.filter(x => x.level !== 'ok').sort((a, b) => (a.level === 'bad' ? 0 : 1) - (b.level === 'bad' ? 0 : 1));
      h += `<p class="tags"><span class="tag ${n('bad') ? 'bad' : ''}">${t('hc_bad', n('bad'))}</span><span class="tag ${n('warn') ? 'warn' : ''}">${t('hc_warn', n('warn'))}</span><span class="tag ok">${t('hc_ok', n('ok'))}</span></p>
        ${bad.length ? `<ul class="timeline">${bad.map(line).join('')}</ul>` : ''}<details id="hcok" ${Health.openOk ? 'open' : ''}><summary>${t('hc_ok', n('ok'))}</summary><ul class="timeline">${f.filter(x => x.level === 'ok').map(line).join('')}</ul></details>`;
    } else if (!Health.err) h += `<p class="mute" style="margin:0">${t('hc_wait')}</p>`;
    h += '</div></section>';
    if (d && admin) {
      const c = Health.chosen();
      h += `<section class="panel" style="margin-top:20px"><header><h2>${t('rp_title')}</h2></header><div class="body">${!d.repairs.length ? `<p class="mute" style="margin:0">${t('rp_none')}</p>` : `<p class="hint" style="margin-top:0">${t('rp_sub')}</p>
        <div class="repairs">${d.repairs.map(a => `<label><input type="checkbox" data-rp="${esc(a.id)}" ${Health.off.has(a.id) ? '' : 'checked'}><span>${t('rp_' + a.id)}${a.cuts ? ` <span class="tag warn">${t('rp_cuts')}</span>` : ''}</span></label>`).join('')}</div>
        <button class="btn pri" id="rpgo" ${!c.length || L?.running ? 'disabled' : ''}>${t('rp_do', c.length)}</button>`}
        ${L?.running ? `<p class="msg">${t('rp_run')}</p>` : ''}${L?.lines.length ? `<h3 class="sm">${t(L.running ? 'rp_log' : 'rp_last')}</h3><pre class="ulog ltr">${esc(L.lines.join('\n'))}</pre>` : ''}</div></section>`;
    }
    return h;
  },
  bind(root) {
    $('#hcrun', root).onclick = () => Health.check(true);
    const ok = $('#hcok', root);
    if (ok) ok.ontoggle = () => { Health.openOk = ok.open; };
    $$('[data-rp]', root).forEach(b => b.onchange = () => { if (b.checked) Health.off.delete(b.dataset.rp); else Health.off.add(b.dataset.rp); paint(true); });
    if ($('#rpgo', root)) $('#rpgo', root).onclick = Health.ask;
  },
  ask() {
    const c = Health.chosen();
    modal(`<h2>${t('rp_q')}</h2><ul class="plan">${c.map(a => `<li>${t('rp_' + a.id)}${a.cuts ? ` <span class="tag warn">${t('rp_cuts')}</span>` : ''}${Health.find().filter(f => f.repair === a.id).map(f => `<small dir="ltr">${esc(f.text)}</small>`).join('')}</li>`).join('')}</ul>
      <div class="foot"><button class="btn" id="rpn">${t('cancel')}</button><button class="btn pri" id="rpy">${t('rp_do', c.length)}</button></div>`, m => {
      $('#rpn', m).onclick = closeOverlay;
      $('#rpy', m).onclick = async () => {
        closeOverlay();
        const old = (Health.log?.lines || [])[0];
        try { await post('health/repair', { repairs: c.map(a => a.id), accept: true }); } catch (e) { return toast(e.message, true); }
        Health.log = { lines: [], running: true };
        paint(true);
        Health.watch(old || null);
      };
    });
  },
  // Follow the log until the session is over. old is the first line of the one
  // before, which is still there until the new one begins.
  watch(old) {
    clearInterval(Health.timer);
    const t0 = Date.now();
    Health.timer = setInterval(async () => {
      if ($('#lf') || Date.now() - t0 > 600e3) return clearInterval(Health.timer); // signed out: the page asks again after signing in
      let l;
      try { l = await api('health/log'); } catch (e) { return; } // the service restarts
      if (!l.running && l.lines[0] === old && Date.now() - t0 < 20e3) return;
      Health.log = l;
      if (l.running) { if (S.page === 'health') paint(); return; }
      clearInterval(Health.timer);
      const good = / END ok$/.test(l.lines.at(-1) || '');
      toast(t(good ? 'rp_done' : 'rp_part'), !good);
      Health.check(true); Health.loadAlerts();
    }, 1500);
  },
};
