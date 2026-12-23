'use strict';
/* Pages of the FastLane panel. Each has html() and optionally bind(root) and enter(). */

const head = (title, sub, acts = '') => `<div class="pagehead"><div><h1>${title}</h1>${sub ? `<p>${sub}</p>` : ''}</div>${acts ? `<div class="acts">${acts}</div>` : ''}</div>`;
const healthDot = h => ({ ok: 'ok', degraded: 'warn', down: 'bad' }[h] || '');
const healthText = e => e.closed === 'quota' ? t('h_quota') : t('h_' + e.health);
const dirRTL = () => document.documentElement.dir === 'rtl';

/* ================================================================= dashboard */
const Dash = {
  hist: null, histAt: 0,
  enter() { Dash.load(); },
  async load() {
    try {
      Dash.hist = await api('history?range=1h&keys=tun.rx,tun.tx');
      Dash.histAt = Date.now();
      if (S.page === 'dash') paint();
    } catch (e) {}
  },
  html() {
    const ov = S.ov, n = ov.node || {};
    if (Date.now() - Dash.histAt > 30000) { Dash.histAt = Date.now(); Dash.load(); }
    const upd = S.update?.available ? `<div class="banner">${icon('down')}<span>${t('update_avail', esc(S.update.latest))}</span><a class="btn sm" href="#/settings" data-sec="system">${t('details')}</a></div>` : '';
    const healthy = ov.exits.filter(e => e.health === 'ok' || e.health === 'degraded').length;
    const rtts = (ov.rtt_hour || []).map(p => p.avg);
    const cur = ov.exits.filter(e => e.health === 'ok' || e.health === 'degraded').map(e => (e.carriers || []).find(c => c.name === e.active)?.rtt_ms || 0).filter(v => v > 0);
    const avgPing = cur.length ? cur.reduce((a, b) => a + b, 0) / cur.length : 0;
    const memPct = n.mem_total ? 100 * n.mem_used / n.mem_total : 0;
    const lvl = v => v > 90 ? 'bad' : v > 70 ? 'warn' : '';
    const h = Dash.hist;
    return `${upd}${head(t('dash'), t('dash_sub'), `<button class="btn pri" id="addExit">${icon('plus')}${t('add_exit')}</button>`)}
    <section class="panel" aria-label="${t('dash')}">
      ${ov.exits.length ? `<div class="routemap">${routeMap(ov)}</div>` : `<div class="empty"><h3>${t('no_exits_title')}</h3><div>${t('no_exits')}</div><button class="btn pri" id="addExit2">${icon('plus')}${t('add_exit')}</button></div>`}
      <div class="readouts">
        <div><div class="lbl">${t('cpu')}</div><div class="val num">${fmtN(n.cpu || 0, 0)}<small>%</small></div>
          <div class="sub">${t('busiest_core')} <span class="num">${fmtN(n.top_core || 0, 0)}%</span> · ${n.cores || '?'} cores</div>
          <div class="meter"><i class="${lvl(n.cpu)}" style="width:${Math.min(100, n.cpu || 0)}%"></i></div></div>
        <div><div class="lbl">${t('memory')}</div><div class="val num">${fmtN(memPct, 0)}<small>%</small></div>
          <div class="sub"><span class="num">${Bt(n.mem_used)} / ${Bt(n.mem_total)}</span></div>
          <div class="meter"><i class="${lvl(memPct)}" style="width:${memPct}%"></i></div></div>
        <div><div class="lbl">${t('ping')}</div><div class="val num">${avgPing ? fmtN(avgPing, 0) : '—'}<small>${t('ms')}</small></div>
          <div class="sub">${rtts.length ? `${t('min')} <span class="num">${fmtN(Math.min(...rtts), 0)}</span> · ${t('max')} <span class="num">${fmtN(Math.max(...rtts), 0)}</span> ${t('ms')}` : '&nbsp;'}</div>
          ${sparkline(ov.rtt_hour, 'var(--text)', 30)}</div>
        <div><div class="lbl">${t('nic')} <span class="faint ltr">${esc(n.iface || '')}</span></div>
          <div class="val" style="font-size:18px;line-height:1.5">↓ ${R(n.rx_bps)}<br>↑ ${R(n.tx_bps)}</div>
          <div class="sub">${t('today')} <span class="num">${Bt((ov.nic_today?.rx || 0) + (ov.nic_today?.tx || 0))}</span> · ${t('month')} <span class="num">${Bt((ov.nic_month?.rx || 0) + (ov.nic_month?.tx || 0))}</span></div></div>
      </div>
    </section>
    <div class="split" style="margin-top:16px">
      <section class="panel"><header><h2>${t('traffic_hour')}</h2><span class="sp"></span>
        <div class="legend"><span><i class="swatch" style="background:var(--r0)"></i>${t('down')}</span><span><i class="swatch" style="background:var(--r1)"></i>${t('up')}</span></div></header>
        <div class="body">${h ? lineChart([{ name: t('down'), color: 'var(--r0)', points: h['tun.rx']?.points || [] }, { name: t('up'), color: 'var(--r1)', points: h['tun.tx']?.points || [] }], { step: h['tun.rx']?.step || 10, height: 200 }) : ''}</div></section>
      <section class="panel"><header><h2>${t('server')}</h2></header><div class="body">
        <dl class="kv">
          <dt>${t('server')}</dt><dd><b class="ltr">${esc(n.host || '')}</b> <span class="mute ltr">${esc(n.ip || '')}</span></dd>
          <dt>${t('healthy')}</dt><dd class="num">${healthy} / ${ov.exits.length}</dd>
          <dt>${t('forwarded')}</dt><dd class="num">${ov.forwards.length}</dd>
          <dt>${t('uptime')}</dt><dd class="num">${dur(n.uptime)}</dd>
          <dt>${t('service_uptime')}</dt><dd class="num">${dur(ov.service_uptime)}</dd>
          <dt>${t('bbr')}</dt><dd>${n.bbr ? `<span class="tag ok">${t('on')}</span>` : `<a class="tag warn" href="#/settings" data-sec="system">${t('off')}</a>`}</dd>
          ${ov.dns ? `<dt>DNS</dt><dd><span class="ltr">${esc(ov.dns.record)} → ${esc(ov.dns.current || '…')}</span>${ov.dns.last_error ? ` <span class="tag bad" title="${esc(ov.dns.last_error)}">${t('failed')}</span>` : (ov.dns.down || []).length ? ` <span class="tag warn ltr">${t('h_down')}: ${ov.dns.down.map(esc).join(', ')}</span>` : ''}</dd>` : ''}
          <dt>${t('kernel')}</dt><dd class="ltr mute">${esc(n.kernel || '')}</dd>
          <dt>${t('version')}</dt><dd class="ltr mute">${esc(ov.version || '')}</dd>
        </dl>
      </div></section>
    </div>
    <section class="panel" style="margin-top:16px"><header><h2>${t('events')}</h2></header><div class="body">${eventList(ov.events, 8)}</div></section>`;
  },
  bind(root) {
    $$('#addExit,#addExit2', root).forEach(b => b.onclick = addExitModal);
    $$('g.exit', root).forEach(g => { g.onclick = () => exitDrawer(g.dataset.exit); g.onkeydown = e => { if (e.key === 'Enter' || e.key === ' ') { e.preventDefault(); exitDrawer(g.dataset.exit); } }; });
    $$('[data-sec]', root).forEach(a => a.addEventListener('click', () => { Settings.sec = a.dataset.sec; }));
    bindCharts(root);
  },
};

function eventList(evs, n) {
  evs = (evs || []).slice(-n).reverse();
  if (!evs.length) return `<p class="mute" style="margin:0">${t('no_events')}</p>`;
  return `<ul class="timeline">${evs.map(e => {
    const cls = { down: 'bad', quota: 'bad', expired: 'bad', off: 'bad', up: 'ok', open: 'ok', on: 'ok', paused: 'warn' }[e.to] || '';
    return `<li><span class="dot ${cls}"></span><span>${esc(LANG === 'fa' && e.text_fa ? e.text_fa : e.text)}</span><time>${ago(e.at)}</time></li>`;
  }).join('')}</ul>`;
}

/* The route map: this server on one side, every exit on the other, one line
   per exit in its route colour; thickness follows its live traffic. */
function routeMap(ov) {
  return fitBox('rmap', W => drawRouteMap(ov, W), 1000);
}
function drawRouteMap(ov, W) {
  const ex = ov.exits;
  const small = W < 640, rowH = 66, H = Math.max(small ? 200 : 230, ex.length * rowH + 50);
  const rtl = dirRTL();
  const inset = small ? 22 : 150, lab = small ? 190 : 290;
  const srcX = rtl ? W - inset : inset, dstX = rtl ? lab : W - lab, cy = H / 2;
  const maxRate = Math.max(1e6, ...ex.map(e => e.rx_bps + e.tx_bps));
  const anchorOut = rtl ? 'end' : 'start';
  let paths = '', nodes = '';
  ex.forEach((e, i) => {
    const y = 40 + i * rowH + (H - 80 - (ex.length - 1) * rowH) / 2;
    const col = `var(--r${i % 6})`;
    const rate = e.rx_bps + e.tx_bps;
    const w = e.health === 'off' ? 2 : 2.5 + 20 * Math.sqrt(rate / maxRate);
    const down = e.health === 'down' || e.health === 'off';
    const mx = (srcX + dstX) / 2;
    const d = `M${srcX},${cy} C${mx},${cy} ${mx},${y} ${dstX},${y}`;
    paths += `<path class="flow${down ? ' down' : ''}" d="${d}" stroke="${col}" stroke-width="${w.toFixed(1)}" opacity="${e.health === 'off' ? .35 : .9}"/>`;
    if (!down && rate > 2e4) paths += `<path class="pulse" d="${d}" stroke="var(--bg)" stroke-width="${Math.max(1.2, w / 3).toFixed(1)}"/>`;
    const carrier = e.active || '—';
    const lx = rtl ? dstX - 18 : dstX + 18;
    const state = e.health === 'ok' ? '' : ` · ${healthText(e)}`;
    nodes += `<g class="exit" data-exit="${esc(e.name)}" tabindex="0" role="button" aria-label="${esc(exitLabel(e))}">
      <rect x="${rtl ? 20 : dstX}" y="${y - 28}" width="${rtl ? dstX - 20 : W - 20 - dstX}" height="56" rx="10" fill="transparent" stroke="transparent"/>
      <circle cx="${dstX}" cy="${y}" r="7" fill="var(--surface)" stroke="${col}" stroke-width="3"/>
      <text class="exit-name" x="${lx}" y="${y - 4}" text-anchor="${anchorOut}">${esc(exitLabel(e))}<tspan class="sub" dx="8">${esc(carrier)}${esc(state)}</tspan></text>
      <text class="rate" x="${lx}" y="${y + 16}" text-anchor="${anchorOut}">↓ ${esc(Rt(e.rx_bps))}   ↑ ${esc(Rt(e.tx_bps))}${!small && e.health !== 'off' && (e.carriers || []).find(c => c.name === e.active)?.rtt_ms ? `   ${fmtN(e.carriers.find(c => c.name === e.active).rtt_ms, 0)} ms` : ''}</text>
    </g>`;
  });
  const total = ex.reduce((a, e) => a + e.rx_bps + e.tx_bps, 0);
  const n = ov.node || {};
  const sx = small ? (rtl ? srcX + 13 : srcX - 13) : rtl ? srcX + 26 : srcX - 26;
  const sa = small ? (rtl ? 'end' : 'start') : rtl ? 'start' : 'end';
  const ly = small ? [cy + 34, cy + 52] : [cy - 4, cy + 15];
  const src = `<circle cx="${srcX}" cy="${cy}" r="13" fill="var(--text)"/><circle cx="${srcX}" cy="${cy}" r="5" fill="var(--bg)"/>
    <text class="node-label" x="${sx}" y="${ly[0]}" text-anchor="${sa}">${esc(n.host || t('this_server'))}</text>
    <text class="sub" x="${sx}" y="${ly[1]}" text-anchor="${sa}">${esc(Rt(total))}</text>`;
  return `<svg viewBox="0 0 ${W} ${H}" style="direction:ltr;height:${H}px" role="img" aria-label="${t('dash_sub')}">${paths}${src}${nodes}</svg>`;
}

