'use strict';
/* Pages of the FastLane panel. Each has html() and optionally bind(root) and enter(). */

const GAP = ' <span style="display:inline-block;width:10px"></span>'; // sets two facts on one line apart
const of = (what, dir) => (LANG === 'fa' ? `${t(what)} ${t(dir)}` : `${t(dir)}, ${t(what)}`);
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
    return `${upd}${head(t('dash'), '', `${ov.exits.length ? `<a class="btn" href="#/map">${icon('map')}${t('map_open')}</a>` : ''}<button class="btn pri" id="addExit">${icon('plus')}${t('add_exit')}</button>`)}
    <section class="panel" aria-label="${t('dash')}">
      ${ov.exits.length ? `<div class="routemap">${routeMap(ov)}</div>` : `<div class="empty">${art('exits')}<h3>${t('no_exits_title')}</h3><div>${t('no_exits')}</div><button class="btn pri" id="addExit2">${icon('plus')}${t('add_exit')}</button></div>`}
      <div class="readouts">
        <div><div class="lbl">${t('nic')} <span class="faint ltr">${esc(n.iface || '')}</span></div>
          <div class="val num"><i>↓</i> ${R(n.rx_bps)} &nbsp;<i>↑</i> ${R(n.tx_bps)}</div>
          <div class="sub">${t('today')} <span class="num">${Bt((ov.nic_today?.rx || 0) + (ov.nic_today?.tx || 0))}</span>${GAP}${t('month')} <span class="num">${Bt((ov.nic_month?.rx || 0) + (ov.nic_month?.tx || 0))}</span></div></div>
        <div><div class="lbl">${t('ping')}</div><div class="val num">${avgPing ? fmtN(avgPing, 0) : '—'}<small>ms</small></div>
          <div class="sub">${rtts.length ? `${t('min')} <span class="num">${fmtN(Math.min(...rtts), 0)}</span>${GAP}${t('max')} <span class="num">${fmtN(Math.max(...rtts), 0)}</span>` : ''}</div></div>
        <div><div class="lbl">${t('cpu')}</div><div class="val num lvl-${lvl(n.cpu)}">${fmtN(n.cpu || 0, 0)}<small>%</small></div>
          <div class="sub">${t('busiest_core')} <span class="num">${fmtN(n.top_core || 0, 0)}%</span></div></div>
        <div><div class="lbl">${t('memory')}</div><div class="val num lvl-${lvl(memPct)}">${fmtN(memPct, 0)}<small>%</small></div>
          <div class="sub num">${Bt(n.mem_used)} / ${Bt(n.mem_total)}</div></div>
      </div>
    </section>
    <div class="split" style="margin-top:20px">
      <section class="panel"><header><h2>${t('traffic_hour')}</h2><span class="sp"></span>
        <div class="legend"><span><i class="swatch" style="background:var(--r0)"></i>${t('down')}</span><span><i class="swatch" style="background:var(--r1)"></i>${t('up')}</span></div></header>
        <div class="body">${h ? lineChart([{ name: t('down'), color: 'var(--r0)', points: h['tun.rx']?.points || [] }, { name: t('up'), color: 'var(--r1)', points: h['tun.tx']?.points || [] }], { step: h['tun.rx']?.step || 10, height: 230 }) : ''}</div></section>
      <section class="panel"><header><h2>${t('events')}</h2></header><div class="body">${eventList(ov.events, 6)}</div></section>
    </div>
    <section class="panel" style="margin-top:20px"><dl class="facts">
      ${[[t('server'), `<span class="ltr">${esc(n.host || '')}</span> <span class="mute ltr">${esc(n.ip || '')}</span>`],
        [t('healthy'), `<span class="num">${healthy} / ${ov.exits.length}</span>`],
        [t('forwarded'), `<span class="num">${ov.forwards.length}</span>`],
        [t('uptime'), dur(n.uptime)], [t('service_uptime'), dur(ov.service_uptime)],
        [t('bbr'), n.bbr ? t('on') : `<a class="tag warn" href="#/settings" data-sec="system">${t('off')}</a>`],
        ...(ov.dns ? [['DNS', `<a href="#/dns">${V6.dns(ov.dns)}</a>`]] : []), ...(ov.dns?.aaaa ? [['DNS (AAAA)', `<a href="#/dns">${V6.dns(ov.dns.aaaa)}</a>`]] : []),
        [t('kernel'), `<span class="ltr">${esc(n.kernel || '')}</span>`, 1], [t('cores'), `<span class="num">${n.cores || '?'}</span>`], [t('version'), `<span class="ltr">${esc(ov.version || '')}</span>`],
      ].map(([k, v]) => `<div><dt>${k}</dt><dd>${v}</dd></div>`).join('')}
    </dl></section>`;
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
    return `<li>${signal(cls !== 'bad', cls || 'none')}<span>${esc(LANG === 'fa' && e.text_fa ? e.text_fa : e.text)}</span><time>${ago(e.at)}</time></li>`;
  }).join('')}</ul>`;
}

/* The route map: this server on one side, every exit on the other, and the
   mountain between them. Each exit is a road, as wide as its live traffic; the
   name written inside the mountain is the tunnel it takes. */
function routeMap(ov) {
  return fitBox('rmap', W => drawRouteMap(ov, W), 1100);
}
function drawRouteMap(ov, W) {
  const ex = ov.exits, n = ov.node || {};
  const small = W < 700, row = small ? 86 : 76, top = small ? 66 : 74;
  const H = Math.max(small ? 230 : 270, top + ex.length * row + 6);
  const rtl = dirRTL(), X = v => (rtl ? W - v : v).toFixed(1);
  const mL = small ? 38 : W * .2, mR = small ? W * .42 : W * .66, mw = mR - mL;
  // the massif, as [part of its width, part of its height]
  const M = [[0, 1], [.05, .6], [.12, .27], [.2, .24], [.3, .1], [.38, 0], [.43, .03], [.55, .2], [.63, .16], [.8, .22], [.88, .26], [.95, .6], [1, 1]];
  const at = p => [mL + p[0] * mw, 10 + (small && p[1] < .27 ? .27 - (.27 - p[1]) * .45 : p[1]) * (H - 10)]; // no needle on a phone
  const poly = ps => ps.map((p, i) => { const [x, y] = at(p); return `${i ? 'L' : 'M'}${X(x)},${y.toFixed(1)}`; }).join('') + 'Z';
  const side = (y, l) => { // where the slope is at this height: left (in) or right (out)
    const f = (y - 10) / (H - 10), a = l ? [.12, .27] : [.88, .26], m = l ? [.05, .6] : [.95, .6];
    const [p, q] = f < .6 ? [a, m] : [m, [l ? 0 : 1, 1]];
    return mL + mw * (p[0] + (q[0] - p[0]) * Math.max(0, (f - p[1]) / (q[1] - p[1])));
  };
  const maxRate = Math.max(1e6, ...ex.map(e => e.rx_bps + e.tx_bps));
  const srcX = small ? 20 : 62, end = small ? mR + 22 : mR + W * .07;
  const y0 = top + (H - top - 6 - ex.length * row) / 2 + row / 2, cy = y0 + (ex.length - 1) * row / 2;
  let roads = '', bores = '', labels = '';
  ex.forEach((e, i) => {
    const y = y0 + i * row, col = `var(--r${i % 6})`, rate = e.rx_bps + e.tx_bps;
    const open = e.health === 'ok' || e.health === 'degraded';
    const w = open ? 7 + 13 * Math.sqrt(rate / maxRate) : 4;
    const inX = side(y, true), out = side(y), mx = (srcX + inX) / 2;
    const d = `M${X(srcX)},${cy} C${X(mx)},${cy} ${X(mx)},${y} ${X(inX)},${y} L${X(inX + 16)},${y}`, d2 = `M${X(out - 8)},${y} L${X(end)},${y}`;
    const paint = p => `<path class="flow" d="${p}" stroke="${open ? col : 'var(--line2)'}" stroke-width="${w.toFixed(1)}"/>${open && rate > 2e4 ? `<path class="pulse" d="${p}"/>` : ''}`;
    roads += paint(d) + (open ? paint(d2) : '');
    const r = 15;
    bores += `<path class="bore" d="M${X(inX + 12)},${y} L${X(out - 22)},${y}" stroke="${open ? col : 'var(--faint)'}"/>
      <path d="M${X(out - r - 4)},${y + 12} v-12 a${r},${r} 0 0 ${1} ${2 * r},0 v12z" ${rtl ? `transform="translate(${-2 * r},0)"` : ''} fill="var(--road)"/>
      ${open ? '' : `<path d="M${X(out - 4) - 5},${y - 7} l10,10 m0,-10 l-10,10" stroke="var(--bad)" stroke-width="3" stroke-linecap="round" fill="none"/>`}`;
    if (!small && open) labels += `<text class="carrier" x="${X(mL + mw * .5)}" y="${y - 10}" text-anchor="middle">${esc(e.active || '')}</text>`;
    const lx = X(end + 14), a = rtl ? 'end' : 'start';
    const ping = (e.carriers || []).find(c => c.name === e.active)?.rtt_ms;
    const second = open ? `↓ ${Rt(e.rx_bps)}   ↑ ${Rt(e.tx_bps)}` : healthText(e);
    labels += `<g class="exit" data-exit="${esc(e.name)}" tabindex="0" role="button" aria-label="${esc(exitLabel(e))}">
      <rect x="${rtl ? 2 : X(end + 4)}" y="${y - 30}" width="${W - end - 6}" height="62" rx="14" fill="transparent" stroke="transparent" stroke-width="2"/>
      <text class="exit-name" x="${lx}" y="${y - 4}" text-anchor="${a}">${esc(exitLabel(e))}</text>
      <text class="rate" x="${lx}" y="${y + 18}" text-anchor="${a}"${open ? '' : ' style="fill:var(--bad)"'}>${esc(second)}${W > 860 && open && ping ? `   ${fmtN(ping, 0)} ms` : ''}</text>
      ${small && open ? `<text class="sub" x="${lx}" y="${y + 37}" text-anchor="${a}">${esc(e.active || '')}${ping ? `  ${fmtN(ping, 0)} ms` : ''}</text>` : ''}</g>`;
  });
  const total = ex.reduce((a, e) => a + e.rx_bps + e.tx_bps, 0);
  const sa = rtl ? 'end' : 'start', sx = X(small ? 6 : 22), sy = small ? 20 : cy + 42;
  return `<svg viewBox="0 0 ${W} ${H}" style="direction:ltr;height:${H}px" role="img" aria-label="${t('dash_sub')}">${roads}
    <path d="${poly(M)}" fill="var(--mid)"/><path d="${poly([[.38, 0], [.43, .03], [.55, .2], [.63, .16], [.8, .22], [.88, .26], [.95, .6], [1, 1], [.52, 1], [.45, .62], [.48, .36]])}" fill="var(--mid2)"/>
    <path d="${poly([[.3, .1], [.38, 0], [.43, .03], [.5, .13], [.47, .17], [.43, .12], [.39, .2], [.345, .13], [.3, .16]])}" fill="var(--snow)"/>
    ${bores}<circle cx="${X(srcX)}" cy="${cy}" r="13" fill="var(--text)"/><circle cx="${X(srcX)}" cy="${cy}" r="5" fill="var(--lamp)"/>
    <text class="node-label" x="${sx}" y="${sy}" text-anchor="${sa}">${esc(n.host || t('this_server'))}</text>
    <text class="sub" x="${sx}" y="${sy + 21}" text-anchor="${sa}">${esc(Rt(total))}</text>${labels}</svg>`;
}

/* ================================================================= exits */
const Exits = {
  html() {
    const ex = S.ov.exits;
    let h = head(t('exits'), '', `<button class="btn pri" id="addExit">${icon('plus')}${t('add_exit')}</button>`);
    if (!ex.length) return h + `<div class="panel empty">${art('exits')}<h3>${t('no_exits_title')}</h3><div>${t('no_exits')}</div><button class="btn pri" id="addExit2">${icon('plus')}${t('add_exit')}</button></div>`;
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
  const open = e.health === 'ok' || e.health === 'degraded';
  return `<article class="panel exitcard">
    ${portal(routeVar(e.name), open)}
    <div><h3>${esc(exitLabel(e))}</h3><div class="host"><span class="ltr">${esc(e.host)}</span>${e.label ? `<span class="ltr">${esc(e.name)}</span>` : ''}</div>
      <div class="state">${signal(open, off ? 'none' : healthDot(e.health))}${healthText(e)}${act?.up ? `<span class="mute num">${fmtN(act.rtt_ms, 0)} ms</span>` : ''}</div></div>
    <div class="figs"><div><span>${t('down')}</span><b>${R(e.rx_bps)}</b></div><div><span>${t('up')}</span><b>${R(e.tx_bps)}</b></div><div><span>${t('today')}</span><b>${B(e.today.rx + e.today.tx)}</b></div></div>
    <div class="lanes">${(e.carriers || []).filter(c => c.proto !== 'link').map(c => `<span class="lane${c.name === e.active ? ' active' : c.up ? '' : ' down'}" title="${c.blocked ? t('risk_off') : c.name === e.active ? t('in_use') : c.up ? t('open') : off ? t('off') : t('h_down')}">${signal(c.up, off ? 'none' : undefined)}<span class="ltr">${esc(c.name)}</span></span>`).join('')}</div>
    ${e.rate_mbit || e.quota_gb || e.pinned ? `<div class="lanes limits" style="border:0;padding:0;margin-top:8px">
      ${e.pinned ? `<span class="tag warn">${t('pinned')}: <span class="ltr">${esc(e.pinned)}</span></span>` : ''}
      ${e.rate_mbit ? `<span class="tag">${t('rate_cap')}: <span class="num">${e.rate_mbit}</span></span>` : ''}
      ${e.quota_gb ? `<span class="tag">${t('quota_month')}: <span class="num">${Bt(e.month.rx + e.month.tx)} / ${e.quota_gb} GB</span></span>` : ''}</div>` : ''}
    <div class="acts">
      <button class="btn sm ghost" data-open="${esc(e.name)}">${icon('edit')}${t('details')}</button>
      <a class="btn sm ghost" href="#/speed" data-speed="${esc(e.name)}" ${off ? 'aria-disabled="true"' : ''}>${icon('gauge')}${t('test')}</a>
      <button class="btn sm ghost" data-restart="${esc(e.name)}" ${e.disabled ? 'disabled' : ''}>${icon('restart')}${t('restart')}</button>
      <button class="btn sm ${e.disabled ? 'pri' : 'ghost'}" data-power="${esc(e.name)}" data-on="${e.disabled ? 1 : 0}">${icon('power')}${e.disabled ? t('turn_on') : t('turn_off')}</button>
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

