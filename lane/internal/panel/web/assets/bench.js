/* The history of the measurements, below the speed test: which tunnel did best,
   from which internet, and at what time of the day. */
Object.assign(I18N.fa, {
  b_title: 'تاریخچه و مقایسه', b_sub: 'از تست‌های خودکار، مقایسه‌ها و گزارش‌های fastlane probe. همه چیز روی همین سرور می‌ماند.', b_none: 'هنوز چیزی سنجیده نشده. چند دقیقه بعد از روشن‌شدن تانل‌ها، یا بعد از یک مقایسه، اینجا پر می‌شود.',
  b_country: 'کشور', b_country_hint: 'برای مقایسه‌ی کشورها در تاریخچه؛ خودتان مشخص می‌کنید.', b_isp: 'اینترنت', b_all: 'همه', b_noisp: 'بی‌نام', b_days: 'بازه', b_day: '{0} روز', b_hours: 'ساعت‌های روز', b_hours_t: 'ساعت {0}: {1} Mbps', b_auto: 'میانگین دانلود', b_full: 'تست کامل', b_alive: 'در دسترس', b_trend: 'روند',
  b_best: 'برای {0} در {1} بهترین {2} بوده: حدود {3} Mbps.', b_best_now: 'الان {0} در کار است ({1} Mbps).', b_best_is: 'همان است که الان در کار است.', b_this_hour: 'این ساعت‌ها', b_4w: 'چهار هفته‌ی گذشته', b_use: 'رفتن به {0}', b_use_q: 'ترافیک {0} به {1} برود؟ اول سنجیده می‌شود و اگر کار نکند همان قبلی می‌ماند.',
  b_name: 'نام اینترنت این سرور', b_name_hint: 'مثل «مخابرات تهران». فقط برای همین تاریخچه است و جایی فرستاده نمی‌شود.', b_import: 'افزودن گزارش probe', b_import_t: 'فایل fastlane-report.json که کسی از اینترنت دیگری گرفته است.', b_import_isp: 'از کدام اینترنت؟', b_import_isp_h: 'خالی: همان که در گزارش نوشته شده', b_file: 'فایل گزارش', b_added: '{0} تانل اضافه شد', b_csv: 'خروجی CSV', b_clear: 'پاک‌کردن', b_clear_q: 'همه‌ی تاریخچه‌ی سنجش‌ها پاک شود؟', b_badfile: 'این فایل گزارش fastlane probe نیست',
  b_note: 'تست‌های خودکار کوتاه‌اند و عدد تست کامل بیشتر می‌شود؛ برای همین جدا نشان داده می‌شوند. ساعت‌ها به وقت مرورگر شماست.',
});
Object.assign(I18N.en, {
  b_title: 'History and comparison', b_sub: 'From the automatic tests, the comparisons and reports of fastlane probe. Everything stays on this server.', b_none: 'Nothing is measured yet. This fills some minutes after the tunnels are up, or after a comparison.',
  b_country: 'Country', b_country_hint: 'To compare countries in the history; you say which it is.', b_isp: 'Internet', b_all: 'All', b_noisp: 'no name', b_days: 'Time', b_day: '{0} days', b_hours: 'Hours of the day', b_hours_t: '{0}:00: {1} Mbps', b_auto: 'Mean download', b_full: 'Full test', b_alive: 'Available', b_trend: 'Trend',
  b_best: 'For {0}, {2} did best in {1}: about {3} Mbps.', b_best_now: '{0} is in use now ({1} Mbps).', b_best_is: 'It is the one in use.', b_this_hour: 'these hours', b_4w: 'the last four weeks', b_use: 'Switch to {0}', b_use_q: 'Move the traffic of {0} to {1}? It is measured first, and if it does not work the old one stays.',
  b_name: 'Name of this server\'s internet', b_name_hint: 'Like "TCI Tehran". Only for this history; it is not sent anywhere.', b_import: 'Add a probe report', b_import_t: 'The file fastlane-report.json that somebody made from another internet.', b_import_isp: 'From which internet?', b_import_isp_h: 'Empty: what the report says', b_file: 'Report file', b_added: '{0} tunnels added', b_csv: 'Export CSV', b_clear: 'Clear', b_clear_q: 'Clear the whole history of measurements?', b_badfile: 'This file is not a report of fastlane probe',
  b_note: 'Automatic tests are short, and a full test gives a higher number: so they are shown apart. Hours are in your browser\'s time.',
});