/* ================================================================= exits */
const Exits = {
  html() {
    const ex = S.ov.exits;
    let h = head(t('exits'), t('exits_sub'), `<button class="btn pri" id="addExit">${icon('plus')}${t('add_exit')}</button>`);
    if (!ex.length) return h + `<div class="panel empty"><h3>${t('no_exits_title')}</h3><div>${t('no_exits')}</div><button class="btn pri" id="addExit2">${icon('plus')}${t('add_exit')}</button></div>`;
    h += `<div class="exits">${ex.map(exitCard).join('')}</div>`;
    return h;
  },
  bind(root) {
    $$('#addExit,#addExit2', root).forEach(b => b.onclick = addExitModal);
    bindExitActions(root);
  },
};

function exitCard(e) {
  const off = e.health === 'off';
  const act = (e.carriers || []).find(c => c.name === e.active);
  return `<article class="panel exitcard${off ? ' off' : ''}" style="--route:${routeVar(e.name)}">
    <div class="top"><div><h3>${esc(exitLabel(e))}</h3><div class="host"><span class="ltr">${esc(e.host)}</span>${e.label ? ` · <span class="ltr">${esc(e.name)}</span>` : ''}</div></div>
      <div class="state"><span class="dot ${healthDot(e.health)}"></span>${healthText(e)}${act?.up ? ` <span class="mute num">${fmtN(act.rtt_ms, 0)} ms</span>` : ''}</div></div>
    <div class="figs"><div><span>${t('down')}</span><b>${R(e.rx_bps)}</b></div><div><span>${t('up')}</span><b>${R(e.tx_bps)}</b></div><div><span>${t('today')}</span><b>${B(e.today.rx + e.today.tx)}</b></div></div>
    <div class="carriers">${(e.carriers || []).map(c => `<span class="chip${c.name === e.active ? ' active' : ''}" title="${esc(c.proto)}${c.wire ? '/' + esc(c.wire) : ''}"><span class="dot ${c.up ? 'ok' : off ? '' : 'bad'}"></span>${esc(c.name)}</span>`).join('')}</div>
    <div class="carriers" style="margin-top:8px">
      ${e.rate_mbit ? `<span class="tag num">≤ ${e.rate_mbit} Mbps</span>` : ''}
      ${e.quota_gb ? `<span class="tag num">${B(e.month.rx + e.month.tx)} / ${e.quota_gb} GB</span>` : ''}
      ${e.pinned ? `<span class="tag warn">${t('pinned')}: ${esc(e.pinned)}</span>` : ''}
    </div>
    <div class="acts">
      <a class="btn sm" href="#/speed" data-speed="${esc(e.name)}" ${off ? 'aria-disabled="true"' : ''}>${icon('gauge')}${t('test')}</a>
      <button class="btn sm" data-restart="${esc(e.name)}" ${e.disabled ? 'disabled' : ''}>${icon('restart')}${t('restart')}</button>
      <button class="btn sm ${e.disabled ? 'pri' : 'ghost'}" data-power="${esc(e.name)}" data-on="${e.disabled ? 1 : 0}">${icon('power')}${e.disabled ? t('turn_on') : t('turn_off')}</button>
      <span class="sp"></span>
      <button class="btn sm ghost" data-open="${esc(e.name)}">${t('details')}</button>
    </div>
  </article>`;
}

function bindExitActions(root) {
  $$('[data-open]', root).forEach(b => b.onclick = () => exitDrawer(b.dataset.open));
  $$('[data-restart]', root).forEach(b => b.onclick = () => act(() => post(`exits/${encodeURIComponent(b.dataset.restart)}/restart`), t('restart') + ' ✓'));
  $$('[data-power]', root).forEach(b => b.onclick = async () => {
    const on = b.dataset.on === '1';
    if (!on && !(await confirmBox(`${t('turn_off')}: ${exitLabel(exitByName(b.dataset.power))}`, t('turn_off'), true))) return;
    act(() => post(`exits/${encodeURIComponent(b.dataset.power)}/enable`, { on }));
  });
  $$('[data-speed]', root).forEach(a => a.addEventListener('click', () => { Speed.exit = a.dataset.speed; }));
}

function addExitModal() {
  modal(`<h2>${t('add_exit')}</h2><p>${t('no_exits')}</p>
    <form class="form" id="af">
      <div class="field"><label for="ai">${t('invite')}</label><textarea id="ai" required spellcheck="false"></textarea></div>
      <div class="row2"><div class="field"><label for="an">${t('exit_id')}</label><input type="text" id="an" dir="ltr"></div>
      <div class="field"><label for="al">${t('display_name')}</label><input type="text" id="al"></div></div>
      <div class="msg err" id="am"></div>
      <div class="foot"><button type="button" class="btn" id="ac">${t('cancel')}</button><button class="btn pri">${t('add_exit')}</button></div>
    </form>`, m => {
    $('#ac', m).onclick = closeOverlay;
    $('#af', m).onsubmit = async e => {
      e.preventDefault();
      try {
        await post('exits', { invite: $('#ai', m).value.trim(), name: $('#an', m).value.trim(), label: $('#al', m).value.trim() });
        closeOverlay(); toast(t('exit_added')); refresh();
      } catch (er) { $('#am', m).textContent = er.message; }
    };
  });
}

function exitDrawer(name) {
  const e0 = exitByName(name);
  if (!e0) return;
  const dr = drawer(`<span class="swatch" style="background:${routeVar(name)};width:12px;height:12px"></span> ${esc(exitLabel(e0))}`,
    [['ov', t('overview')], ['doc', t('doctor')], ['lim', t('limits')], ['route', t('routing')], ['man', t('manage')]],
    tab => {
      const e = exitByName(name);
      if (!e) return '';
      if (tab === 'ov') return exitOverview(e);
      if (tab === 'doc') return doctorView(e);
      if (tab === 'lim') return `<section class="panel"><div class="body form">
        <p class="mute" style="margin:0">${t('limits_hint')}</p>
        <div class="row2"><div class="field"><label for="lr">${t('rate_cap')}</label><input type="number" id="lr" min="0" step="1" value="${e.rate_mbit || ''}" dir="ltr"></div>
        <div class="field"><label for="lq">${t('quota_month')}</label><input type="number" id="lq" min="0" step="1" value="${e.quota_gb || ''}" dir="ltr">
        <span class="hint">${t('month')}: ${Bt(e.month.rx + e.month.tx)}</span></div></div>
        <div><button class="btn pri" id="ls">${t('save')}</button></div></div></section>`;
      if (tab === 'route') return `<section class="panel"><div class="body form">
        <p class="mute" style="margin:0">${t('routing_hint')}</p>
        <div class="field"><label for="rs">${t('route_from')}</label><input type="text" id="rs" dir="ltr" value="${esc((e.sources || []).join(', '))}" placeholder="10.8.0.0/24"></div>
        <div class="field"><label for="rd">${t('route_to')}</label><input type="text" id="rd" dir="ltr" value="${esc((e.dests || []).join(', '))}"></div>
        <div><button class="btn pri" id="rsv">${t('save')}</button></div></div></section>`;
      return `<section class="panel"><div class="body form">
        <div class="field"><label for="ml">${t('display_name')}</label><input type="text" id="ml" value="${esc(e.label || '')}" placeholder="${esc(e.name)}"><span class="hint">${t('display_hint')}</span></div>
        <div><button class="btn pri" id="mls">${t('save')}</button></div></div></section>
        <section class="panel"><div class="body" style="display:flex;gap:8px;flex-wrap:wrap">
          <button class="btn" data-restart="${esc(e.name)}" ${e.disabled ? 'disabled' : ''}>${icon('restart')}${t('restart')}</button>
          <button class="btn" id="mtest" ${e.health === 'off' ? 'disabled' : ''}>${icon('gauge')}${t('test_all')}</button>
          <button class="btn" data-power="${esc(e.name)}" data-on="${e.disabled ? 1 : 0}">${icon('power')}${e.disabled ? t('turn_on') : t('turn_off')}</button>
          <button class="btn" id="mreset">${t('reset_stats')}</button>
          <span style="flex:1"></span><button class="btn danger" id="mdel">${icon('trash')}${t('remove_exit')}</button></div></section>`;
    }, {
      bind: (c, tab) => {
        const enc = encodeURIComponent(name);
        bindExitActions(c);
        if (tab === 'doc') bindDoctor(c, name);
        if (tab === 'ov') $$('[data-pin]', c).forEach(b => b.onclick = () => act(() => post(`exits/${enc}/pin`, { carrier: b.dataset.pin })));
        if (tab === 'lim') $('#ls', c).onclick = () => act(() => post(`exits/${enc}/limits`, { rate_mbit: +$('#lr', c).value || 0, quota_gb: +$('#lq', c).value || 0 }), t('saved'));
        if (tab === 'route') $('#rsv', c).onclick = () => act(() => post(`exits/${enc}/routing`, { sources: $('#rs', c).value, dests: $('#rd', c).value }), t('saved'));
        if (tab === 'man') {
          $('#mls', c).onclick = () => act(() => post(`exits/${enc}/label`, { label: $('#ml', c).value }), t('saved'));
          $('#mtest', c).onclick = () => act(() => post(`exits/${enc}/test`), t('test_all') + ' ✓');
          $('#mreset', c).onclick = async () => { if (await confirmBox(t('reset_stats_q'), t('reset_stats'))) act(() => post('traffic/reset', { what: 'exit.' + name }), t('saved')); };
          $('#mdel', c).onclick = async () => {
            if (!(await confirmBox(t('remove_exit_q', exitLabel(exitByName(name))), t('remove'), true))) return;
            try { await api(`exits/${enc}`, { method: 'DELETE' }); closeOverlay(); refresh(); } catch (er) { toast(er.message, true); }
          };
        }
      },
    });
  dr.exit = name;
}

/* ---------------------------------------------------------------- doctor */
const DOC = {}; // exit name -> { secs, id, job }
const docPhases = ['ping', 'mtu', 'clock', 'ports', 'route'];