// probeTable shows what a probe of an invite found so far.
function probeTable(p) {
  const over = p.phase === 'done' || p.phase === 'cancelled';
  const rows = p.rows.map(r => {
    const tested = !!r.speed_at && !r.speed_at.startsWith('0001');
    const [cls, txt] = r.blocked ? ['warn', t('risk_off')] : !r.up && !r.note && !over ? ['', t('pr_wait')] : !r.up ? ['bad', t('h_down')] :
      !tested && !over ? ['', t('testing')] : r.verdict === 'cut' ? ['bad', t('v_cut')] : r.verdict === 'weak' ? ['warn', t('v_weak')] : ['ok', t('open')];
    return `<tr><td><b class="ltr">${esc(r.name)}</b></td><td><span class="tag ${cls}">${txt}</span></td>
      <td class="num">${r.up ? fmtN(r.rtt_ms, 0) + ' ms' : ''}</td><td class="num">${r.up && tested ? `↓ ${fmtN(r.down_mbps)}${GAP}↑ ${fmtN(r.up_mbps)}` : ''}</td></tr>`;
  }).join('');
  const sum = p.phase === 'done' ? (p.good + p.weak ? t('pr_good', p.good, p.rows.length) : t('pr_none')) : p.phase === 'cancelled' ? '' : t('pr_run');
  return `<div class="scroll"><table class="tbl"><tbody>${rows}</tbody></table></div><p class="${p.phase === 'done' && !(p.good + p.weak) ? 'msg err' : 'mute'}" role="status">${sum}</p>`;
}