const COUNTRIES = 'AE AM AT AU AZ BE BG BR CA CH CN CY CZ DE DK EE ES FI FR GB GE GR HK HU IE IN IQ IR IS IT JP KR KZ LT LU LV MD NL NO OM PL PT QA RO RS RU SE SG SI SK TR UA US UZ VN ZA'.split(' ');
function countryName(cc) {
  try { return new Intl.DisplayNames([LANG], { type: 'region' }).of(cc); } catch (e) { return cc; }
}
function countryOptions(cur) {
  const l = cur && !COUNTRIES.includes(cur) ? [cur, ...COUNTRIES] : COUNTRIES;
  return `<option value="">—</option>` + l.map(c => [c, countryName(c)]).sort((a, b) => a[1].localeCompare(b[1], LANG)).map(([c, n]) => `<option value="${esc(c)}" ${c === cur ? 'selected' : ''}>${esc(n)}</option>`).join('');
}

const Bench = {
  data: null, days: 7, isp: '*', country: '', exit: '', at: 0,
  enter() { Bench.load(); },
  async load() {
    Bench.at = Date.now();
    const q = `days=${Bench.days}&tz=${-new Date().getTimezoneOffset()}` + (Bench.isp === '*' ? '' : '&isp=' + encodeURIComponent(Bench.isp));
    try { Bench.data = await api('bench?' + q); if (S.page === 'speed') paint(); } catch (e) {}
  },
  rows: () => (Bench.data?.rows || []).filter(r => (!Bench.exit || r.exit === Bench.exit) && (!Bench.country || exitByName(r.exit)?.country === Bench.country)),
  ispName: v => (v ? esc(v) : `<span class="faint">${t('b_noisp')}</span>`),
  hours(r, top) {
    const v = r.hours, w = (LANG === 'fa' ? 'fa' : 'en');
    if (!v.some(x => x >= 0)) return '—';
    return `<svg class="hours" viewBox="0 0 96 18" role="img" aria-label="${w === 'fa' ? 'ساعت‌ها' : 'hours'}">${v.map((x, h) => `<rect x="${h * 4}" y="${h === new Date().getHours() ? 0 : 3}" width="3.4" height="${h === new Date().getHours() ? 18 : 12}" rx="1" ${x < 0 ? 'class="no"' : `style="opacity:${(.18 + .82 * Math.min(1, x / (top || 1))).toFixed(2)}"`}><title>${esc(t('b_hours_t', h, x < 0 ? '—' : fmtN(x)))}</title></rect>`).join('')}</svg>`;
  },
  html() {
    if (!S.ov.exits.length) return '';
    if (Date.now() - Bench.at > 60000) Bench.load();
    const d = Bench.data, admin = (S.ov.role || 'admin') === 'admin';
    const ccs = [...new Set(S.ov.exits.map(e => e.country).filter(Boolean))];
    const sel = (id, label, opts, cur) => `<div class="field"><label for="${id}">${label}</label><select id="${id}">${opts.map(([v, n]) => `<option value="${esc(v)}" ${String(v) === String(cur) ? 'selected' : ''}>${esc(n)}</option>`).join('')}</select></div>`;
    let h = `<section class="panel bench" style="margin-top:20px"><header><h2>${t('b_title')}</h2><span class="sp"></span>${admin ? `<button class="btn sm" id="bimp">${icon('plus')}${t('b_import')}</button>` : ''}</header><div class="body">
      <p class="hint" style="margin-top:0">${t('b_sub')}</p>`;
    if (!d) return h + `<p class="mute">${t('loading')}</p></div></section>`;
    h += d.advice.map(a => {
      const e = exitByName(a.exit), here = a.now;
      return `<div class="advice" style="--c:${routeVar(a.exit)}"><p>${esc(t('b_best', exitLabel(e), t(a.hourly ? 'b_this_hour' : 'b_4w'), a.carrier, fmtN(a.down_mbps)))} <span class="mute">${here ? (a.now_mbps ? esc(t('b_best_now', here, fmtN(a.now_mbps))) : '') : t('b_best_is')}</span></p>${here && admin ? `<button class="btn sm" data-buse="${esc(a.exit)}" data-c="${esc(a.carrier)}">${esc(t('b_use', a.carrier))}</button>` : ''}</div>`;
    }).join('');
    h += `<div class="form filters">${sel('bx', t('exit_l'), [['', t('b_all')], ...S.ov.exits.map(e => [e.name, exitLabel(e)])], Bench.exit)}
      ${ccs.length ? sel('bcc', t('b_country'), [['', t('b_all')], ...ccs.map(c => [c, countryName(c)])], Bench.country) : ''}
      ${sel('bi', t('b_isp'), [['*', t('b_all')], ...d.isps.map(v => [v, v || t('b_noisp')])], Bench.isp)}
      ${sel('bd', t('b_days'), [1, 7, 30, 90, 180].map(n => [n, t('b_day', n)]), Bench.days)}</div>`;
    const rows = Bench.rows();
    if (!rows.length) h += `<p class="mute">${t('b_none')}</p>`;
    else {
      const many = !Bench.exit && new Set(rows.map(r => r.exit)).size > 1, isps = new Set(rows.map(r => r.isp)).size > 1 || rows[0].isp;
      const speed = r => (r.tests ? r.down_mbps : r.full_down);
      const top = Math.max(1e-9, ...rows.map(speed)), htop = Math.max(1e-9, ...rows.flatMap(r => r.hours));
      h += `<div class="scroll"><table class="tbl"><thead><tr><th>${t('carrier')}</th>${isps ? `<th>${t('b_isp')}</th>` : ''}<th>${t('b_auto')}</th><th>${t('b_hours')}</th><th>${t('b_trend')}</th><th>${t('rtt')}</th><th>${t('loss')}</th><th>${t('b_alive')}</th><th>${t('b_full')} ↓ / ↑</th></tr></thead><tbody>${rows.map(r => {
        const e = exitByName(r.exit), act = e?.active === r.carrier;
        return `<tr><td><span class="swatch" style="background:${routeVar(r.exit)}"></span> <b class="ltr">${esc(r.carrier)}</b>${act ? ` <span class="tag ok">${t('lg_use')}</span>` : ''}${many ? `<br><span class="faint">${esc(exitLabel(e) || r.exit)}${e?.country && countryName(e.country) !== exitLabel(e) ? ', ' + esc(countryName(e.country)) : ''}</span>` : ''}</td>${isps ? `<td>${Bench.ispName(r.isp)}</td>` : ''}
          <td style="min-width:130px"><span class="num">${r.tests ? fmtN(r.down_mbps) + ' Mbps' : '—'}</span>${speed(r) ? `<div class="bar"><i style="width:${100 * speed(r) / top}%;background:${routeVar(r.exit)}"></i></div>` : ''}</td>
          <td>${Bench.hours(r, htop)}</td><td style="min-width:90px">${r.days.length > 1 ? sparkline(r.days.map(x => ({ t: x.t, avg: x.down })), routeVar(r.exit), 26) : '—'}</td>
          <td class="num">${r.rtt_ms ? fmtN(r.rtt_ms, 0) + ' ms' : '—'}</td><td class="num">${fmtN(r.loss_pct, 1)}%</td><td class="num">${r.alive_pct < 0 ? '—' : fmtN(r.alive_pct, r.alive_pct > 99.94 ? 0 : 1) + '%'}</td>
          <td class="num">${r.full ? fmtN(r.full_down) + ' / ' + fmtN(r.full_up) : '—'}</td></tr>`;
      }).join('')}</tbody></table></div><p class="hint">${t('b_note')}</p>`;
    }
    if (admin) h += `<div class="form bfoot"><div class="field"><label for="bname">${t('b_name')}</label><div class="inline"><input type="text" id="bname" maxlength="40" value="${esc(d.isp || '')}"><button class="btn" id="bsave">${t('save')}</button></div><span class="hint">${t('b_name_hint')}</span></div>
      <div class="inline">${rows.length ? `<button class="btn sm" id="bcsv">${t('b_csv')}</button><button class="btn sm danger" id="bclr">${t('b_clear')}</button>` : ''}</div></div>`;
    return h + '</div></section>';
  },
  bind(root) {
    const on = (s, k, reload) => { const el = $(s, root); if (el) el.onchange = () => { Bench[k] = el.value; if (reload) Bench.load(); paint(true); }; };
    on('#bx', 'exit'); on('#bcc', 'country'); on('#bi', 'isp', true); on('#bd', 'days', true);
    const click = (s, f) => { const el = $(s, root); if (el) el.onclick = f; };
    click('#bimp', Bench.importModal);
    click('#bcsv', Bench.csv);
    click('#bsave', () => act(async () => { await post('bench/isp', { isp: $('#bname', root).value }); Bench.load(); }, t('saved')));
    click('#bclr', async () => { if (await confirmBox(t('b_clear_q'), t('b_clear'), true)) act(async () => { await post('bench/clear'); Bench.load(); }, t('saved')); });
    $$('[data-buse]', root).forEach(b => b.onclick = async () => {
      const x = b.dataset.buse, c = b.dataset.c;
      if (!await confirmBox(t('b_use_q', exitLabel(exitByName(x)), c), esc(t('b_use', c)))) return;
      toast(t('sw_try'));
      await act(() => post(`exits/${encodeURIComponent(x)}/switch`, { carrier: c }), t('sw_done', c));
      Bench.load();
    });
  },
  importModal() {
    modal(`<h2>${t('b_import')}</h2><p>${t('b_import_t')}</p><div class="form">
      <div class="field"><label for="bf">${t('b_file')}</label><input type="file" id="bf" accept=".json,application/json"></div>
      <div class="field"><label for="bfi">${t('b_import_isp')}</label><input type="text" id="bfi" maxlength="40"><span class="hint">${t('b_import_isp_h')}</span></div><span class="msg" id="bfm"></span></div>
      <div class="foot"><button class="btn" id="bfx">${t('cancel')}</button><button class="btn pri" id="bfy">${t('b_import')}</button></div>`, m => {
      const say = x => { $('#bfm', m).className = 'msg err'; $('#bfm', m).textContent = x; };
      $('#bfx', m).onclick = closeOverlay;
      $('#bfy', m).onclick = async () => {
        const f = $('#bf', m).files[0];
        if (!f) return say(t('b_file'));
        let report;
        try { if (f.size > 400e3) throw 0; report = JSON.parse(await f.text()); } catch (e) { return say(t('b_badfile')); }
        try { const r = await post('bench/import', { isp: $('#bfi', m).value, report }); closeOverlay(); toast(t('b_added', r.carriers)); Bench.isp = '*'; Bench.load(); } catch (e) { say(e.message); }
      };
    });
  },
  csv() {
    // a cell that a spreadsheet would take for a formula is made text
    const cell = v => { v = String(v ?? ''); if (/^[=+\-@\t\r]/.test(v) && isNaN(v)) v = "'" + v; return /[",\n]/.test(v) ? `"${v.replace(/"/g, '""')}"` : v; };
    const cols = ['exit', 'country', 'carrier', 'isp', 'tests', 'down_mbps', 'full', 'full_down', 'full_up', 'rtt_ms', 'loss_pct', 'alive_pct'];
    const n = v => (typeof v === 'number' ? Math.round(v * 100) / 100 : v);
    const text = [cols.join(','), ...Bench.rows().map(r => cols.map(c => cell(c === 'country' ? exitByName(r.exit)?.country : c === 'alive_pct' && r[c] < 0 ? '' : n(r[c]))).join(','))].join('\n');
    const a = document.createElement('a');
    a.href = URL.createObjectURL(new Blob(['\ufeff' + text + '\n'], { type: 'text/csv' }));
    a.download = 'fastlane-measurements.csv';
    a.click();
    setTimeout(() => URL.revokeObjectURL(a.href), 5000);
  },
};