function docChart(j) {
  const s = j.ping.samples || [];
  if (!s.length) return '';
  const n = Math.max(s.length, Math.round(j.secs * 1000 / (j.ping.every_ms || 250)));
  const ok = s.filter(v => v >= 0), hi = Math.max(5, ...ok) * 1.15, W = 600, H = 110;
  const x = i => (i + 0.5) * W / n, y = v => H - 6 - (v / hi) * (H - 14);
  let path = '', pen = false;
  s.forEach((v, i) => { if (v < 0) { pen = false; return; } path += `${pen ? 'L' : 'M'}${x(i).toFixed(1)},${y(v).toFixed(1)}`; pen = true; });
  const lost = s.map((v, i) => v < 0 ? `<line x1="${x(i).toFixed(1)}" x2="${x(i).toFixed(1)}" y1="4" y2="${H - 4}" class="lost"/>` : '').join('');
  return `<svg class="docchart" viewBox="0 0 ${W} ${H}" preserveAspectRatio="none" role="img" aria-label="${t('d_rtt_chart')}">
    <line x1="0" x2="${W}" y1="${y(hi / 1.15 / 2).toFixed(1)}" y2="${y(hi / 1.15 / 2).toFixed(1)}" class="grid"/>${lost}<path d="${path}" class="rtt"/></svg>
    <div class="faint num" style="display:flex;justify-content:space-between;font-size:12px"><span>0</span><span>${fmtN(hi / 1.15, 0)} ms</span></div>`;
}

function doctorView(e) {
  const st = DOC[e.name] || (DOC[e.name] = { secs: 30 }), j = st.job;
  const running = j && !['done', 'error'].includes(j.phase);
  const head = `<section class="panel"><div class="body form">
    <p class="mute" style="margin:0">${t('doctor_hint')}</p>
    <div style="display:flex;gap:10px;flex-wrap:wrap;align-items:center">
      <div class="seg" data-g="dsecs">${[10, 30, 60, 300].map(v => `<button data-v="${v}" aria-pressed="${st.secs === v}" ${running ? 'disabled' : ''}>${v < 60 ? v + ' ' + t('sec') : v / 60 + ' ' + t('mins')}</button>`).join('')}</div>
      ${running ? `<button class="btn" id="dstop">${t('stop')}</button>` : `<button class="btn pri" id="drun" ${e.health === 'off' || e.health === 'down' ? 'disabled' : ''}>${icon('gauge')}${t('d_run')}</button>`}
    </div></div></section>`;
  if (!j) return head;
  if (j.phase === 'error') return head + `<section class="panel"><div class="body"><p class="msg err" style="margin:0">${esc(j.error)}</p></div></section>`;
  const steps = `<ol class="dsteps">${docPhases.map((ph, i) => {
    const cur = docPhases.indexOf(j.phase), state = j.phase === 'done' || i < cur ? 'done' : i === cur ? 'now' : '';
    return `<li class="${state}">${t('d_' + ph)}</li>`; }).join('')}</ol>`;
  const p = j.ping;
  const verdicts = (j.verdicts || []).length ? `<ul class="verdicts">${j.verdicts.map(v => `<li class="${v.level}"><span class="dot"></span>${esc(LANG === 'fa' ? v.fa : v.en)}</li>`).join('')}</ul>` : '';
  const stats = j.phase === 'ping' ? `<p class="mute num" style="margin:0">${t('d_pinged', (p.samples || []).length)}</p>` :
    `<dl class="kv"><dt>${t('loss')}</dt><dd class="num">${fmtN(p.loss_pct, 1)}% <span class="faint">(${p.recv}/${p.sent})</span></dd>
      <dt>${t('ping')}</dt><dd class="num">${fmtN(p.min_ms, 1)} / ${fmtN(p.avg_ms, 1)} / ${fmtN(p.max_ms, 1)} ms <span class="faint">min/avg/max</span></dd>
      <dt>${t('jitter')}</dt><dd class="num">${fmtN(p.jitter_ms, 1)} ms</dd>
      ${j.mtu || docPhases.indexOf(j.phase) > 1 || j.phase === 'done' ? `<dt>${t('d_mtu')}</dt><dd class="num">${j.mtu ? j.mtu + ' ' + t('d_bytes') : '—'}</dd>` : ''}
      ${j.drift_ms != null ? `<dt>${t('d_clock')}</dt><dd class="num">${fmtN(j.drift_ms / 1000, 2)} ${t('sec')}</dd>` : j.clock_error ? `<dt>${t('d_clock')}</dt><dd class="faint">${esc(j.clock_error)}</dd>` : ''}
    </dl>`;
  const ports = (j.ports || []).length ? `<section class="panel"><header><h2>${t('d_ports')}</h2></header><div class="scroll"><table class="tbl"><tbody>
    ${j.ports.map(x => `<tr><td class="num"><b>${x.port}</b> ${x.label ? `<span class="mute">${esc(x.label)}</span>` : ''}</td><td><span class="tag ${x.state === 'open' ? 'ok' : x.state === 'refused' ? 'bad' : 'warn'}">${t('d_p_' + x.state)}</span></td><td class="num">${x.ms ? fmtN(x.ms, 1) + ' ms' : ''}</td></tr>`).join('')}
    </tbody></table></div></section>` : '';
  const route = (j.route || []).length ? `<section class="panel"><header><h2>${t('d_route_to', esc(j.host))}</h2></header><div class="body"><ol class="hops">${j.route.map(h => `<li><span class="num faint">${h.ttl}</span><span class="ltr">${h.ip ? esc(h.ip) : '*'}</span><span class="num faint">${h.ms ? fmtN(h.ms, 1) + ' ms' : ''}</span></li>`).join('')}</ol></div></section>` : '';
  return head + `<section class="panel"><div class="body form">${steps}${verdicts}${docChart(j)}${stats}</div></section>` + ports + route;
}

function bindDoctor(c, name) {
  const st = DOC[name];
  $$('[data-g=dsecs] button', c).forEach(b => b.onclick = () => { st.secs = +b.dataset.v; S.drawer?.update(); });
  const poll = async () => {
    if (!st.id) return;
    try { st.job = await api('doctor/' + st.id); } catch (e) { st.job = { phase: 'error', error: e.message }; }
    if (S.drawer?.exit === name && S.drawer.tab === 'doc') S.drawer.update();
    if (!['done', 'error'].includes(st.job.phase)) st.timer = setTimeout(poll, 1000);
  };
  $('#drun', c) && ($('#drun', c).onclick = async () => {
    try { st.id = (await post('doctor', { exit: name, secs: st.secs })).id; st.job = { phase: 'ping', ping: { samples: [] }, secs: st.secs }; S.drawer?.update(); clearTimeout(st.timer); st.timer = setTimeout(poll, 800); }
    catch (e) { toast(e.message, true); }
  });
  $('#dstop', c) && ($('#dstop', c).onclick = () => post(`doctor/${st.id}/cancel`).catch(() => {}));
}

function exitOverview(e) {
  const rows = (e.carriers || []).map(c => `<tr>
    <td><b class="ltr">${esc(c.name)}</b><div class="faint ltr" style="font-size:12.5px">${esc(c.proto)}${c.wire ? '/' + esc(c.wire) : ''}${c.dev ? ' · ' + esc(c.dev) : ''}</div></td>
    <td>${c.up ? `<span class="tag ok">${c.name === e.active ? t('in_use') : t('open')}</span>` : `<span class="tag ${e.health === 'off' ? '' : 'bad'}">${e.health === 'off' ? t('off') : t('h_down')}</span>`}</td>
    <td class="num">${c.up ? fmtN(c.rtt_ms, 0) + ' ms' : '—'}<div class="faint" style="font-size:12px">${c.up ? fmtN(c.loss_pct, 0) + '% ' + t('loss') : ''}</div></td>
    <td class="num">${c.down_mbps ? `↓ ${fmtN(c.down_mbps)} · ↑ ${fmtN(c.up_mbps)}` : '—'}</td>
    <td class="end">${c.up && c.name !== e.pinned ? `<button class="btn sm" data-pin="${esc(c.name)}">${t('use_this')}</button>` : ''}</td></tr>
    ${c.note ? `<tr><td colspan="5" class="faint" style="font-size:12.5px;padding-top:0">${esc(c.note)}</td></tr>` : ''}`).join('');
  return `<div class="grid g3" style="gap:10px">
      <div class="panel body"><span class="mute">${t('today')}</span><div class="big">${B(e.today.rx + e.today.tx)}</div><div class="faint num">↓ ${Bt(e.today.rx)} · ↑ ${Bt(e.today.tx)}</div></div>
      <div class="panel body"><span class="mute">${t('month')}</span><div class="big">${B(e.month.rx + e.month.tx)}</div><div class="faint">${t('last_month')} <span class="num">${Bt(e.last_month.rx + e.last_month.tx)}</span></div></div>
      <div class="panel body"><span class="mute">${t('total')}</span><div class="big">${B(e.total.rx + e.total.tx)}</div><div class="faint">${e.counted_since ? dateStr(e.counted_since) : ''}</div></div>
    </div>
    <section class="panel"><header><h2>${t('carriers')}</h2><span class="sp"></span>${e.pinned ? `<button class="btn sm" data-pin="">${t('back_auto')}</button>` : `<span class="tag">${t('automatic')}</span>`}</header>
      <div class="body scroll" style="padding-top:6px"><table class="tbl"><tbody>${rows}</tbody></table></div></section>
    <section class="panel"><header><h2>${t('addresses')}</h2></header><div class="body"><dl class="kv">
      <dt>${t('exit_address')}</dt><dd class="ltr">${esc(e.host)}</dd>
      <dt>${t('tunnel_addr')}</dt><dd class="ltr">${esc(e.peer || '—')}</dd>
      <dt>${t('switches')}</dt><dd class="num">${e.switches || 0}</dd>
      ${e.uptime ? `<dt>${t('active_carrier')}</dt><dd><span class="ltr">${esc(e.active)}</span> · <span class="num">${dur(e.uptime)}</span></dd>` : ''}
    </dl></div></section>
    <section class="panel"><header><h2>${t('events')}</h2></header><div class="body"><ul class="timeline">${(e.events || []).slice(-12).reverse().map(v => `<li><span class="dot"></span><span class="ltr" style="text-align:start">${esc(v.text)}</span><time>${ago(Date.parse(v.at) / 1000)}</time></li>`).join('') || `<li>${t('no_events')}</li>`}</ul></div></section>`;
}