function addExitModal() {
  modal(`<h2>${t('add_exit')}</h2><p>${t('no_exits')}</p>
    <form class="form" id="af">
      <div class="field"><label for="ai">${t('invite')}</label><textarea id="ai" required spellcheck="false"></textarea></div>
      <div class="row2"><div class="field"><label for="an">${t('exit_id')}</label><input type="text" id="an" dir="ltr"></div>
      <div class="field"><label for="al">${t('display_name')}</label><input type="text" id="al"></div></div>
      <div id="apr"></div>
      <div class="msg err" id="am"></div>
      <div class="foot"><button type="button" class="btn" id="ac">${t('cancel')}</button><button type="button" class="btn" id="at">${icon('gauge')}${t('pr_test')}</button><button class="btn pri" id="aok">${t('add_exit')}</button></div>
    </form>`, m => {
    let id = '';
    const alive = b => document.contains(b);
    const stop = x => post(`probe/${x}/cancel`).catch(() => {});
    $('#ac', m).onclick = () => { if (id) stop(id); closeOverlay(); };
    $('#at', m).onclick = async () => {
      const inv = $('#ai', m).value.trim(), btn = $('#at', m), out = $('#apr', m), msg = $('#am', m);
      if (!inv) return $('#ai', m).focus();
      msg.textContent = ''; btn.disabled = true;
      try {
        const mine = id = (await post('probe', { invite: inv })).id;
        for (;;) {
          let p;
          for (let n = 0; !p; n++) try { p = await api('probe/' + mine); } catch (er) { if (n > 4) throw er; await new Promise(r => setTimeout(r, 1000)); }
          if (!alive(btn)) { if (id === mine) stop(mine); return; }
          if (id !== mine) break;
          out.innerHTML = probeTable(p);
          if (p.phase === 'done' || p.phase === 'cancelled') { id = ''; break; }
          await new Promise(r => setTimeout(r, 1000));
        }
      } catch (er) { msg.textContent = er.message; id = ''; }
      btn.disabled = false;
    };
    $('#af', m).onsubmit = async e => {
      e.preventDefault();
      const ok = $('#aok', m), msg = $('#am', m); ok.disabled = true; id = '';
      try {
        await post('exits', { invite: $('#ai', m).value.trim(), name: $('#an', m).value.trim(), label: $('#al', m).value.trim() });
        closeOverlay(); toast(t('exit_added')); refresh();
      } catch (er) { msg.textContent = er.message; ok.disabled = false; }
    };
  });
}

// replaceModal gives an exit a new invite; the server goes back by itself if it does not work.
function replaceModal(name) {
  modal(`<h2>${t('ri_title', esc(exitLabel(exitByName(name))))}</h2><p>${t('ri_hint')}</p>
    <form class="form" id="rf">
      <div class="field"><label for="ri">${t('invite')}</label><textarea id="ri" required spellcheck="false"></textarea></div>
      <p class="mute" id="rw" role="status"></p><div class="msg err" id="rm"></div>
      <div class="foot"><button type="button" class="btn" id="rc">${t('cancel')}</button><button class="btn pri" id="ro">${t('ri_go')}</button></div>
    </form>`, m => {
    $('#rc', m).onclick = closeOverlay;
    $('#rf', m).onsubmit = async e => {
      e.preventDefault();
      const b = $('#ro', m), msg = $('#rm', m), wait = $('#rw', m);
      b.disabled = true; msg.textContent = ''; wait.textContent = t('ri_wait');
      try {
        await post(`exits/${encodeURIComponent(name)}/invite`, { invite: $('#ri', m).value.trim() });
        if (document.contains(b)) closeOverlay();
        toast(t('ri_done')); refresh();
      } catch (er) {
        if (!document.contains(b)) return toast(er.message, true);
        msg.textContent = er.message; wait.textContent = ''; b.disabled = false;
      }
    };
  });
}

// riskModal shows what is dangerous about a tunnel; it runs only after a tick.
async function riskModal(name, carrier) {
  const c = (exitByName(name)?.carriers || []).find(x => x.name === carrier);
  if (!c?.risk) return;
  const back = () => { closeOverlay(); exitDrawer(name); };
  const send = async on => {
    try { await post(`exits/${encodeURIComponent(name)}/approve`, { carrier, on, accept: on }); toast(t('saved')); await refresh(); } catch (er) { toast(er.message, true); }
    back();
  };
  if (!c.blocked && !c.unconfirmed) {
    if (await confirmBox(`${t('risk_stop')}: ${carrier}`, t('risk_stop'), true)) return send(false);
    return back();
  }
  let txt;
  try { txt = (await api('risks'))[c.risk]; } catch (er) { return toast(er.message, true); }
  modal(`<h2>${t('risk_title', esc(carrier))}</h2><p>${esc(txt[LANG] || txt.en)}</p>
    <p class="mute">${t('risk_exit')} <code class="ltr">fastlane carriers approve ${esc(carrier)}</code></p>
    <label style="display:flex;gap:8px;align-items:center"><input type="checkbox" id="rka"> <span>${t('risk_accept')}</span></label>
    <div class="foot"><button class="btn" id="rkc">${t('cancel')}</button>${c.unconfirmed ? `<button class="btn danger" id="rks">${t('risk_stop')}</button>` : ''}<button class="btn pri" id="rky" disabled>${c.unconfirmed ? t('confirm') : t('risk_on')}</button></div>`, m => {
    $('#rka', m).onchange = e => { $('#rky', m).disabled = !e.target.checked; };
    $('#rkc', m).onclick = back;
    if ($('#rks', m)) $('#rks', m).onclick = () => send(false);
    $('#rky', m).onclick = () => send(true);
  });
}