/* ================================================================= ports */
const closedLabel = c => c ? t('closed_' + c) : t('open');
const Ports = {
  html() {
    const fs = S.ov.forwards;
    let h = head(t('ports'), t('ports_sub'), `<button class="btn pri" id="newFwd" ${S.ov.exits.length ? '' : 'disabled'}>${icon('plus')}${t('new_forward')}</button>`);
    if (!fs.length) return h + `<div class="panel empty"><h3>${t('no_ports_title')}</h3><div>${t('no_ports')}</div>${S.ov.exits.length ? `<button class="btn pri" id="newFwd2">${icon('plus')}${t('new_forward')}</button>` : ''}</div>`;
    const ip = S.ov.node?.ip || '';
    h += `<section class="panel"><div class="scroll"><table class="tbl stack"><thead><tr><th>${t('port')}</th><th>${t('via')}</th><th>${t('usage')}</th><th>${t('status')}</th><th class="end"></th></tr></thead><tbody>
      ${fs.map(f => {
        const e = exitByName(f.via || f.exit);
        const p = f.plan;
        const used = f.period.rx + f.period.tx;
        const quota = p?.quota_gb ? p.quota_gb * 2 ** 30 : 0;
        const pct = quota ? Math.min(100, 100 * used / quota) : 0;
        const daysLeft = p?.expires ? Math.ceil((p.expires - Date.now() / 1000) / 86400) : null;
        const stTag = f.closed ? `<span class="tag ${f.closed === 'paused' ? 'warn' : 'bad'}">${closedLabel(f.closed)}</span>` : !f.peer && !(f.pool || []).some(x => x.state === 'active') ? `<span class="tag bad">${t('no_tunnel')}</span>` : `<span class="tag ok">${t('open')}</span>`;
        return `<tr>
        <td class="portcell"><b class="ltr">${esc(f.ports)}</b>${f.to ? ` <span class="mute ltr">→ ${f.to}</span>` : ''}<div class="faint" style="font-size:12.5px"><span class="ltr">${esc(f.proto === 'both' ? 'TCP + UDP' : f.proto.toUpperCase())}</span>${f.label ? ' · ' + esc(f.label) : ''}${p?.customer ? ' · ' + esc(p.customer) : ''}</div></td>
        <td>${f.mode ? poolCell(f) : `<div class="via"><span class="swatch" style="background:${routeVar(f.via || f.exit)}"></span>${esc(exitLabel(e) || f.exit)}${f.via && f.via !== f.exit ? ` <span class="tag warn">${t('backup_via')}</span>` : ''}</div><div class="faint ltr" style="font-size:12.5px">${esc(f.peer || '')}${f.peer ? ':' + esc(f.to || f.ports) : ''}</div>`}</td>
        <td style="min-width:170px"><div class="num">↓ ${Rt(f.rx_bps)} · ↑ ${Rt(f.tx_bps)}</div>
          ${quota ? `<div class="bar" style="margin:5px 0 3px"><i class="${pct > 90 ? 'bad' : pct > 70 ? 'warn' : ''}" style="width:${pct}%"></i></div><div class="faint num" style="font-size:12.5px">${Bt(used)} / ${p.quota_gb} GB</div>` : `<div class="faint" style="font-size:12.5px">${t('month')} <span class="num">${Bt(f.month.rx + f.month.tx)}</span></div>`}</td>
        <td>${stTag}${daysLeft !== null ? `<div class="faint" style="font-size:12.5px;margin-top:3px">${daysLeft > 0 ? t('days_left', daysLeft) : t('ended')}</div>` : ''}</td>
        <td class="end"><div style="display:inline-flex;gap:4px;flex-wrap:wrap">
          <button class="btn sm" data-plan="${f.id}">${icon('tag')}${t('plan')}</button>
          ${f.mode ? `<button class="btn sm ghost" data-pool="${f.id}" title="${t('pool')}">${icon('pool')}</button>` : ''}
          <button class="btn sm ghost" data-clients="${f.id}" title="${t('clients')}">${icon('users')}</button>
          <button class="btn sm ghost" data-edit="${f.id}" title="${t('edit')}">${icon('edit')}</button>
          <button class="btn sm ghost danger" data-del="${f.id}" title="${t('remove')}">${icon('trash')}</button></div></td></tr>`;
      }).join('')}</tbody></table></div></section>
      <p class="faint" style="font-size:13px;margin-top:10px">${ip ? `<span class="ltr">${esc(ip)}</span> · ` : ''}${t('ports_hint')}</p>`;
    return h;
  },
  bind(root) {
    $$('#newFwd,#newFwd2', root).forEach(b => b.onclick = () => fwdModal());
    $$('[data-edit]', root).forEach(b => b.onclick = () => fwdModal(S.ov.forwards.find(f => f.id == b.dataset.edit)));
    $$('[data-plan]', root).forEach(b => b.onclick = () => planModal(S.ov.forwards.find(f => f.id == b.dataset.plan)));
    $$('[data-clients]', root).forEach(b => b.onclick = () => clientsDrawer(S.ov.forwards.find(f => f.id == b.dataset.clients)));
    $$('[data-pool]', root).forEach(b => b.onclick = () => poolDrawer(+b.dataset.pool));
    $$('[data-del]', root).forEach(b => b.onclick = async () => {
      const f = S.ov.forwards.find(x => x.id == b.dataset.del);
      if (await confirmBox(t('remove_fwd_q', f.ports), t('remove'), true)) act(() => post('forwards/remove', { id: f.id }));
    });
  },
};

function fwdModal(f) {
  const ex = S.ov.exits;
  const cur = f || { proto: 'tcp', exit: ex[0]?.name, backups: [] };
  const seg = (name, val, opts) => `<div class="seg" role="group" data-seg="${name}">${opts.map(([v, l]) => `<button type="button" data-v="${v}" aria-pressed="${v === val}">${l}</button>`).join('')}</div>`;
  modal(`<h2>${f ? t('edit') + ' · ' + esc(f.ports) : t('new_forward')}</h2>
    <form class="form" id="ff" style="margin-top:12px">
      <div class="row2"><div class="field"><label for="fp">${t('ports_label')}</label>
        <div style="display:flex;gap:6px"><input type="text" id="fp" dir="ltr" required value="${esc(cur.ports || '')}" placeholder="443"><button type="button" class="btn sm" id="frand" style="height:40px">${t('random')}</button></div>
        <span class="hint">${t('ports_hint')}</span></div>
        <div class="field"><label for="ft">${t('dest_port')}</label><input type="number" id="ft" dir="ltr" min="1" max="65535" value="${cur.to || ''}"><span class="hint">${t('dest_hint')}</span></div></div>
      <div class="field"><label>${t('proto')}</label>${seg('proto', cur.proto, [['tcp', 'TCP'], ['udp', 'UDP'], ['both', 'TCP + UDP']])}</div>
      ${ex.length > 1 ? `<div class="field"><label>${t('served_by')}</label>${seg('kind', cur.mode ? 'pool' : 'one', [['one', t('one_exit')], ['pool', t('pool_exits')]])}</div>` : ''}
      <div id="kone" ${cur.mode ? 'hidden' : ''}>
      <div class="field"><label for="fe">${t('exit_l')}</label><select id="fe">${ex.map(e => `<option value="${esc(e.name)}" ${e.name === cur.exit ? 'selected' : ''}>${esc(exitLabel(e))} (${esc(e.host)})</option>`).join('')}</select></div>
      ${ex.length > 1 ? `<div class="field"><label>${t('backups')}</label><div class="carriers" id="fb">${ex.map(e => `<label class="chip" style="cursor:pointer"><input type="checkbox" value="${esc(e.name)}" ${(cur.backups || []).includes(e.name) ? 'checked' : ''}> ${esc(exitLabel(e))}</label>`).join('')}</div><span class="hint">${t('backups_hint')}</span></div>` : ''}
      </div>
      <div id="kpool" ${cur.mode ? '' : 'hidden'}>${poolFields(cur)}</div>
      <div class="field"><label for="fl">${t('note')}</label><input type="text" id="fl" maxlength="60" value="${esc(cur.label || '')}"></div>
      <div class="msg err" id="fm"></div>
      <div class="foot"><button type="button" class="btn" id="fc">${t('cancel')}</button><button class="btn pri">${t('save')}</button></div>
    </form>`, m => {
    $$('[data-seg] button', m).forEach(b => b.onclick = () => {
      $$('button', b.parentElement).forEach(x => x.setAttribute('aria-pressed', x === b));
      if (b.parentElement.dataset.seg === 'kind') { $('#kone', m).hidden = b.dataset.v !== 'one'; $('#kpool', m).hidden = b.dataset.v !== 'pool'; }
    });
    bindPoolFields(m);
    $('#fc', m).onclick = closeOverlay;
    $('#frand', m).onclick = async () => { const proto = $('[data-seg=proto] [aria-pressed=true]', m).dataset.v; try { $('#fp', m).value = (await api('ports/random?proto=' + proto)).port; } catch (e) {} };
    $('#ff', m).onsubmit = async e => {
      e.preventDefault();
      const exit = $('#fe', m).value;
      const body = { id: f?.id || 0, ports: $('#fp', m).value.trim(), to: +$('#ft', m).value || 0, proto: $('[data-seg=proto] [aria-pressed=true]', m).dataset.v, exit, label: $('#fl', m).value.trim(),
        backups: $$('#fb input:checked', m).map(i => i.value).filter(v => v !== exit), off: f?.off || false };
      if ($('[data-seg=kind] [aria-pressed=true]', m)?.dataset.v === 'pool') {
        Object.assign(body, readPoolFields(m));
        if (!body.members.length) { $('#fm', m).textContent = t('pool_need'); return; }
        body.exit = body.members[0].exit; body.backups = [];
      }
      try { await post(f ? 'forwards/update' : 'forwards', body); closeOverlay(); toast(t('saved')); refresh(); } catch (er) { $('#fm', m).textContent = er.message; }
    };
  });
}

/* ---- pools: one port served by several exits ---- */
const POOL_MODES = ['failover', 'balance', 'sticky', 'latency', 'least'];
function poolFields(cur) {
  const ex = S.ov.exits;
  const mem = Object.fromEntries((cur.members || []).map(x => [x.exit, x]));
  const mode = cur.mode || 'failover';
  return `<div class="field"><label for="pmode">${t('pool_mode')}</label><select id="pmode">${POOL_MODES.map(x => `<option value="${x}" ${x === mode ? 'selected' : ''}>${t('pm_' + x)}</option>`).join('')}</select>
      <span class="hint" id="pmh">${t('pmh_' + mode)}</span></div>
    <div class="field"><label>${t('pool_members')}</label>
    <div class="scroll"><table class="tbl mtbl"><thead><tr><th></th><th>${t('exit_l')}</th><th>${t('weight')}</th><th>${t('priority')}</th><th>${t('max_conns')}</th><th>${t('port')}</th><th>${t('standby')}</th></tr></thead><tbody>
    ${ex.map(e => { const x = mem[e.name]; return `<tr data-m="${esc(e.name)}" data-dr="${x?.drain ? 1 : ''}">
      <td><input type="checkbox" class="min" ${x ? 'checked' : ''} aria-label="${esc(exitLabel(e))}"></td>
      <td><span class="via"><span class="swatch" style="background:${routeVar(e.name)}"></span>${esc(exitLabel(e))}</span></td>
      <td><input type="number" class="mw" min="1" max="100" dir="ltr" value="${x?.weight || 1}"></td>
      <td><input type="number" class="mp" min="0" max="99" dir="ltr" value="${x?.priority ?? 0}"></td>
      <td><input type="number" class="mc" min="0" dir="ltr" value="${x?.max_conns || ''}" placeholder="∞"></td>
      <td><input type="number" class="mo" min="0" max="65535" dir="ltr" value="${x?.port || ''}" placeholder="="></td>
      <td><input type="checkbox" class="ms" ${x?.standby ? 'checked' : ''} aria-label="${t('standby')}"></td></tr>`; }).join('')}
    </tbody></table></div><span class="hint">${t('pool_members_hint')}</span></div>
    <div class="row2"><label style="display:flex;gap:10px;align-items:center"><input type="checkbox" id="pchk" ${cur.check === 'tcp' ? 'checked' : ''}> ${t('svc_check')}</label>
      <div class="field"><label for="pevery">${t('check_every_s')}</label><input type="number" id="pevery" min="1" max="600" dir="ltr" value="${cur.check_every || 5}"></div></div>
    <span class="hint">${t('svc_check_hint')}</span>
    <label style="display:flex;gap:10px;align-items:center;margin-top:8px" id="pmfb"><input type="checkbox" id="pfb" ${cur.manual_failback ? 'checked' : ''}> ${t('manual_failback')}</label>`;
}
function bindPoolFields(m) {
  const sel = $('#pmode', m);
  if (!sel) return;
  const upd = () => { $('#pmh', m).textContent = t('pmh_' + sel.value); $('#pmfb', m).hidden = sel.value !== 'failover'; };
  sel.onchange = upd; upd();
}
function readPoolFields(m) {
  const members = $$('tr[data-m]', m).filter(r => $('.min', r).checked).map(r => ({
    exit: r.dataset.m, weight: +$('.mw', r).value || 1, priority: +$('.mp', r).value || 0, max_conns: +$('.mc', r).value || 0,
    port: +$('.mo', r).value || 0, standby: $('.ms', r).checked,
    drain: !!r.dataset.dr }));
  return { mode: $('#pmode', m).value, members, check: $('#pchk', m).checked ? 'tcp' : '', check_every: +$('#pevery', m).value || 5, manual_failback: $('#pfb', m).checked };
}
const POOL_TAG = { active: 'ok', ready: '', standby: '', drain: 'warn', full: 'warn', down: 'bad' };
function poolCell(f) {
  const pool = f.pool || [];
  return `<div class="via"><span class="tag">${t('pool')} · ${t('pm_' + f.mode)}</span></div>
    <div class="poolbar" title="${esc(pool.map(x => `${x.exit}: ${Math.round(x.share * 100)}%`).join(', '))}">${pool.map(x => `<i style="flex:${Math.max(x.share, 0.0001)};background:${routeVar(x.exit)}"></i>`).join('')}</div>
    <div class="faint" style="font-size:12.5px">${pool.map(x => `<span class="${x.state === 'down' ? 'bad-t' : ''}">${esc(exitLabel(exitByName(x.exit)) || x.exit)}</span>`).join(' · ')}</div>`;
}
function poolDrawer(id) {
  const d = drawer(`${t('pool')} · <span class="ltr">${esc(S.ov.forwards.find(x => x.id === id)?.ports || '')}</span>`, [['p', t('pool')]], () => {
    const f = S.ov.forwards.find(x => x.id === id);
    if (!f) return '';
    const pool = f.pool || [];
    return `<p class="mute">${t('pm_' + f.mode)} — ${t('pmh_' + f.mode)}</p>
      ${f.mode === 'failover' && f.manual_failback ? `<button class="btn sm" id="pfbn" style="margin-bottom:12px">${t('failback_now')}</button>` : ''}
      <div class="grid" style="gap:10px">${pool.map(x => `<section class="panel body member" style="border-inline-start:3px solid ${routeVar(x.exit)}">
        <div style="display:flex;align-items:center;gap:8px;flex-wrap:wrap"><b>${esc(exitLabel(exitByName(x.exit)) || x.exit)}</b>
          <span class="tag ${POOL_TAG[x.state] || ''}">${t('ms_' + x.state)}</span>${x.standby && x.state !== 'standby' ? `<span class="tag">${t('standby')}</span>` : ''}<span class="sp" style="flex:1"></span>
          <span class="num mute">${Math.round(x.share * 100)}%</span></div>
        ${x.why ? `<div class="faint" style="font-size:12.5px">${esc(x.why)}</div>` : ''}
        <div class="bar" style="margin:8px 0"><i style="width:${x.share * 100}%;background:${routeVar(x.exit)}"></i></div>
        <div class="faint" style="font-size:12.5px">${t('conns')}: <span class="num">${x.conns}${x.max_conns ? ' / ' + x.max_conns : ''}</span> · ${t('ping')}: <span class="num">${x.rtt_ms ? fmtN(x.rtt_ms, 0) + ' ms' : '—'}</span> · ${t('weight')} <span class="num">${x.weight || 1}</span>${f.mode === 'failover' ? ` · ${t('priority')} <span class="num">${x.priority || 0}</span>` : ''}</div>
        <div style="display:flex;gap:6px;margin-top:10px"><button class="btn sm" data-drain="${esc(x.exit)}">${x.drain ? t('resume') : t('drain')}</button>
          <button class="btn sm ghost" data-standby="${esc(x.exit)}">${x.standby ? t('make_normal') : t('make_standby')}</button></div></section>`).join('')}</div>
      <p class="faint" style="font-size:12.5px;margin-top:12px">${t('drain_hint')}</p>`;
  }, {
    bind(c) {
      const f = () => S.ov.forwards.find(x => x.id === id);
      const set = (exit, fn) => { const mb = { ...f().members.find(x => x.exit === exit) }; fn(mb); act(() => post('forwards/member', { id, member: mb }), t('saved')); };
      $$('[data-drain]', c).forEach(b => b.onclick = () => set(b.dataset.drain, mb => mb.drain = !mb.drain));
      $$('[data-standby]', c).forEach(b => b.onclick = () => set(b.dataset.standby, mb => mb.standby = !mb.standby));
      $('#pfbn', c) && ($('#pfbn', c).onclick = () => act(() => post('forwards/failback', { id }), t('saved')));
    },
  });
  return d;
}

function planModal(f) {
  const p = f.plan || {};
  // the date here, not in UTC: near midnight they differ
  const exp = p.expires ? new Date(p.expires * 1000 - new Date(p.expires * 1000).getTimezoneOffset() * 60e3).toISOString().slice(0, 10) : '';
  modal(`<h2>${t('plan_t')} · <span class="ltr">${esc(f.ports)}</span></h2>
    ${f.plan ? `<p>${t('period')}: <span class="num">${Bt(f.period.rx + f.period.tx)}</span>${p.quota_gb ? `<span class="num"> / ${p.quota_gb} GB</span>` : ''} · ${t('ends')}: ${p.expires ? dateStr(p.expires) : t('unlimited')}</p>` : '<p></p>'}
    <form class="form" id="pf">
      <div class="field"><label for="pc">${t('customer')}</label><input type="text" id="pc" maxlength="100" value="${esc(p.customer || '')}"></div>
      <div class="row2"><div class="field"><label for="pq">${t('quota_gb')}</label><input type="number" id="pq" min="0" step="any" dir="ltr" value="${p.quota_gb || ''}"></div>
        <div class="field"><label for="pr">${t('reset_days')}</label><input type="number" id="pr" min="0" dir="ltr" value="${p.reset_days || ''}"><span class="hint">${t('reset_hint')}</span></div></div>
      <div class="row2"><div class="field"><label for="pe">${t('expires')}</label><input type="date" id="pe" dir="ltr" value="${exp}"><span class="hint">${t('expires_hint')}</span></div>
        <div class="field"><label for="ps">${t('rate_mbit')}</label><input type="number" id="ps" min="0" step="any" dir="ltr" value="${p.rate_mbit || ''}"></div></div>
      <div class="row2"><div class="field"><label for="pn">${t('max_conns')}</label><input type="number" id="pn" min="0" dir="ltr" value="${p.max_conns || ''}"></div>
        <div class="field"><label for="pi">${t('max_ips')}</label><input type="number" id="pi" min="0" dir="ltr" value="${p.max_ips || ''}"></div></div>
      <label style="display:flex;gap:10px;align-items:center"><input type="checkbox" id="pp" ${p.paused ? 'checked' : ''}> ${t('paused_l')}</label>
      ${f.plan ? `<label style="display:flex;gap:10px;align-items:center"><input type="checkbox" id="pnew"> ${t('new_period')}</label>` : ''}
      ${f.plan ? `<div class="panel body" style="display:flex;gap:10px;align-items:flex-end;flex-wrap:wrap"><div class="field" style="width:120px"><label for="rd">${t('renew_days')}</label><input type="number" id="rd" min="0" value="30" dir="ltr"></div>
        <label style="display:flex;gap:8px;align-items:center;height:40px"><input type="checkbox" id="rr" checked> ${t('renew_reset')}</label><button type="button" class="btn" id="rn">${t('renew')}</button></div>` : ''}
      <div class="msg err" id="pm"></div>
      <div class="foot">${f.plan ? `<button type="button" class="btn danger" id="prm" style="margin-inline-end:auto">${t('remove_plan')}</button>` : ''}<button type="button" class="btn" id="pcx">${t('cancel')}</button><button class="btn pri">${t('save')}</button></div>
    </form>`, m => {
    $('#pcx', m).onclick = closeOverlay;
    $('#prm', m) && ($('#prm', m).onclick = async () => { try { await post('forwards/plan', { id: f.id, plan: null }); closeOverlay(); refresh(); } catch (er) { $('#pm', m).textContent = er.message; } });
    $('#rn', m) && ($('#rn', m).onclick = async () => { try { await post('forwards/renew', { id: f.id, days: +$('#rd', m).value || 0, reset: $('#rr', m).checked }); closeOverlay(); toast(t('renewed')); refresh(); } catch (er) { $('#pm', m).textContent = er.message; } });
    $('#pf', m).onsubmit = async e => {
      e.preventDefault();
      const d = $('#pe', m).value;
      const plan = { customer: $('#pc', m).value.trim(), quota_gb: +$('#pq', m).value || 0, reset_days: +$('#pr', m).value || 0, expires: d && d === exp ? p.expires : d ? Math.floor(new Date(d + 'T23:59:59').getTime() / 1000) : 0,
        rate_mbit: +$('#ps', m).value || 0, max_conns: +$('#pn', m).value || 0, max_ips: +$('#pi', m).value || 0, paused: $('#pp', m).checked };
      try { await post('forwards/plan', { id: f.id, plan, restart: $('#pnew', m)?.checked || false }); closeOverlay(); toast(t('saved')); refresh(); } catch (er) { $('#pm', m).textContent = er.message; }
    };
  });
}