function exitDrawer(name, tab) {
  const e0 = exitByName(name);
  if (!e0) return;
  const dr = drawer(`<span class="swatch" style="background:${routeVar(name)};width:20px;height:6px"></span> ${esc(exitLabel(e0))}`,
    [['ov', t('overview')], ['tun', t('tn_tab')], ['doc', t('doctor')], ['lim', t('limits')], ['route', t('routing')], ['man', t('manage')]],
    tab => {
      const e = exitByName(name);
      if (!e) return '';
      if (tab === 'ov') return exitOverview(e);
      if (tab === 'tun') return Tunnels.view(e);
      if (tab === 'doc') return doctorView(e);
      if (tab === 'lim') return `<section class="panel"><div class="body form">
        <p class="mute" style="margin:0">${t('limits_hint')}</p>
        <div class="row2"><div class="field"><label for="lr">${t('rate_cap')}</label><input type="number" id="lr" min="0" step="1" value="${e.rate_mbit || ''}" dir="ltr"></div>
        <div class="field"><label for="lq">${t('quota_month')}</label><input type="number" id="lq" min="0" step="1" value="${e.quota_gb || ''}" dir="ltr">
        <span class="hint">${t('month')}: ${Bt(e.month.rx + e.month.tx)}</span></div></div>
        <div><button class="btn pri" id="ls">${t('save')}</button></div></div></section>`;
      if (tab === 'route') return `<section class="panel"><div class="body form">
        <p class="mute" style="margin:0">${t('routing_hint')}</p>
        <div class="field"><label for="rs">${t('route_from')}</label><input type="text" id="rs" dir="ltr" value="${esc((e.sources || []).join(', '))}" placeholder="10.8.0.0/24, 2001:db8::/32"></div>
        <div class="field"><label for="rd">${t('route_to')}</label><input type="text" id="rd" dir="ltr" value="${esc((e.dests || []).join(', '))}"></div>
        <div><button class="btn pri" id="rsv">${t('save')}</button></div></div></section>`;
      return `<section class="panel"><div class="body form">
        <div class="field"><label for="ml">${t('display_name')}</label><input type="text" id="ml" value="${esc(e.label || '')}" placeholder="${esc(e.name)}"><span class="hint">${t('display_hint')}</span></div>
        <div class="field"><label for="mcc">${t('b_country')}</label><select id="mcc">${countryOptions(e.country)}</select><span class="hint">${t('b_country_hint')}</span></div>
        <div><button class="btn pri" id="mls">${t('save')}</button></div></div></section>
        <section class="panel"><div class="body" style="display:flex;gap:8px;flex-wrap:wrap">
          <button class="btn" data-restart="${esc(e.name)}" ${e.disabled ? 'disabled' : ''}>${icon('restart')}${t('restart')}</button>
          <button class="btn" id="mtest" ${e.health === 'off' ? 'disabled' : ''}>${icon('gauge')}${t('test_all')}</button>
          <button class="btn" data-power="${esc(e.name)}" data-on="${e.disabled ? 1 : 0}">${icon('power')}${e.disabled ? t('turn_on') : t('turn_off')}</button>
          <button class="btn" id="mreset">${t('reset_stats')}</button>
          <button class="btn" id="minv">${t('ri_btn')}</button>
          <span style="flex:1"></span><button class="btn danger" id="mdel">${icon('trash')}${t('remove_exit')}</button></div></section>`;
    }, {
      bind: (c, tab) => {
        const enc = encodeURIComponent(name);
        bindExitActions(c);
        if (tab === 'tun') Tunnels.bind(c, name);
        if (tab === 'doc') bindDoctor(c, name);
        if (tab === 'ov') $$('[data-pin]', c).forEach(b => b.onclick = async () => {
          if (!b.dataset.pin) return act(() => post(`exits/${enc}/switch`, { carrier: '' }));
          $$('[data-pin]', c).forEach(x => { x.disabled = true; });
          b.textContent = t('sw_try');
          await act(() => post(`exits/${enc}/switch`, { carrier: b.dataset.pin }), t('sw_done', b.dataset.pin));
          if (!document.contains(b)) return;
          $$('[data-pin]', c).forEach(x => { x.disabled = false; });
          b.textContent = t('use_this');
        });
        if (tab === 'ov') $$('[data-risk]', c).forEach(b => b.onclick = () => riskModal(name, b.dataset.risk));
        if (tab === 'lim') $('#ls', c).onclick = () => act(() => post(`exits/${enc}/limits`, { rate_mbit: +$('#lr', c).value || 0, quota_gb: +$('#lq', c).value || 0 }), t('saved'));
        if (tab === 'route') $('#rsv', c).onclick = () => act(() => post(`exits/${enc}/routing`, { sources: $('#rs', c).value, dests: $('#rd', c).value }), t('saved'));
        if (tab === 'man') {
          $('#mls', c).onclick = () => act(async () => {
            const label = $('#ml', c).value, country = $('#mcc', c).value;
            await post(`exits/${enc}/label`, { label });
            await post(`exits/${enc}/country`, { country });
          }, t('saved'));
          $('#mtest', c).onclick = () => act(() => post(`exits/${enc}/test`), t('test_all') + ' ✓');
          $('#minv', c).onclick = () => replaceModal(name);
          $('#mreset', c).onclick = async () => { if (await confirmBox(t('reset_stats_q'), t('reset_stats'))) act(() => post('traffic/reset', { what: 'exit.' + name }), t('saved')); };
          $('#mdel', c).onclick = async () => {
            if (!(await confirmBox(t('remove_exit_q', exitLabel(exitByName(name))), t('remove'), true))) return;
            try { await api(`exits/${enc}`, { method: 'DELETE' }); closeOverlay(); refresh(); } catch (er) { toast(er.message, true); }
          };
        }
      },
    });
  dr.exit = name;
  if (tab) $(`[data-tab=${tab}]`)?.click();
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
    <div class="faint num" style="display:flex;justify-content:space-between;font-size:13.5px"><span>0</span><span>${fmtN(hi / 1.15, 0)} ms</span></div>`;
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
    <td><b class="ltr">${esc(c.name)}</b><div class="faint ltr" style="font-size:13.5px">${esc(c.proto)}${c.wire ? '/' + esc(c.wire) : ''}${c.dev ? GAP + esc(c.dev) : ''}</div>${c.direction ? `<span class="tag">${t('tn_rev_tag')}</span>` : ''}${Ways.tag(c)}</td>
    <td>${c.blocked ? `<span class="tag warn">${t('risk_off')}</span>` : c.up ? `<span class="tag ${c.verdict === 'cut' ? 'bad' : c.verdict === 'weak' ? 'warn' : 'ok'}">${c.name === e.active ? t('in_use') : t('open')}${c.verdict === 'cut' || c.verdict === 'weak' ? `<br>${t('v_' + c.verdict)}` : ''}</span>` : `<span class="tag ${e.health === 'off' ? '' : 'bad'}">${e.health === 'off' ? t('off') : t('h_down')}</span>`}</td>
    <td class="num">${c.up ? fmtN(c.rtt_ms, 0) + ' ms' : '—'}<div class="faint" style="font-size:13.5px">${c.up ? fmtN(c.loss_pct, 0) + '% ' + t('loss') : ''}</div></td>
    <td class="num">${c.down_mbps ? `↓ ${fmtN(c.down_mbps)}${GAP}↑ ${fmtN(c.up_mbps)}` : '—'}</td>
    <td class="end">${c.up && c.proto !== 'link' && c.name !== e.pinned ? `<button class="btn sm" data-pin="${esc(c.name)}">${t('use_this')}</button>` : ''}${c.risk ? ` <button class="btn sm${c.blocked || c.unconfirmed ? '' : ' ghost'}" data-risk="${esc(c.name)}">${c.blocked || c.unconfirmed ? t('risk_review') : t('risk_stop')}</button>` : ''}</td></tr>
    ${c.unconfirmed ? `<tr class="note"><td colspan="5" style="padding-top:0"><span class="tag warn">${t('risk_confirm')}</span></td></tr>` : ''}
    ${c.shaky ? `<tr class="note"><td colspan="5" style="padding-top:0"><span class="tag warn">${t('shaky')}</span></td></tr>` : ''}
    ${c.note && !c.blocked ? `<tr class="note"><td colspan="5" class="faint" style="font-size:13.5px;padding-top:0">${esc(c.note)}</td></tr>` : ''}`).join('');
  return `<div class="grid g3" style="gap:10px">
      <div class="panel body"><span class="mute">${t('today')}</span><div class="big">${B(e.today.rx + e.today.tx)}</div><div class="faint num">↓ ${Bt(e.today.rx)}${GAP}↑ ${Bt(e.today.tx)}</div></div>
      <div class="panel body"><span class="mute">${t('month')}</span><div class="big">${B(e.month.rx + e.month.tx)}</div><div class="faint">${t('last_month')} <span class="num">${Bt(e.last_month.rx + e.last_month.tx)}</span></div></div>
      <div class="panel body"><span class="mute">${t('total')}</span><div class="big">${B(e.total.rx + e.total.tx)}</div><div class="faint">${e.counted_since ? dateStr(e.counted_since) : ''}</div></div>
    </div>
    <section class="panel"><header><h2>${t('carriers')}</h2><span class="sp"></span>${e.pinned ? `<button class="btn sm" data-pin="">${t('back_auto')}</button>` : `<span class="tag">${t('automatic')}</span>`}</header>
      <div class="body scroll" style="padding-top:6px"><table class="tbl stack"><tbody>${rows}</tbody></table></div></section>
    <section class="panel"><header><h2>${t('addresses')}</h2></header><div class="body"><dl class="kv">
      <dt>${t('exit_address')}</dt><dd class="ltr">${esc(e.host)}</dd>
      <dt>${t('tunnel_addr')}</dt><dd class="ltr">${esc(e.peer || '—')}</dd>
      <dt>${t('switches')}</dt><dd class="num">${e.switches || 0}</dd>
      ${e.uptime ? `<dt>${t('active_carrier')}</dt><dd><span class="ltr">${esc(e.active)}</span>${GAP}<bdi>${dur(e.uptime)}</bdi></dd>` : ''}
    </dl></div></section>
    <section class="panel"><header><h2>${t('events')}</h2></header><div class="body"><ul class="timeline">${(e.events || []).slice(-12).reverse().map(v => `<li>${signal(true, 'none')}<span class="ltr" style="text-align:start">${esc(v.text)}</span><time>${ago(Date.parse(v.at) / 1000)}</time></li>`).join('') || `<li>${t('no_events')}</li>`}</ul></div></section>`;
}