function clientsDrawer(f) {
  let data = null, days = null;
  const load = async () => {
    try { [data, days] = await Promise.all([api('forwards/clients?id=' + f.id), api('forwards/history?id=' + f.id)]); if (S.drawer === d) d.update(); } catch (e) {}
  };
  const d = drawer(`${t('clients')} · <span class="ltr">${esc(f.ports)}</span>`, [['c', t('clients')]], () => {
    const ff = S.ov.forwards.find(x => x.id === f.id) || f;
    const list = data?.clients || [];
    return `<div class="grid g3" style="gap:10px">
      <div class="panel body"><span class="mute">${t('today')}</span><div class="big">${B(ff.today.rx + ff.today.tx)}</div></div>
      <div class="panel body"><span class="mute">${t('month')}</span><div class="big">${B(ff.month.rx + ff.month.tx)}</div></div>
      <div class="panel body"><span class="mute">${t('total')}</span><div class="big">${B(ff.rx + ff.tx)}</div><div class="faint">${ff.counted_since ? dateStr(ff.counted_since) : ''}</div></div></div>
      <section class="panel"><header><h2>${t('clients')}</h2><span class="mute" style="font-size:13px">${t('clients_sub')}</span></header>
      <div class="body scroll">${!data ? '…' : list.length ? `<table class="tbl"><thead><tr><th>IP</th><th>${t('conns')}</th><th>↓ / ↑</th><th>${t('last_seen')}</th></tr></thead><tbody>
        ${list.map(c => `<tr><td class="ltr"><b>${esc(c.ip)}</b></td><td class="num">${c.conns || '—'}</td><td class="num">${c.conns ? Bt(c.rx) + ' / ' + Bt(c.tx) : '—'}</td><td>${c.conns ? `<span class="tag ok">${t('now')}</span>` : ago(c.last)}</td></tr>`).join('')}</tbody></table>` : `<p class="mute">${t('no_clients')}</p>`}</div></section>
      <section class="panel"><header><h2>${t('daily')}</h2><span class="sp"></span><a class="btn sm" href="api/forwards/history?id=${f.id}&format=csv" download>${t('history_csv')}</a></header>
      <div class="body">${days ? dailyBars(days.rx.slice(-31), days.tx.slice(-31)) : '…'}</div></section>
      <div><button class="btn" id="crs">${t('reset_stats')}</button></div>`;
  }, { bind: c => { $('#crs', c) && ($('#crs', c).onclick = async () => { if (await confirmBox(t('reset_stats_q'), t('reset_stats'))) act(() => post('traffic/reset', { what: 'port.' + f.id }), t('saved')); }); } });
  load();
  const iv = setInterval(() => { if (S.drawer !== d) return clearInterval(iv); if (S.live) load(); }, 5000);
}

/* ================================================================= stats */
const Stats = {
  data: null, days: null, loading: false,
  enter() {
    const sc = S.stats.scope; // it may have been removed since
    if (sc.startsWith('exit.') ? !exitByName(sc.slice(5)) : sc.startsWith('port.') && !S.ov.forwards.some(f => 'port.' + f.id === sc)) { S.stats.scope = 'server'; Stats.data = null; }
    Stats.load();
  },
  keys() {
    const sc = S.stats.scope;
    if (sc === 'server') {
      const k = ['nic.rx', 'nic.tx', 'tun.rx', 'tun.tx', 'cpu', 'core', 'mem', 'load', 'rtt'];
      for (const e of S.ov.exits) k.push(`exit.${e.name}.rx`, `exit.${e.name}.tx`, `exit.${e.name}.rtt`);
      return k;
    }
    if (sc.startsWith('exit.')) return [sc + '.rx', sc + '.tx', sc + '.rtt', sc + '.loss'];
    return [sc + '.rx', sc + '.tx'];
  },
  async load() {
    try {
      const sc = S.stats.scope;
      const dk = sc === 'server' ? 'nic' : sc;
      const [d, days] = await Promise.all([api(`history?range=${S.stats.range}&keys=${encodeURIComponent(Stats.keys().join(','))}`), api(`days?key=${encodeURIComponent(dk)}&n=30`)]);
      Stats.data = d; Stats.days = days;
      if (S.page === 'stats') paint(true);
    } catch (e) {}
  },
  html() {
    const sc = S.stats.scope, d = Stats.data || {};
    const opts = [['server', t('whole_server')], ...S.ov.exits.map(e => ['exit.' + e.name, exitLabel(e)]), ...S.ov.forwards.map(f => ['port.' + f.id, `${t('port')} ${f.ports}`])];
    const seg = ['1h', '6h', '24h', '7d', '30d', '90d', 'all'].map(r => `<button data-r="${r}" aria-pressed="${r === S.stats.range}">${r === 'all' ? t('total') : r}</button>`).join('');
    let h = head(t('stats'), t('stats_sub'));
    h += `<div style="display:flex;gap:10px;flex-wrap:wrap;margin-bottom:16px;align-items:center">
      <div class="seg" role="group" aria-label="range">${seg}</div>
      <select id="scope" style="width:auto;min-width:200px" aria-label="${t('scope')}">${opts.map(([v, l]) => `<option value="${esc(v)}" ${v === sc ? 'selected' : ''}>${esc(l)}</option>`).join('')}</select></div>`;
    if (!Stats.data) return h + `<div class="panel empty">…</div>`;
    const P = k => d[k]?.points || [], st = k => d[k]?.step || 60;
    const summary = (rx, tx) => {
      const ps = P(rx), pt = P(tx);
      const avg = a => a.length ? a.reduce((s, p) => s + p.avg, 0) / a.length : 0;
      const pk = a => a.length ? Math.max(...a.map(p => p.max)) : 0;
      const vol = (a, s) => a.reduce((x, p) => x + p.avg * s / 8, 0);
      return `<div class="stats-sum"><div><span>${t('down')} · ${t('avg')}</span><b>${R(avg(ps))}</b></div><div><span>${t('down')} · ${t('peak')}</span><b>${R(pk(ps))}</b></div><div><span>${t('down')} · ${t('volume')}</span><b>${B(vol(ps, st(rx)))}</b></div>
        <div><span>${t('up')} · ${t('avg')}</span><b>${R(avg(pt))}</b></div><div><span>${t('up')} · ${t('peak')}</span><b>${R(pk(pt))}</b></div><div><span>${t('up')} · ${t('volume')}</span><b>${B(vol(pt, st(tx)))}</b></div></div>`;
    };
    const card = (title, body, leg = '') => `<section class="panel"><header><h2>${title}</h2><span class="sp"></span>${leg}</header><div class="body">${body}</div></section>`;
    const lg = items => `<div class="legend">${items.map(([c, l]) => `<span><i class="swatch" style="background:${c}"></i>${esc(l)}</span>`).join('')}</div>`;
    const daily = Stats.days ? card(t('daily'), dailyBars(Stats.days.rx, Stats.days.tx)) : '';
    if (sc === 'server') {
      const exitSeries = S.ov.exits.map((e, i) => ({ name: exitLabel(e), color: `var(--r${i % 6})`, points: sumSeries(P(`exit.${e.name}.rx`), P(`exit.${e.name}.tx`)) }));
      h += `<div class="grid">
        ${card(t('nic_traffic'), summary('nic.rx', 'nic.tx') + lineChart([{ name: t('down'), color: 'var(--r0)', points: P('nic.rx') }, { name: t('up'), color: 'var(--r1)', points: P('nic.tx') }], { step: st('nic.rx') }), lg([['var(--r0)', t('down')], ['var(--r1)', t('up')]]))}
        ${card(t('tunnels_traffic'), lineChart(exitSeries, { step: st('tun.rx'), band: false }), lg(exitSeries.map(s => [s.color, s.name])))}
        <div class="grid g2">
          ${card(t('cpu_mem'), lineChart([{ name: t('cpu'), color: 'var(--r0)', points: P('cpu') }, { name: t('busiest_core'), color: 'var(--r2)', points: P('core') }, { name: t('memory'), color: 'var(--r3)', points: P('mem') }], { step: st('cpu'), fmt: v => fmtN(v, 0) + '%', yMax: 100, height: 180 }), lg([['var(--r0)', t('cpu')], ['var(--r2)', t('busiest_core')], ['var(--r3)', t('memory')]]))}
          ${card(t('ping'), lineChart(S.ov.exits.map((e, i) => ({ name: exitLabel(e), color: `var(--r${i % 6})`, points: P(`exit.${e.name}.rtt`) })), { step: st('rtt'), fmt: v => fmtN(v, 0) + ' ms', band: false, height: 180 }))}
        </div>
        ${card(t('load'), lineChart([{ name: t('load'), color: 'var(--r4)', points: P('load') }], { step: st('load'), fmt: v => v.toFixed(2), height: 150 }))}
        ${daily}
        ${statsTable()}</div>`;
    } else if (sc.startsWith('exit.')) {
      h += `<div class="grid">
        ${card(t('traffic'), summary(sc + '.rx', sc + '.tx') + lineChart([{ name: t('down'), color: 'var(--r0)', points: P(sc + '.rx') }, { name: t('up'), color: 'var(--r1)', points: P(sc + '.tx') }], { step: st(sc + '.rx') }), lg([['var(--r0)', t('down')], ['var(--r1)', t('up')]]))}
        <div class="grid g2">${card(t('ping'), lineChart([{ name: t('ping'), color: routeVar(sc.slice(5)), points: P(sc + '.rtt') }], { step: st(sc + '.rtt'), fmt: v => fmtN(v, 0) + ' ms', height: 180 }))}
        ${card(t('loss'), lineChart([{ name: t('loss'), color: 'var(--bad)', points: P(sc + '.loss') }], { step: st(sc + '.loss'), fmt: v => fmtN(v, 0) + '%', height: 180 }))}</div>
        ${daily}</div>`;
    } else {
      h += `<div class="grid">${card(t('traffic'), summary(sc + '.rx', sc + '.tx') + lineChart([{ name: t('down'), color: 'var(--r0)', points: P(sc + '.rx') }, { name: t('up'), color: 'var(--r1)', points: P(sc + '.tx') }], { step: st(sc + '.rx') }), lg([['var(--r0)', t('down')], ['var(--r1)', t('up')]]))}${daily}</div>`;
    }
    return h;
  },
  bind(root) {
    $$('[data-r]', root).forEach(b => b.onclick = () => { S.stats.range = b.dataset.r; Stats.data = null; paint(true); Stats.load(); });
    $('#scope', root).onchange = e => { S.stats.scope = e.target.value; Stats.data = null; paint(true); Stats.load(); };
    bindCharts(root);
  },
};
function sumSeries(a, b) {
  const m = new Map();
  for (const p of [...a, ...b]) { const q = m.get(p.t) || { t: p.t, avg: 0, max: 0 }; q.avg += p.avg; q.max += p.max; m.set(p.t, q); }
  return [...m.values()].sort((x, y) => x.t - y.t);
}
function statsTable() {
  return `<section class="panel"><header><h2>${t('exits')}</h2></header><div class="scroll"><table class="tbl"><thead><tr><th>${t('exit_l')}</th><th>${t('today')}</th><th>${t('month')}</th><th>${t('last_month')}</th><th>${t('total')}</th></tr></thead><tbody>
    ${S.ov.exits.map(e => `<tr class="click" data-scope="exit.${esc(e.name)}"><td><span class="via"><span class="swatch" style="background:${routeVar(e.name)}"></span>${esc(exitLabel(e))}</span></td>
      <td class="num">${Bt(e.today.rx + e.today.tx)}</td><td class="num">${Bt(e.month.rx + e.month.tx)}</td><td class="num">${Bt(e.last_month.rx + e.last_month.tx)}</td><td class="num">${Bt(e.total.rx + e.total.tx)}</td></tr>`).join('')}</tbody></table></div></section>`;
}
document.addEventListener('click', e => { const r = e.target.closest('tr[data-scope]'); if (r) { S.stats.scope = r.dataset.scope; Stats.data = null; paint(true); Stats.load(); window.scrollTo(0, 0); } });

/* ================================================================= speed */
const Speed = {
  exit: null, carrier: '', secs: 10, streams: 8, jobId: null, job: null, poll: null,
  enter() { if (!Speed.exit) Speed.exit = S.ov.exits.find(e => e.health === 'ok' || e.health === 'degraded')?.name || S.ov.exits[0]?.name; },
  html() {
    const ex = S.ov.exits, e = exitByName(Speed.exit);
    const j = Speed.job;
    const running = j && !['done', 'error', 'cancelled'].includes(j.phase);
    let h = head(t('speed'), t('speed_sub'));
    if (!ex.length) return h + `<div class="panel empty"><h3>${t('no_exits_title')}</h3><div>${t('no_exits')}</div></div>`;
    const carriers = (e?.carriers || []).filter(c => c.up);
    h += `<section class="panel"><div class="body form" style="grid-template-columns:repeat(auto-fit,minmax(170px,1fr));align-items:end">
      <div class="field"><label for="se">${t('exit_l')}</label><select id="se">${ex.map(x => `<option value="${esc(x.name)}" ${x.name === Speed.exit ? 'selected' : ''}>${esc(exitLabel(x))}</option>`).join('')}</select></div>
      <div class="field"><label for="sc">${t('carrier')}</label><select id="sc"><option value="">${t('active_carrier')}${e?.active ? ' (' + esc(e.active) + ')' : ''}</option>${carriers.map(c => `<option value="${esc(c.name)}" ${c.name === Speed.carrier ? 'selected' : ''}>${esc(c.name)}</option>`).join('')}</select></div>
      <div class="field"><label for="ss">${t('duration')}</label><select id="ss">${[5, 10, 15, 20, 30].map(v => `<option ${v === Speed.secs ? 'selected' : ''}>${v}</option>`).join('')}</select></div>
      <div class="field"><label for="sn">${t('streams')}</label><select id="sn">${[1, 2, 4, 8, 16, 32].map(v => `<option ${v === Speed.streams ? 'selected' : ''}>${v}</option>`).join('')}</select></div>
      <div style="display:flex;gap:8px">${running ? `<button class="btn danger" id="sstop">${t('stop')}</button>` : `<button class="btn pri" id="srun">${icon('gauge')}${t('run_test')}</button><button class="btn" id="scmp" title="${t('compare_sub')}">${t('compare')}</button>`}</div>
    </div></section>`;
    if (!j) return h + `<div class="panel empty" style="margin-top:16px">${t('no_test')}</div>`;
    if (j.kind === 'compare') {
      h += `<section class="panel" style="margin-top:16px"><header><h2>${t('compare')} · ${esc(exitLabel(exitByName(j.exit)))}</h2><span class="sp"></span><span class="mute">${t('compare_sub')}</span></header>
        <div class="scroll"><table class="tbl"><thead><tr><th>${t('carrier')}</th><th>${t('rtt')}</th><th>${t('down')}</th><th>${t('up')}</th><th>${t('status')}</th></tr></thead><tbody>
        ${(() => { const best = Math.max(0, ...j.rows.map(r => r.down_mbps)); return j.rows.map(r => `<tr><td><b class="ltr">${esc(r.carrier)}</b> <span class="faint ltr">${esc(r.proto)}${r.wire ? '/' + esc(r.wire) : ''}</span></td>
          <td class="num">${r.up ? fmtN(r.ping_ms, 0) + ' ms' : '—'}</td>
          <td style="min-width:160px"><div class="num">${r.down_mbps ? fmtN(r.down_mbps) + ' Mbps' : '—'}</div>${r.down_mbps ? `<div class="bar"><i style="width:${100 * r.down_mbps / best}%"></i></div>` : ''}</td>
          <td class="num">${r.up_mbps ? fmtN(r.up_mbps) + ' Mbps' : '—'}</td>
          <td>${r.state === 'done' ? `<span class="tag ok">✓</span>` : r.state === 'failed' ? `<span class="tag bad" title="${esc(r.note || '')}">${t('failed')}</span>` : r.state === 'testing' ? `<span class="tag warn">${t('testing')}</span>` : `<span class="tag">${t('waiting')}</span>`}</td></tr>`).join(''); })()}
        </tbody></table></div><div class="body faint" style="font-size:13px">${t('test_bytes')}: <span class="num">${Bt(j.bytes)}</span></div></section>`;
      return h;
    }
    const cur = j.phase === 'upload' ? (j.up_samples.at(-1)?.mbps || 0) : j.phase === 'download' ? (j.down_samples.at(-1)?.mbps || 0) : j.phase === 'done' ? j.down_mbps : 0;
    const ph = k => j.phase === k ? ' on' : '';
    h += `<div class="split" style="margin-top:16px"><section class="panel"><div class="body">
      <div class="gauge">${gauge(cur, j.phase)}</div>
      <div class="phases"><div class="${ph('ping')}"><span>${t('ph_ping')}</span><b class="num">${j.ping_ms ? fmtN(j.ping_ms, 0) : '—'}</b> <small class="mute">ms</small></div>
        <div><span>${t('jitter')} · ${t('loss')}</span><b class="num">${j.ping_ms ? fmtN(j.jitter_ms, 1) + ' · ' + fmtN(j.loss_pct, 0) + '%' : '—'}</b></div>
        <div class="${ph('download')}"><span>${t('ph_download')}</span><b class="num">${j.down_mbps ? fmtN(j.down_mbps) : '—'}</b> <small class="mute">Mbps</small></div>
        <div class="${ph('upload')}"><span>${t('ph_upload')}</span><b class="num">${j.up_mbps ? fmtN(j.up_mbps) : '—'}</b> <small class="mute">Mbps</small></div></div>
      ${j.error ? `<p class="msg err">${esc(j.error)}</p>` : ''}
    </div></section>
    <section class="panel"><header><h2>${esc(exitLabel(exitByName(j.exit)))} · <span class="ltr">${esc(j.carrier)}</span></h2></header><div class="body">
      ${liveChart(j)}
      <div class="legend" style="margin-top:8px"><span><i class="swatch" style="background:var(--r0)"></i>${t('down')}</span><span><i class="swatch" style="background:var(--r1)"></i>${t('up')}</span><span><i class="swatch" style="background:var(--line2)"></i>${t('warmup')}</span></div>
      <dl class="kv" style="margin-top:14px"><dt>${t('duration')}</dt><dd class="num">${j.secs}s</dd><dt>${t('streams')}</dt><dd class="num">${j.streams}</dd><dt>${t('test_bytes')}</dt><dd class="num">${Bt(j.bytes)}</dd></dl>
    </div></section></div>`;
    return h;
  },
  bind(root) {
    $('#se', root) && ($('#se', root).onchange = e => { Speed.exit = e.target.value; Speed.carrier = ''; paint(true); });
    $('#sc', root) && ($('#sc', root).onchange = e => { Speed.carrier = e.target.value; });
    $('#ss', root) && ($('#ss', root).onchange = e => { Speed.secs = +e.target.value; });
    $('#sn', root) && ($('#sn', root).onchange = e => { Speed.streams = +e.target.value; });
    $('#srun', root) && ($('#srun', root).onclick = () => Speed.run('test'));
    $('#scmp', root) && ($('#scmp', root).onclick = () => Speed.run('compare'));
    $('#sstop', root) && ($('#sstop', root).onclick = () => post(`jobs/${Speed.jobId}/cancel`).catch(() => {}));
  },
  async run(kind) {
    try {
      const r = await post('jobs', { kind, exit: Speed.exit, carrier: Speed.carrier, secs: kind === 'compare' ? 5 : Speed.secs, streams: Speed.streams });
      Speed.jobId = r.id; Speed.job = null;
      clearInterval(Speed.poll);
      Speed.poll = setInterval(async () => {
        try {
          Speed.job = await api('jobs/' + Speed.jobId);
          if (S.page === 'speed') paint(!busy() || !['ping', 'download', 'upload'].includes(Speed.job.phase));
          if (['done', 'error', 'cancelled'].includes(Speed.job.phase)) clearInterval(Speed.poll);
        } catch (e) { clearInterval(Speed.poll); }
      }, 500);
    } catch (e) { toast(e.message, true); }
  },
};
function gauge(v, phase) {
  const top = v > 1000 ? 10000 : v > 500 ? 1000 : v > 100 ? 500 : 100;
  const a0 = Math.PI * .8, a1 = Math.PI * 2.2, f = Math.min(1, v / top);
  const pt = (a, r) => [160 + r * Math.cos(a), 160 + r * Math.sin(a)];
  const arc = (from, to, r) => { const [x0, y0] = pt(from, r), [x1, y1] = pt(to, r); return `M${x0},${y0} A${r},${r} 0 ${to - from > Math.PI ? 1 : 0} 1 ${x1},${y1}`; };
  const col = phase === 'upload' ? 'var(--r1)' : 'var(--r0)';
  const ticks = [0, .25, .5, .75, 1].map(k => { const [x, y] = pt(a0 + (a1 - a0) * k, 112); return `<text x="${x}" y="${y + 4}" text-anchor="middle" class="u" style="font-size:11px">${Math.round(top * k)}</text>`; }).join('');
  return `<svg viewBox="0 0 320 250" role="img" aria-label="${fmtN(v)} Mbps" style="direction:ltr">
    <path d="${arc(a0, a1, 135)}" stroke="var(--line)" stroke-width="16" fill="none" stroke-linecap="round"/>
    ${f > 0.002 ? `<path d="${arc(a0, a0 + (a1 - a0) * f, 135)}" stroke="${col}" stroke-width="16" fill="none" stroke-linecap="round"/>` : ''}
    ${ticks}<text x="160" y="170" text-anchor="middle" class="v">${fmtN(v)}</text><text x="160" y="196" text-anchor="middle" class="u">Mbps · ${esc(t('ph_' + (phase === 'error' || phase === 'cancelled' ? 'done' : phase)))}</text></svg>`;
}
function liveChart(j) {
  const H = 180, tot = j.secs;
  const all = [...j.down_samples, ...j.up_samples];
  const mx = niceTop(Math.max(1, ...all.map(s => s.mbps)));
  const warm = Math.min(tot / 4, 3);
  return fitBox('chart', W => {
    const L = 52, PW = W - L;
    const x = (s, off) => L + (off + s.t) / (2 * tot) * PW;
    const y = v => H - 22 - v / mx * (H - 32);
    const line = (ss, off, c) => ss.length > 1 ? `<path d="${ss.map((s, i) => `${i ? 'L' : 'M'}${x(s, off).toFixed(1)},${y(s.mbps).toFixed(1)}`).join('')}" fill="none" stroke="${c}" stroke-width="2"/>` : '';
    const wx = warm / (2 * tot) * PW;
    const grid = [0, .5, 1].map(f => `<line x1="${L}" x2="${W}" y1="${y(f * mx)}" y2="${y(f * mx)}" stroke="var(--line)"/><text class="axis" x="${L - 8}" y="${y(f * mx) + 4}" text-anchor="end">${Math.round(f * mx)}</text>`).join('');
    return `<svg viewBox="0 0 ${W} ${H}" style="height:${H}px">${grid}
    <rect x="${L}" y="10" width="${wx}" height="${H - 32}" fill="var(--line)" opacity=".45"/>
    <rect x="${L + PW / 2}" y="10" width="${wx}" height="${H - 32}" fill="var(--line)" opacity=".45"/>
    <line x1="${L + PW / 2}" x2="${L + PW / 2}" y1="10" y2="${H - 22}" stroke="var(--line2)"/>
    ${line(j.down_samples, 0, 'var(--r0)')}${line(j.up_samples, tot, 'var(--r1)')}
    <text class="axis" x="${L - 8}" y="${H - 6}" text-anchor="end">Mbps</text>
    <text class="axis" x="${L + PW / 4}" y="${H - 6}" text-anchor="middle">${t('down')}</text>
    <text class="axis" x="${L + 3 * PW / 4}" y="${H - 6}" text-anchor="middle">${t('up')}</text></svg>`;
  }, 600);
}