/* ================================================================= ports */
const closedLabel = c => c ? t('closed_' + c) : t('open');
const Ports = {
  html() {
    const fs = S.ov.forwards;
    let h = head(t('ports'), '', `<button class="btn pri" id="newFwd" ${S.ov.exits.length ? '' : 'disabled'}>${icon('plus')}${t('new_forward')}</button>`);
    if (!fs.length) return h + `<div class="panel empty">${art('ports')}<h3>${t('no_ports_title')}</h3><div>${t('no_ports')}</div>${S.ov.exits.length ? `<button class="btn pri" id="newFwd2">${icon('plus')}${t('new_forward')}</button>` : ''}</div>`;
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
        <td class="portcell"><b class="ltr">${esc(f.name)}</b>${f.to ? ` <span class="mute ltr">→ ${f.to}</span>` : ''}<div class="faint" style="font-size:13.5px"><span class="ltr">${esc(RawProto.label(f))}</span>${f.label ? GAP + esc(f.label) : ''}${p?.customer ? GAP + esc(p.customer) : ''}</div></td>
        <td>${f.mode ? poolCell(f) : `<div class="via"><span class="swatch" style="background:${routeVar(f.via || f.exit)}"></span>${esc(exitLabel(e) || f.exit)}${f.via && f.via !== f.exit ? ` <span class="tag warn">${t('backup_via')}</span>` : ''}</div><div class="faint ltr" style="font-size:13.5px">${esc(f.peer || '')}${f.peer && f.proto !== 'ip' ? ':' + esc(f.to || f.ports) : ''}</div>`}</td>
        <td style="min-width:170px"><div class="num">↓ ${Rt(f.rx_bps)}${GAP}↑ ${Rt(f.tx_bps)}</div>
          ${quota ? `<div class="bar" style="margin:5px 0 3px"><i class="${pct > 90 ? 'bad' : pct > 70 ? 'warn' : ''}" style="width:${pct}%"></i></div><div class="faint num" style="font-size:13.5px">${Bt(used)} / ${p.quota_gb} GB</div>` : `<div class="faint" style="font-size:13.5px">${t('month')} <span class="num">${Bt(f.month.rx + f.month.tx)}</span></div>`}</td>
        <td>${stTag}${V6.tag(f)}${ClientIP.tag(f)}${daysLeft !== null ? `<div class="faint" style="font-size:13.5px;margin-top:3px">${daysLeft > 0 ? t('days_left', daysLeft) : t('ended')}</div>` : ''}</td>
        <td class="end"><div style="display:inline-flex;gap:4px;flex-wrap:wrap">
          <button class="btn sm" data-plan="${f.id}">${icon('tag')}${t('plan')}</button>
          ${f.mode ? `<button class="btn sm ghost" data-pool="${f.id}" title="${t('pool')}">${icon('pool')}</button>` : ''}
          <button class="btn sm ghost" data-clients="${f.id}" title="${t('clients')}">${icon('users')}</button>
          <button class="btn sm ghost" data-edit="${f.id}" title="${t('edit')}">${icon('edit')}</button>
          <button class="btn sm ghost danger" data-del="${f.id}" title="${t('remove')}">${icon('trash')}</button></div></td></tr>`;
      }).join('')}</tbody></table></div></section>`;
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
      if (await confirmBox(t('remove_fwd_q', f.name), t('remove'), true)) act(() => post('forwards/remove', { id: f.id }));
    });
  },
};