/* ================================================================= commands */
const Commands = {
  html() {
    const ex = S.ov.exits[0];
    const c = (title, desc, cmd) => `<section class="panel body"><h3>${title}</h3>${desc ? `<p>${desc}</p>` : ''}<div class="code"><code>${esc(cmd)}</code><button class="iconbtn" data-copy="${esc(cmd)}" title="${t('copy')}">${icon('copy')}</button></div></section>`;
    const fa = LANG === 'fa';
    return head(t('commands'), t('cmd_sub')) + `<div class="cmds">
      ${c(fa ? 'وضعیت تانل‌ها' : 'Tunnel status', fa ? 'تانل فعال هر خروجی، سرعت‌ها و جابه‌جایی‌ها.' : 'Active tunnel of each exit, speeds and switches.', 'sudo fastlane status')}
      ${c(fa ? 'ویزارد' : 'Wizard', fa ? 'ساخت سرور خروجی، ورودی یا تستر؛ و حذف.' : 'Create an exit, an entry or a tester; or uninstall.', 'sudo fastlane')}
      ${c(fa ? 'دعوت‌نامه‌ی تازه (روی سرور خارج)' : 'New invite (on the exit server)', fa ? 'برای یک سرور ایران دیگر.' : 'For another Iran server.', 'sudo fastlane invite iran2')}
      ${c(fa ? 'بررسی مسیر قبل از نصب' : 'Probe a path before installing', fa ? 'همه‌ی تانل‌های یک دعوت‌نامه را امتحان می‌کند و گزارش می‌دهد.' : 'Tries every tunnel of an invite and reports.', 'sudo fastlane probe --invite FL2:...')}
      ${c(fa ? 'گزارش زنده‌ی سرویس' : 'Live service log', '', 'sudo journalctl -u fastlane -f')}
      ${c(fa ? 'ری‌استارت سرویس' : 'Restart the service', '', 'sudo systemctl restart fastlane')}
      ${c(fa ? 'بازنشانی رمز پنل' : 'Reset the panel password', '', 'sudo fastlane panel-passwd')}
      ${ex ? c(fa ? `پینگ داخل تانل ${exitLabel(ex)}` : `Ping inside the ${exitLabel(ex)} tunnel`, '', `ping -c 5 ${ex.peer || '10.77.' + ex.index + '.1'}`) : ''}
      ${c(fa ? 'به‌روزرسانی' : 'Update', fa ? 'تنظیمات می‌ماند.' : 'Settings are kept.', 'curl -fsSL https://raw.githubusercontent.com/amirhosseintowfighi/tunnel/main/lane/install.sh | sudo bash')}
      ${c(fa ? 'API با توکن' : 'API with a token', fa ? 'توکن را در تنظیمات ← API بسازید.' : 'Create the token in Settings → API.', `curl -sk -H "Authorization: Bearer fl_..." ${location.origin}${location.pathname}api/overview`)}
      ${c(fa ? 'حذف کامل' : 'Remove everything', '', 'sudo fastlane uninstall')}
    </div>`;
  },
  bind(root) { $$('[data-copy]', root).forEach(b => b.onclick = () => copy(b.dataset.copy)); },
};
document.addEventListener('click', e => { const b = e.target.closest('[data-copy]'); if (b && !b.onclick) copy(b.dataset.copy); });

/* ================================================================= logs */
/* ---------------------------------------------------------------- servers */
const Servers = {
  list: null,
  enter() { Servers.load(); clearInterval(Servers.iv); Servers.iv = setInterval(() => { if (S.page !== 'servers') return clearInterval(Servers.iv); if (S.live) Servers.load(); }, 10000); },
  async load() { try { Servers.list = await api('servers'); if (S.page === 'servers') paint(true); } catch (e) {} },
  card(v) {
    const dot = !v.checked ? '' : !v.ok ? 'bad' : v.exits_up < v.exits ? 'warn' : 'ok';
    const state = !v.checked ? t('srv_checking') : !v.ok ? t('srv_unreach') : v.exits_up < v.exits ? t('srv_some_down') : t('h_ok');
    const mem = v.mem_total ? Math.round(100 * v.mem_used / v.mem_total) : 0;
    return `<article class="panel exitcard srvcard${v.ok ? '' : ' off'}" style="--route:var(--${dot || 'line2'})">
      <div class="top"><div><h3>${esc(v.name)}</h3><div class="host"><span class="ltr">${esc(v.host || new URL(v.url).hostname)}</span>${v.ip ? ` · <span class="ltr">${esc(v.ip)}</span>` : ''}</div></div>
        <div class="state"><span class="dot ${dot}"></span>${state}</div></div>
      ${v.ok ? `<div class="figs"><div><span>${t('down')}</span><b>${R(v.rx_bps)}</b></div><div><span>${t('up')}</span><b>${R(v.tx_bps)}</b></div><div><span>${t('today')}</span><b>${B(v.today.rx + v.today.tx)}</b></div></div>
        <dl class="kv"><dt>${t('srv_exits')}</dt><dd>${t('srv_of', v.exits_up, v.exits)}${(v.down || []).length ? ` <span class="bad-t ltr">${(v.down || []).map(esc).join(', ')}</span>` : ''}</dd>
          <dt>${t('ports')}</dt><dd><span class="num">${v.ports}</span>${v.ports_closed ? ` <span class="faint">(${t('srv_closed_n', v.ports_closed)})</span>` : ''}</dd>
          <dt>CPU · RAM</dt><dd class="num">${fmtN(v.cpu, 0)}% · ${mem}%</dd>
          <dt>${t('version')}</dt><dd class="ltr">${esc(v.version)}${S.update?.latest && v.version !== S.update.latest ? ` <span class="tag warn">${t('srv_old')}</span>` : ''}</dd></dl>`
        : `<p class="msg err" style="margin:0">${esc(v.error || '')}</p>`}
      <div class="acts"><a class="btn sm" href="${esc(v.url)}" target="_blank" rel="noopener">${t('srv_open')}</a><span style="flex:1"></span>
        <button class="btn sm ghost danger" data-srm="${esc(v.name)}" aria-label="${t('remove')}">${icon('trash')}</button></div>
    </article>`;
  },
  html() {
    const l = Servers.list;
    const h = head(t('servers'), t('servers_sub'), `<button class="btn pri" id="addSrv">${icon('plus')}${t('add_server')}</button>`);
    if (!l) return h + `<div class="panel empty">${t('loading')}</div>`;
    if (!l.length) return h + `<div class="panel empty"><h3>${t('srv_none_title')}</h3><div>${t('srv_none')}</div><button class="btn pri" id="addSrv2">${icon('plus')}${t('add_server')}</button></div>`;
    const up = l.filter(v => v.ok).length;
    return h + `<p class="mute" style="margin:-6px 0 16px">${t('srv_summary', up, l.length)}</p><div class="exits">${l.map(Servers.card).join('')}</div>`;
  },
  bind(root) {
    $$('#addSrv,#addSrv2', root).forEach(b => b.onclick = Servers.add);
    $$('[data-srm]', root).forEach(b => b.onclick = async () => { if (await confirmBox(`${t('remove')}: ${b.dataset.srm}`, t('remove'), true)) { await post('servers/remove', { name: b.dataset.srm }).catch(e => toast(e.message, true)); Servers.load(); } });
  },
  add() {
    modal(`<h2>${t('add_server')}</h2><div class="form">
      <div class="field"><label for="sn">${t('display_name')}</label><input type="text" id="sn" dir="ltr" maxlength="32" placeholder="tehran-2"></div>
      <div class="field"><label for="su">${t('srv_url')}</label><input type="text" id="su" dir="ltr" placeholder="https://5.6.7.8:2244/k7m2xq9p4d/"><span class="hint">${t('srv_url_hint')}</span></div>
      <div class="field"><label for="sk">${t('srv_token')}</label><input type="password" id="sk" dir="ltr" placeholder="fl_…"><span class="hint">${t('srv_token_hint')}</span></div>
      <span class="msg" id="sm"></span></div>
      <div class="foot"><button class="btn" id="sx">${t('cancel')}</button><button class="btn pri" id="sa">${t('add_server')}</button></div>`, m => {
      $('#sx', m).onclick = closeOverlay;
      $('#sa', m).onclick = async () => {
        const b = $('#sa', m); b.disabled = true; $('#sm', m).className = 'msg'; $('#sm', m).textContent = t('srv_checking');
        try { await post('servers', { name: $('#sn', m).value, url: $('#su', m).value, token: $('#sk', m).value }); closeOverlay(); toast(t('saved')); Servers.load(); }
        catch (e) { msgOut($('#sm', m), e); b.disabled = false; }
      };
    });
  },
};

const Logs = {
  lines: [], follow: true,
  enter() { Logs.load(); clearInterval(Logs.iv); Logs.iv = setInterval(() => { if (S.page !== 'logs') return clearInterval(Logs.iv); if (S.live && Logs.follow) Logs.load(); }, 4000); },
  async load() { try { Logs.lines = await api('logs'); Logs.draw(); } catch (e) {} },
  draw() {
    const p = $('#lg');
    if (!p) return;
    p.innerHTML = Logs.lines.map(l => { const c = /fail|error|not started|down|refused/i.test(l) ? 'e' : /warn|switch|ACTIVE|moved/i.test(l) ? 'w' : / is up|added|login from/.test(l) ? 'a' : ''; return c ? `<span class="${c}">${esc(l)}</span>` : esc(l); }).join('\n');
    if (Logs.follow) p.scrollTop = p.scrollHeight;
  },
  html() {
    return head(t('logs'), t('logs_sub'), `<label style="display:flex;gap:8px;align-items:center"><button class="switch" role="switch" id="lfol" aria-checked="${Logs.follow}"></button>${t('follow')}</label><button class="btn" id="lref">${icon('restart')}${t('refresh')}</button>`) +
      `<pre class="log" id="lg"></pre>`;
  },
  bind(root) {
    Logs.draw();
    $('#lref', root).onclick = Logs.load;
    $('#lfol', root).onclick = e => { Logs.follow = !Logs.follow; e.currentTarget.setAttribute('aria-checked', Logs.follow); };
  },
};