function fwdModal(f) {
  const ex = S.ov.exits;
  const cur = f || { proto: 'tcp', exit: ex[0]?.name, backups: [] };
  const seg = (name, val, opts) => `<div class="seg" role="group" data-seg="${name}">${opts.map(([v, l]) => `<button type="button" data-v="${v}" aria-pressed="${v === val}">${l}</button>`).join('')}</div>`;
  modal(`<h2>${f ? t('edit') + GAP + esc(f.name) : t('new_forward')}</h2>
    <form class="form" id="ff" style="margin-top:12px">
      <div class="row2" id="fportrow"><div class="field"><label for="fp">${t('ports_label')}</label>
        <div style="display:flex;gap:6px"><input type="text" id="fp" dir="ltr" required value="${esc(cur.ports || '')}" placeholder="443"><button type="button" class="btn sm" id="frand" style="height:40px">${t('random')}</button></div>
        <span class="hint">${t('ports_hint')}</span></div>
        <div class="field"><label for="ft">${t('dest_port')}</label><input type="number" id="ft" dir="ltr" min="1" max="65535" value="${cur.to || ''}"><span class="hint">${t('dest_hint')}</span></div></div>
      <div class="field"><label>${t('proto')}</label>${seg('proto', RawProto.kind(cur), [['tcp', 'TCP'], ['udp', 'UDP'], ['both', 'TCP + UDP'], ['l2tp-ipsec', t('rp_l2tp')], ['ip', t('rp_ip')]])}</div>
      ${RawProto.fields(cur)}
      ${ex.length > 1 ? `<div class="field"><label>${t('served_by')}</label>${seg('kind', cur.mode ? 'pool' : 'one', [['one', t('one_exit')], ['pool', t('pool_exits')]])}</div>` : ''}
      <div id="kone" ${cur.mode ? 'hidden' : ''}>
      <div class="field"><label for="fe">${t('exit_l')}</label><select id="fe">${ex.map(e => `<option value="${esc(e.name)}" ${e.name === cur.exit ? 'selected' : ''}>${esc(exitLabel(e))} (${esc(e.host)})</option>`).join('')}</select></div>
      ${ex.length > 1 ? `<div class="field"><label>${t('backups')}</label><div class="carriers" id="fb">${ex.map(e => `<label class="chip" style="cursor:pointer"><input type="checkbox" value="${esc(e.name)}" ${(cur.backups || []).includes(e.name) ? 'checked' : ''}> ${esc(exitLabel(e))}</label>`).join('')}</div><span class="hint">${t('backups_hint')}</span></div>` : ''}
      </div>
      <div id="kpool" ${cur.mode ? '' : 'hidden'}>${poolFields(cur)}</div>
      ${V6.field(cur)}
      ${ClientIP.fields(cur)}
      <div class="field"><label for="fl">${t('note')}</label><input type="text" id="fl" maxlength="60" value="${esc(cur.label || '')}"></div>
      <div class="msg err" id="fm"></div>
      <div class="foot"><button type="button" class="btn" id="fc">${t('cancel')}</button><button class="btn pri">${t('save')}</button></div>
    </form>`, m => {
    $$('[data-seg] button', m).forEach(b => b.onclick = () => {
      $$('button', b.parentElement).forEach(x => x.setAttribute('aria-pressed', x === b));
      if (b.parentElement.dataset.seg === 'proto') RawProto.update(m, b.dataset.v);
      if (b.parentElement.dataset.seg === 'kind') { $('#kone', m).hidden = b.dataset.v !== 'one'; $('#kpool', m).hidden = b.dataset.v !== 'pool'; }
    });
    bindPoolFields(m);
    V6.bind(m); ClientIP.bind(m); RawProto.bind(m, () => $('[data-seg=proto] [aria-pressed=true]', m).dataset.v);
    $('#fc', m).onclick = closeOverlay;
    $('#frand', m).onclick = async () => { const proto = $('[data-seg=proto] [aria-pressed=true]', m).dataset.v; try { $('#fp', m).value = (await api('ports/random?proto=' + proto)).port; } catch (e) {} };
    $('#ff', m).onsubmit = async e => {
      e.preventDefault();
      const exit = $('#fe', m).value;
      const body = { id: f?.id || 0, ports: $('#fp', m).value.trim(), to: +$('#ft', m).value || 0, proto: $('[data-seg=proto] [aria-pressed=true]', m).dataset.v, exit, label: $('#fl', m).value.trim(),
        backups: $$('#fb input:checked', m).map(i => i.value).filter(v => v !== exit), off: f?.off || false, ...V6.read(m), ...ClientIP.read(m) };
      const miss = RawProto.read(m, body, f);
      if (miss) { $('#fm', m).textContent = miss; return; }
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
  return `<div class="via"><span class="tag">${t('pool')}${GAP}${t('pm_' + f.mode)}</span></div>
    <div class="poolbar" title="${esc(pool.map(x => `${x.exit}: ${Math.round(x.share * 100)}%`).join(', '))}">${pool.map(x => `<i style="flex:${Math.max(x.share, 0.0001)};background:${routeVar(x.exit)}"></i>`).join('')}</div>
    <div class="faint" style="font-size:13.5px">${pool.map(x => `<span class="${x.state === 'down' ? 'bad-t' : ''}">${esc(exitLabel(exitByName(x.exit)) || x.exit)}</span>`).join(', ')}</div>`;
}
function poolDrawer(id) {
  const d = drawer(`${t('pool')}${GAP}<span class="ltr">${esc(S.ov.forwards.find(x => x.id === id)?.name || '')}</span>`, [['p', t('pool')]], () => {
    const f = S.ov.forwards.find(x => x.id === id);
    if (!f) return '';
    const pool = f.pool || [];
    return `<p class="mute">${t('pm_' + f.mode)} — ${t('pmh_' + f.mode)}</p>
      ${f.mode === 'failover' && f.manual_failback ? `<button class="btn sm" id="pfbn" style="margin-bottom:12px">${t('failback_now')}</button>` : ''}
      <div class="grid" style="gap:10px">${pool.map(x => `<section class="panel body member" style="border-inline-start:3px solid ${routeVar(x.exit)}">
        <div style="display:flex;align-items:center;gap:8px;flex-wrap:wrap"><b>${esc(exitLabel(exitByName(x.exit)) || x.exit)}</b>
          <span class="tag ${POOL_TAG[x.state] || ''}">${t('ms_' + x.state)}</span>${x.standby && x.state !== 'standby' ? `<span class="tag">${t('standby')}</span>` : ''}<span class="sp" style="flex:1"></span>
          <span class="num mute">${Math.round(x.share * 100)}%</span></div>
        ${x.why ? `<div class="faint" style="font-size:13.5px">${esc(x.why)}</div>` : ''}
        <div class="bar" style="margin:8px 0"><i style="width:${x.share * 100}%;background:${routeVar(x.exit)}"></i></div>
        <div class="faint" style="font-size:13.5px">${t('conns')}: <span class="num">${x.conns}${x.max_conns ? ' / ' + x.max_conns : ''}</span>${GAP}${t('ping')}: <span class="num">${x.rtt_ms ? fmtN(x.rtt_ms, 0) + ' ms' : '—'}</span>${GAP}${t('weight')} <span class="num">${x.weight || 1}</span>${f.mode === 'failover' ? `${GAP}${t('priority')} <span class="num">${x.priority || 0}</span>` : ''}</div>
        <div style="display:flex;gap:6px;margin-top:10px"><button class="btn sm" data-drain="${esc(x.exit)}">${x.drain ? t('resume') : t('drain')}</button>
          <button class="btn sm ghost" data-standby="${esc(x.exit)}">${x.standby ? t('make_normal') : t('make_standby')}</button></div></section>`).join('')}</div>
      <p class="faint" style="font-size:13.5px;margin-top:12px">${t('drain_hint')}</p>`;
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
  modal(`<h2>${t('plan_t')}${GAP}<span class="ltr">${esc(f.name)}</span></h2>
    ${f.plan ? `<p>${t('period')}: <span class="num">${Bt(f.period.rx + f.period.tx)}${p.quota_gb ? ` / ${p.quota_gb} GB` : ''}</span>${GAP}${t('ends')}: ${p.expires ? dateStr(p.expires) : t('unlimited')}</p>` : '<p></p>'}
    <form class="form" id="pf">
      <div class="field"><label for="pfs">${t('pf_pick')}</label><div style="display:flex;gap:8px"><select id="pfs" style="flex:1"><option value="">—</option></select>
        <button type="button" class="btn" id="pfd" hidden>${t('remove')}</button><button type="button" class="btn" id="pfn">${t('pf_save')}</button></div><span class="hint">${t('pf_hint')}</span></div>
      <div class="field"><label for="pc">${t('customer')}</label><input type="text" id="pc" maxlength="100" value="${esc(p.customer || '')}"></div>
      <div class="row2"><div class="field"><label for="pq">${t('quota_gb')}</label><input type="number" id="pq" min="0" step="any" dir="ltr" value="${p.quota_gb || ''}"></div>
        <div class="field"><label for="pr">${t('reset_days')}</label><input type="number" id="pr" min="0" dir="ltr" value="${p.reset_days || ''}"><span class="hint">${t('reset_hint')}</span></div></div>
      <div class="row2"><div class="field"><label for="pe">${t('expires')}</label><input type="date" id="pe" dir="ltr" value="${exp}"><span class="hint">${t('expires_hint')}</span></div>
        <div class="field"><label for="ps">${t('rate_mbit')}</label><input type="number" id="ps" min="0" step="any" dir="ltr" value="${p.rate_mbit || ''}"></div></div>
      <div class="row2"><div class="field"><label for="pn">${t('max_conns')}</label><input type="number" id="pn" min="0" dir="ltr" value="${p.max_conns || ''}"></div>
        <div class="field"><label for="pi">${t('max_ips')}</label><input type="number" id="pi" min="0" dir="ltr" value="${p.max_ips || ''}"></div></div>${f.listen ? `<div class="hint">${t('v6_ips')}</div>` : ''}
      <label style="display:flex;gap:10px;align-items:center"><input type="checkbox" id="pp" ${p.paused ? 'checked' : ''}> ${t('paused_l')}</label>
      ${f.plan ? `<label style="display:flex;gap:10px;align-items:center"><input type="checkbox" id="pnew"> ${t('new_period')}</label>` : ''}
      ${f.plan ? `<div class="panel body" style="display:flex;gap:10px;align-items:flex-end;flex-wrap:wrap"><div class="field" style="width:120px"><label for="rd">${t('renew_days')}</label><input type="number" id="rd" min="0" value="30" dir="ltr"></div>
        <label style="display:flex;gap:8px;align-items:center;height:40px"><input type="checkbox" id="rr" checked> ${t('renew_reset')}</label><button type="button" class="btn" id="rn">${t('renew')}</button></div>` : ''}
      <div class="msg err" id="pm"></div>
      <div class="foot">${f.plan ? `<button type="button" class="btn danger" id="prm" style="margin-inline-end:auto">${t('remove_plan')}</button>` : ''}<button type="button" class="btn" id="pcx">${t('cancel')}</button><button class="btn pri">${t('save')}</button></div>
    </form>`, m => {
    $('#pcx', m).onclick = closeOverlay;
    let profs = [];
    const day = n => { const d = new Date(Date.now() + n * 864e5); return new Date(d - d.getTimezoneOffset() * 60e3).toISOString().slice(0, 10); };
    const loadProfs = async pick => {
      try { profs = await api('profiles'); } catch (er) { return; }
      const sel = $('#pfs', m); if (!sel) return;
      sel.innerHTML = '<option value="">—</option>' + profs.map(x => `<option>${esc(x.name)}</option>`).join('');
      sel.value = pick || ''; $('#pfd', m).hidden = !sel.value;
    };
    loadProfs();
    $('#pfs', m).onchange = () => {
      const x = profs.find(v => v.name === $('#pfs', m).value); $('#pfd', m).hidden = !x;
      if (!x) return;
      for (const [id, k] of [['pq', 'quota_gb'], ['pr', 'reset_days'], ['ps', 'rate_mbit'], ['pn', 'max_conns'], ['pi', 'max_ips']]) $('#' + id, m).value = x[k] || '';
      $('#pe', m).value = x.days ? day(x.days) : '';
    };
    $('#pfd', m).onclick = async () => { try { await post('profiles/remove', { name: $('#pfs', m).value }); await loadProfs(); } catch (er) { $('#pm', m).textContent = er.message; } };
    $('#pfn', m).onclick = async () => {
      const name = prompt(t('pf_name'), $('#pfs', m).value || ''); if (!name) return;
      const e = $('#pe', m).value, days = e ? Math.max(0, Math.round((new Date(e) - new Date(day(0))) / 864e5)) : 0;
      try {
        await post('profiles', { name, days, quota_gb: +$('#pq', m).value || 0, reset_days: +$('#pr', m).value || 0, rate_mbit: +$('#ps', m).value || 0, max_conns: +$('#pn', m).value || 0, max_ips: +$('#pi', m).value || 0 });
        await loadProfs(name.trim()); toast(t('saved'));
      } catch (er) { $('#pm', m).textContent = er.message; }
    };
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
  const d = drawer(`${t('clients')}${GAP}<span class="ltr">${esc(f.name)}</span>`, [['c', t('clients')]], () => {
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
    const opts = [['server', t('whole_server')], ...S.ov.exits.map(e => ['exit.' + e.name, exitLabel(e)]), ...S.ov.forwards.map(f => ['port.' + f.id, `${t('port')} ${f.name}`])];
    const seg = ['1h', '6h', '24h', '7d', '30d', '90d', 'all'].map(r => `<button data-r="${r}" aria-pressed="${r === S.stats.range}">${r === 'all' ? t('total') : r}</button>`).join('');
    let h = head(t('stats'), '');
    h += `<div class="pagebar">
      <div class="seg" role="group" aria-label="range">${seg}</div>
      <select id="scope" aria-label="${t('scope')}">${opts.map(([v, l]) => `<option value="${esc(v)}" ${v === sc ? 'selected' : ''}>${esc(l)}</option>`).join('')}</select></div>`;
    if (!Stats.data) return h + `<div class="panel empty">…</div>`;
    const P = k => d[k]?.points || [], st = k => d[k]?.step || 60;
    const summary = (rx, tx) => {
      const ps = P(rx), pt = P(tx);
      const avg = a => a.length ? a.reduce((s, p) => s + p.avg, 0) / a.length : 0;
      const pk = a => a.length ? Math.max(...a.map(p => p.max)) : 0;
      const vol = (a, s) => a.reduce((x, p) => x + p.avg * s / 8, 0);
      return `<div class="stats-sum"><div><span>${of('avg', 'down')}</span><b>${R(avg(ps))}</b></div><div><span>${of('peak', 'down')}</span><b>${R(pk(ps))}</b></div><div><span>${of('volume', 'down')}</span><b>${B(vol(ps, st(rx)))}</b></div>
        <div><span>${of('avg', 'up')}</span><b>${R(avg(pt))}</b></div><div><span>${of('peak', 'up')}</span><b>${R(pk(pt))}</b></div><div><span>${of('volume', 'up')}</span><b>${B(vol(pt, st(tx)))}</b></div></div>`;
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
  enter() { Bench.enter(); if (!Speed.exit) Speed.exit = S.ov.exits.find(e => e.health === 'ok' || e.health === 'degraded')?.name || S.ov.exits[0]?.name; },
  html() { return Speed.now() + Bench.html(); },
  now() {
    const ex = S.ov.exits, e = exitByName(Speed.exit);
    const j = Speed.job;
    const running = j && !['done', 'error', 'cancelled'].includes(j.phase);
    let h = head(t('speed'), t('speed_sub'));
    if (!ex.length) return h + `<div class="panel empty">${art('exits')}<h3>${t('no_exits_title')}</h3><div>${t('no_exits')}</div></div>`;
    const carriers = (e?.carriers || []).filter(c => c.up && c.proto !== 'link');
    h += `<section class="panel"><div class="body form" style="grid-template-columns:repeat(auto-fit,minmax(170px,1fr));align-items:end">
      <div class="field"><label for="se">${t('exit_l')}</label><select id="se">${ex.map(x => `<option value="${esc(x.name)}" ${x.name === Speed.exit ? 'selected' : ''}>${esc(exitLabel(x))}</option>`).join('')}</select></div>
      <div class="field"><label for="sc">${t('carrier')}</label><select id="sc"><option value="">${t('active_carrier')}${e?.active ? ' (' + esc(e.active) + ')' : ''}</option>${carriers.map(c => `<option value="${esc(c.name)}" ${c.name === Speed.carrier ? 'selected' : ''}>${esc(c.name)}</option>`).join('')}</select></div>
      <div class="field"><label for="ss">${t('duration')}</label><select id="ss">${[5, 10, 15, 20, 30].map(v => `<option ${v === Speed.secs ? 'selected' : ''}>${v}</option>`).join('')}</select></div>
      <div class="field"><label for="sn">${t('streams')}</label><select id="sn">${[1, 2, 4, 8, 16, 32].map(v => `<option ${v === Speed.streams ? 'selected' : ''}>${v}</option>`).join('')}</select></div>
      <div style="display:flex;gap:10px;flex-wrap:wrap;grid-column:1/-1">${running ? `<button class="btn danger" id="sstop">${t('stop')}</button>` : `<button class="btn pri" id="srun">${icon('gauge')}${t('run_test')}</button><button class="btn" id="scmp" title="${t('compare_sub')}">${t('compare')}</button>`}</div>
    </div></section>`;
    if (!j) return h + `<div class="panel empty" style="margin-top:20px">${t('no_test')}</div>`;
    if (j.kind === 'compare') {
      h += `<section class="panel" style="margin-top:20px"><header><h2>${t('compare')}${GAP}${esc(exitLabel(exitByName(j.exit)))}</h2><span class="sp"></span><span class="mute">${t('compare_sub')}</span></header>
        <div class="scroll"><table class="tbl"><thead><tr><th>${t('carrier')}</th><th>${t('rtt')}</th><th>${t('down')}</th><th>${t('up')}</th><th>${t('status')}</th></tr></thead><tbody>
        ${(() => { const best = Math.max(0, ...j.rows.map(r => r.down_mbps)); return j.rows.map(r => `<tr><td><b class="ltr">${esc(r.carrier)}</b> <span class="faint ltr">${r.proto === r.carrier ? '' : esc(r.proto)}${r.wire ? '/' + esc(r.wire) : ''}</span></td>
          <td class="num">${r.up ? fmtN(r.ping_ms, 0) + ' ms' : '—'}</td>
          <td style="min-width:160px"><div class="num">${r.down_mbps ? fmtN(r.down_mbps) + ' Mbps' : '—'}</div>${r.down_mbps ? `<div class="bar"><i style="width:${100 * r.down_mbps / best}%"></i></div>` : ''}</td>
          <td class="num">${r.up_mbps ? fmtN(r.up_mbps) + ' Mbps' : '—'}</td>
          <td>${r.state === 'done' ? `<span class="tag ok">✓</span>` : r.state === 'failed' ? `<span class="tag bad" title="${esc(r.note || '')}">${t('failed')}</span>` : r.state === 'testing' ? `<span class="tag warn">${t('testing')}</span>` : `<span class="tag">${t('waiting')}</span>`}</td></tr>`).join(''); })()}
        </tbody></table></div><div class="body faint" style="font-size:13px">${t('test_bytes')}: <span class="num">${Bt(j.bytes)}</span></div></section>`;
      return h;
    }
    const cur = j.phase === 'upload' ? (j.up_samples.at(-1)?.mbps || 0) : j.phase === 'download' ? (j.down_samples.at(-1)?.mbps || 0) : j.phase === 'done' ? j.down_mbps : 0;
    const ph = k => j.phase === k ? ' on' : '';
    h += `<div class="split" style="margin-top:20px"><section class="panel"><div class="body">
      <div class="gauge">${gauge(cur, j.phase)}</div>
      <div class="phases"><div class="${ph('ping')}"><span>${t('ph_ping')}</span><b class="num">${j.ping_ms ? fmtN(j.ping_ms, 0) : '—'}</b> <small class="mute">ms</small></div>
        <div><span>${t('jitter')} / ${t('loss')}</span><b class="num">${j.ping_ms ? fmtN(j.jitter_ms, 1) + ' ms, ' + fmtN(j.loss_pct, 0) + '%' : '—'}</b></div>
        <div class="${ph('download')}"><span>${t('ph_download')}</span><b class="num">${j.down_mbps ? fmtN(j.down_mbps) : '—'}</b> <small class="mute">Mbps</small></div>
        <div class="${ph('upload')}"><span>${t('ph_upload')}</span><b class="num">${j.up_mbps ? fmtN(j.up_mbps) : '—'}</b> <small class="mute">Mbps</small></div></div>
      ${j.error ? `<p class="msg err">${esc(j.error)}</p>` : ''}
    </div></section>
    <section class="panel"><header><h2>${esc(exitLabel(exitByName(j.exit)))}${GAP}<span class="ltr">${esc(j.carrier)}</span></h2></header><div class="body">
      ${liveChart(j)}
      <div class="legend" style="margin-top:8px"><span><i class="swatch" style="background:var(--r0)"></i>${t('down')}</span><span><i class="swatch" style="background:var(--r1)"></i>${t('up')}</span><span><i class="swatch" style="background:var(--line2)"></i>${t('warmup')}</span></div>
      <dl class="kv" style="margin-top:14px"><dt>${t('duration')}</dt><dd class="num">${j.secs}s</dd><dt>${t('streams')}</dt><dd class="num">${j.streams}</dd><dt>${t('test_bytes')}</dt><dd class="num">${Bt(j.bytes)}</dd></dl>
    </div></section></div>`;
    return h;
  },
  bind(root) {
    Bench.bind(root);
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
          if (['done', 'error', 'cancelled'].includes(Speed.job.phase)) { clearInterval(Speed.poll); Bench.load(); }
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
    <path d="${arc(a0, a1, 135)}" stroke="var(--line2)" stroke-width="9" fill="none" stroke-linecap="round"/>
    ${f > 0.002 ? `<path d="${arc(a0, a0 + (a1 - a0) * f, 135)}" stroke="${col}" stroke-width="9" fill="none" stroke-linecap="round"/>` : ''}
    ${ticks}<text x="160" y="170" text-anchor="middle" class="v">${fmtN(v)}</text><text x="160" y="196" text-anchor="middle" class="u">Mbps</text><text x="160" y="232" text-anchor="middle" class="u">${esc(t('ph_' + (phase === 'error' || phase === 'cancelled' ? 'done' : phase)))}</text></svg>`;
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
    const c = (title, desc, cmd) => `<div><div><h3>${title}</h3>${desc ? `<p>${desc}</p>` : ''}</div><div class="code"><code>${esc(cmd)}</code><button class="iconbtn" data-copy="${esc(cmd)}" title="${t('copy')}">${icon('copy')}</button></div></div>`;
    const fa = LANG === 'fa';
    return head(t('commands')) + `<div class="panel cmds">
      ${c(fa ? 'وضعیت تانل‌ها' : 'Tunnel status', fa ? 'تانل فعال هر خروجی، سرعت‌ها و جابه‌جایی‌ها.' : 'Active tunnel of each exit, speeds and switches.', 'sudo fastlane status')}
      ${c(fa ? 'بررسی سرور' : 'Check the server', fa ? 'روی هر دو سرور کار می‌کند و چیزی را عوض نمی‌کند.' : 'Works on both servers and changes nothing.', 'sudo fastlane doctor')}
      ${c(fa ? 'تعمیر' : 'Repair', fa ? 'آنچه بررسی پیشنهاد می‌کند؛ اول می‌پرسد.' : 'Does what the check recommends; asks first.', 'sudo fastlane repair')}
      ${c(fa ? 'ویزارد' : 'Wizard', fa ? 'ساخت سرور خروجی، ورودی یا تستر؛ و حذف.' : 'Create an exit, an entry or a tester; or uninstall.', 'sudo fastlane')}
      ${c(fa ? 'دعوت‌نامه‌ی تازه (روی سرور خارج)' : 'New invite (on the exit server)', fa ? 'برای یک سرور ایران دیگر.' : 'For another Iran server.', 'sudo fastlane invite iran2')}
      ${c(fa ? 'بررسی مسیر قبل از نصب' : 'Probe a path before installing', fa ? 'همه‌ی تانل‌های یک دعوت‌نامه را امتحان می‌کند و گزارش می‌دهد.' : 'Tries every tunnel of an invite and reports.', 'sudo fastlane probe --invite FL2:...')}
      ${c(fa ? 'گزارش زنده‌ی سرویس' : 'Live service log', '', 'sudo journalctl -u fastlane -f')}
      ${c(fa ? 'ری‌استارت سرویس' : 'Restart the service', '', 'sudo systemctl restart fastlane')}
      ${c(fa ? 'بازنشانی رمز پنل' : 'Reset the panel password', '', 'sudo fastlane panel-passwd')}
      ${ex ? c(fa ? `پینگ داخل تانل ${exitLabel(ex)}` : `Ping inside the ${exitLabel(ex)} tunnel`, '', `ping -c 5 ${ex.peer || '10.77.' + ex.index + '.1'}`) : ''}
      ${c(fa ? 'به‌روزرسانی' : 'Update', fa ? 'تنظیمات می‌ماند.' : 'Settings are kept.', 'sudo fastlane update')}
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
  async load() { try { [Servers.list] = await Promise.all([api('servers'), Fleet.load(), Nodes.load()]); if (S.page === 'servers') paint(true); } catch (e) {} },
  card(v) {
    const dot = !v.checked ? '' : !v.ok ? 'bad' : v.exits_up < v.exits ? 'warn' : 'ok';
    const state = !v.checked ? t('srv_checking') : !v.ok ? t('srv_unreach') : v.exits_up < v.exits ? t('srv_some_down') : t('h_ok');
    const mem = v.mem_total ? Math.round(100 * v.mem_used / v.mem_total) : 0;
    return `<article class="panel exitcard srvcard">
      <div><h3>${esc(v.name)}</h3><div class="host"><span class="ltr">${esc(v.host || new URL(v.url).hostname)}</span>${v.ip ? `<span class="ltr">${esc(v.ip)}</span>` : ''}</div>
        <div class="state">${signal(v.ok || !v.checked, dot || 'none')}${state}</div></div>
      ${v.ok ? `<div class="figs"><div><span>${t('down')}</span><b>${R(v.rx_bps)}</b></div><div><span>${t('up')}</span><b>${R(v.tx_bps)}</b></div><div><span>${t('today')}</span><b>${B(v.today.rx + v.today.tx)}</b></div></div>
        <dl class="kv"><div><dt>${t('srv_exits')}</dt><dd>${t('srv_of', v.exits_up, v.exits)}${(v.down || []).length ? ` <span class="bad-t ltr">${(v.down || []).map(esc).join(', ')}</span>` : ''}</dd></div>
          <div><dt>${t('ports')}</dt><dd><span class="num">${v.ports}</span>${v.ports_closed ? ` <span class="faint">(${t('srv_closed_n', v.ports_closed)})</span>` : ''}</dd></div>
          <div><dt>${t('cpu')}</dt><dd class="num">${fmtN(v.cpu, 0)}%</dd></div><div><dt>${t('memory')}</dt><dd class="num">${mem}%</dd></div>
          <div><dt>${t('version')}</dt><dd class="ltr">${esc(v.version)}${S.update?.latest && v.version !== S.update.latest ? ` <span class="tag warn">${t('srv_old')}</span>` : ''}</dd></div></dl>`
        : `<p class="msg err" style="margin:0">${esc(v.error || '')}</p>`}
      <div class="acts"><a class="btn sm ghost" href="${esc(v.url)}" target="_blank" rel="noopener">${t('srv_open')}</a><span style="flex:1"></span>
        <button class="btn sm ghost danger" data-srm="${esc(v.name)}" aria-label="${t('remove')}">${icon('trash')}</button></div>
    </article>`;
  },
  html() {
    const l = Servers.list;
    const h = head(t('servers'), t('servers_sub'), `<button class="btn pri" id="addSrv">${icon('plus')}${t('add_server')}</button>`);
    if (!l) return h + `<div class="panel empty">${t('loading')}</div>`;
    const rest = () => Fleet.html() + Nodes.html();
    if (!l.length && (Fleet.data?.servers.length || Nodes.d?.nodes.length)) return h + rest();
    if (!l.length) return h + `<div class="panel empty">${art('servers')}<h3>${t('srv_none_title')}</h3><div>${t('srv_none')}</div><button class="btn pri" id="addSrv2">${icon('plus')}${t('add_server')}</button><p>${t('fl_none')}</p><button class="btn" id="addFl">${icon('plus')}${t('fl_add')}</button><p>${t('nd_none')}</p><button class="btn" id="ndA">${icon('plus')}${t('nd_add')}</button></div>`;
    return h + `<div class="exits">${l.map(Servers.card).join('')}</div>` + rest();
  },
  bind(root) {
    Fleet.bind(root); Nodes.bind(root);
    $$('#addSrv,#addSrv2', root).forEach(b => b.onclick = Servers.add);
    $$('[data-srm]', root).forEach(b => b.onclick = async () => { if (await confirmBox(`${t('remove')}: ${b.dataset.srm}`, t('remove'), true)) { await post('servers/remove', { name: b.dataset.srm }).catch(e => toast(e.message, true)); Servers.load(); } });
  },
  add() {
    modal(`<h2>${t('add_server')}</h2><div class="form">
      <div class="field"><label for="sn">${t('display_name')}</label><input type="text" id="sn" dir="ltr" maxlength="32" placeholder="tehran-2"></div>
      <div class="field"><label for="su">${t('srv_url')}</label><input type="text" id="su" dir="ltr" placeholder="https://5.6.7.8:2244/k7m2xq9p4d/"><span class="hint">${t('srv_url_hint')}</span></div>
      <div class="field"><label for="sk">${t('srv_token')}</label><input type="password" id="sk" dir="ltr" placeholder="fl_…"><span class="hint">${t('srv_token_hint')}</span></div>
      <div id="spin" class="hide"><p style="margin:0 0 8px">${t('srv_pin')}</p><div class="secret"><code class="ltr" style="flex:1;word-break:break-word"></code></div></div>
      <span class="msg" id="sm"></span></div>
      <div class="foot"><button class="btn" id="sx">${t('cancel')}</button><button class="btn pri" id="sa">${t('add_server')}</button></div>`, m => {
      $('#sx', m).onclick = closeOverlay;
      $('#sa', m).onclick = async () => {
        const b = $('#sa', m); b.disabled = true; $('#sm', m).className = 'msg'; $('#sm', m).textContent = t('srv_checking');
        try { await post('servers', { name: $('#sn', m).value, url: $('#su', m).value, token: $('#sk', m).value, pin: m.dataset.pin || '' }); closeOverlay(); toast(t('saved')); Servers.load(); }
        catch (e) {
          b.disabled = false; $('#spin', m).classList.add('hide'); delete m.dataset.pin; b.textContent = t('add_server');
          if (!e.data?.pin) return msgOut($('#sm', m), e);
          $('#sm', m).textContent = ''; m.dataset.pin = e.data.pin; b.textContent = t('srv_pin_ok');
          $('#spin code', m).textContent = e.data.pin.match(/.{4}/g).join(' '); $('#spin', m).classList.remove('hide');
        }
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
    return head(t('logs'), '', `<button class="btn" id="lfol" role="switch" aria-checked="${Logs.follow}">${icon(Logs.follow ? 'pause' : 'play')}${t('follow')}</button><button class="btn" id="lref">${icon('restart')}${t('refresh')}</button>`) +
      `<pre class="panel log" id="lg"></pre>`;
  },
  bind(root) {
    Logs.draw();
    $('#lref', root).onclick = Logs.load;
    $('#lfol', root).onclick = e => { Logs.follow = !Logs.follow; e.currentTarget.setAttribute('aria-checked', Logs.follow); $('svg', e.currentTarget).outerHTML = icon(Logs.follow ? 'pause' : 'play'); };
  },
};
