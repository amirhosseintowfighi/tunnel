/* The full map: this server, every exit, and every tunnel between them as a lane
   of its own. The lane in use is the solid one with traffic on it. */
Object.assign(I18N.fa, {
  map: 'نقشه‌ی تانل‌ها', map_sub: 'هر خط یک تانل است؛ خط پررنگ مسیری است که ترافیک الان از آن می‌رود. برای جزئیات، خروجی را بزنید.', map_open: 'نقشه‌ی کامل', map_back: 'نمای کلی',
  lg_use: 'مسیر فعال', lg_ready: 'سالم و آماده', lg_weak: 'ضعیف یا بریده', lg_down: 'قطع', lg_off: 'خاموش یا بدون تأیید',
  map_others: 'سرورهای دیگر', map_up: '{0} از {1} خروجی وصل', map_ssh: 'سرویس: {0}، پردازنده {1}٪', map_nossh: 'SSH جواب نمی‌دهد', map_untested: 'هنوز سنجیده نشده', map_lane: '{0}: {1}',
});
Object.assign(I18N.en, {
  map: 'Tunnel map', map_sub: 'Each line is a tunnel; the bold one carries the traffic now. Select an exit for its details.', map_open: 'Full map', map_back: 'Overview',
  lg_use: 'In use', lg_ready: 'Works, ready', lg_weak: 'Weak or cut', lg_down: 'Down', lg_off: 'Off or not approved',
  map_others: 'Other servers', map_up: '{0} of {1} exits up', map_ssh: 'service: {0}, CPU {1}%', map_nossh: 'SSH does not answer', map_untested: 'not measured yet', map_lane: '{0}: {1}',
});

const Topo = {
  servers: [], fleet: [], at: 0,
  enter() { Topo.at = 0; Topo.load(); },
  async load() {
    if ((S.ov?.role || 'admin') !== 'admin' || Date.now() - Topo.at < 15000) return;
    Topo.at = Date.now();
    try { Topo.servers = await api('servers'); } catch (e) { Topo.servers = []; }
    try { Topo.fleet = (await api('fleet')).servers; } catch (e) { Topo.fleet = []; }
    if (S.page === 'map') paint();
  },
  // what a lane looks like: use | ready | weak | down | off
  look(e, c) {
    if (e.health === 'off' || c.blocked) return 'off';
    if (!c.up) return 'down';
    if (c.verdict === 'weak' || c.verdict === 'cut' || c.shaky) return c.name === e.active ? 'use weak' : 'weak';
    return c.name === e.active ? 'use' : 'ready';
  },
  facts(c, look) {
    if (look === 'off' || look === 'down') return t('lg_' + look);
    const a = [];
    if (c.rtt_ms > 0) a.push(fmtN(c.rtt_ms, 0) + ' ms');
    if (c.down_mbps > 0) a.push(fmtN(c.down_mbps, c.down_mbps < 10 ? 1 : 0) + ' Mbps');
    if (c.loss_pct >= 1) a.push(fmtN(c.loss_pct, 0) + '% ' + t('loss'));
    return a.join('\u2002\u2002') || t('map_untested');
  },
  html() {
    Topo.load();
    const ov = S.ov;
    let h = head(t('map'), t('map_sub'), `<a class="btn" href="#/dash">${t('map_back')}</a>`);
    if (!ov.exits.length) return h + `<div class="panel empty">${art('exits')}<h3>${t('no_exits_title')}</h3><div>${t('no_exits')}</div></div>`;
    h += `<section class="panel"><div class="topo">${fitBox('topobox', W => Topo.draw(ov, W), 1100)}</div>
      <div class="legend topolegend">${['use', 'ready', 'weak', 'down', 'off'].map(k => `<span><svg viewBox="0 0 34 10" aria-hidden="true"><path class="lane ${k}" d="M1,5 H33" style="--c:var(--r0)"/></svg>${t('lg_' + k)}</span>`).join('')}</div></section>`;
    if (Topo.servers.length) h += `<section class="panel" style="margin-top:20px"><header><h2>${t('map_others')}</h2><span class="sp"></span><a class="btn sm" href="#/servers">${t('servers')}</a></header>
      <div class="body"><ul class="timeline">${Topo.servers.map(v => `<li>${signal(v.ok, v.ok ? (v.exits_up < v.exits ? 'warn' : 'ok') : 'bad')}<span><b><bdi>${esc(v.name)}</bdi></b>: <span class="mute">${v.ok ? t('map_up', v.exits_up, v.exits) + ((v.down || []).length ? ': ' + v.down.map(esc).join(', ') : '') : esc(v.error || t('h_down'))}</span></span><time class="num">${v.ok ? Rt(v.rx_bps + v.tx_bps) : ''}</time></li>`).join('')}</ul></div></section>`;
    return h;
  },
  draw(ov, W) {
    const small = W < 640, rtl = dirRTL(), iso = s => (s ? (rtl ? '\u2067' : '\u2066') + s + '\u2069' : ''), X = v => +(rtl ? W - v : v).toFixed(1);
    const start = rtl ? 'end' : 'start', far = rtl ? 'start' : 'end';
    const row = small ? 40 : 32, gap = small ? 74 : 46;
    let y = small ? 106 : 34, g = '', trunk = [];
    const srcX = small ? 16 : 96, a = small ? 46 : W * .24, b = small ? W - 16 : W * .74;
    ov.exits.forEach((e, i) => {
      const col = `var(--r${i % 6})`, cs = (e.carriers || []).filter(c => c.proto !== 'link').sort((p, q) => (q.name === e.active) - (p.name === e.active));
      const n = Math.max(1, cs.length), y0 = y, mid = y0 + (n - 1) * row / 2, open = e.health === 'ok' || e.health === 'degraded';
      const rate = e.rx_bps + e.tx_bps;
      const f = Topo.fleet.find(v => (v.exits || []).includes(e.name));
      const ssh = !f ? '' : f.ok && f.status ? t('map_ssh', f.status.service || '—', fmtN(f.status.cpu, 0)) : f.error ? t('map_nossh') : '';
      let lanes = '';
      cs.forEach((c, k) => {
        const ly = y0 + k * row, look = Topo.look(e, c), use = look.startsWith('use');
        // wide: a lane from the junction to the exit; phone: a short one under it
        const d = small ? `M${X(a)},${ly} H${X(b)}` : `M${X(a)},${mid} C${X(a + 34)},${mid} ${X(a + 14)},${ly} ${X(a + 54)},${ly} H${X(b - 54)} C${X(b - 14)},${ly} ${X(b - 34)},${mid} ${X(b)},${mid}`;
        const ty = ly - (small ? 7 : 6), fx = small ? b : b - 62;
        lanes += `<g class="ln" style="--c:${col}"><title>${esc(t('map_lane', c.name, Topo.facts(c, look)) + (c.note ? '. ' + c.note : ''))}</title><path class="lane ${look}" d="${d}"/>${use && rate > 2e4 ? `<path class="pulse" d="${d}"/>` : ''}
          <text class="nm${use ? ' on' : ''}" x="${X(small ? a + 4 : a + 62)}" y="${ty}" text-anchor="${start}">${esc(c.name)}</text>
          <text class="fc ${look}" x="${X(fx)}" y="${ty}" text-anchor="${far}">${esc(Topo.facts(c, look))}</text></g>`;
      });
      const name = esc(exitLabel(e)), state = open ? `↓ ${Rt(e.rx_bps)}\u2002\u2002↑ ${Rt(e.tx_bps)}` : healthText(e);
      const label = `${exitLabel(e)}: ${healthText(e)}${e.active ? ', ' + e.active : ''}, ${cs.filter(c => c.up && !c.blocked).length}/${cs.length}`;
      if (small) {
        const hy = y0 - 40;
        trunk.push([hy, open]);
        g += `<path class="lane ${open ? 'use' : 'down'}" style="--c:${col}" d="M${X(srcX)},${hy} H${X(a - 12)}"/>${cs.length ? `<path class="stem" d="M${X(a - 12)},${hy} V${y0 + (n - 1) * row}"/>` : ''}
          <g class="exit" data-exit="${esc(e.name)}" tabindex="0" role="button" aria-label="${esc(label)}"><rect x="${rtl ? 0 : a - 24}" y="${hy - 22}" width="${W - a + 24}" height="42" rx="12"/>
          <circle cx="${X(a - 12)}" cy="${hy}" r="8" fill="${open ? col : 'var(--bad)'}"/>
          <text class="exit-name" x="${X(a + 4)}" y="${hy + 6}" text-anchor="${start}">${name}</text><text class="rate${open ? '' : ' bad'}" x="${X(b)}" y="${hy + 5}" text-anchor="${far}">${esc(state)}</text></g>`;
      } else {
        trunk.push([mid, open, col]);
        g += `<g class="exit" data-exit="${esc(e.name)}" tabindex="0" role="button" aria-label="${esc(label)}"><rect x="${rtl ? 0 : (b - 14).toFixed(1)}" y="${mid - 34}" width="${(W - b + 14).toFixed(1)}" height="${ssh ? 76 : 64}" rx="14"/>
          <circle cx="${X(b)}" cy="${mid}" r="9" fill="${open ? col : 'var(--bad)'}"/><circle cx="${X(b)}" cy="${mid}" r="3.5" fill="var(--solid)"/>
          <text class="exit-name" x="${X(b + 20)}" y="${mid - 5}" text-anchor="${start}">${iso(name + (e.country ? ' ' + esc(e.country) : ''))}</text>
          <text class="rate${open ? '' : ' bad'}" x="${X(b + 20)}" y="${mid + 16}" text-anchor="${start}">${esc(state)}</text>${ssh ? `<text class="sub" x="${X(b + 20)}" y="${mid + 35}" text-anchor="${start}">${esc(iso(ssh))}</text>` : ''}</g>`;
      }
      g += lanes;
      y = y0 + (n - 1) * row + gap + (small ? 0 : Math.max(0, 40 - n * 8));
    });
    const H = y - gap + (small ? 20 : 40), n = ov.node || {}, total = ov.exits.reduce((s, e) => s + e.rx_bps + e.tx_bps, 0);
    let src;
    if (small) {
      src = `<path class="stem" d="M${X(srcX)},20 V${trunk.at(-1)[0]}"/>${dot(16)}<text class="node-label" x="${X(srcX + 18)}" y="21" text-anchor="${start}">${esc(n.host || t('this_server'))}</text><text class="rate" x="${X(b)}" y="21" text-anchor="${far}">${esc(Rt(total))}</text>`;
    } else {
      const cy = (trunk[0][0] + trunk.at(-1)[0]) / 2;
      src = trunk.map(([ty, open, col]) => `<path class="lane ${open ? 'use' : 'down'}" style="--c:${col}" d="M${X(srcX)},${cy} C${X((srcX + a) / 2)},${cy} ${X((srcX + a) / 2)},${ty} ${X(a)},${ty}"/>`).join('') + dot(cy) +
        `<text class="node-label" x="${X(srcX)}" y="${cy + 38}" text-anchor="middle">${esc(n.host || t('this_server'))}</text><text class="rate" x="${X(srcX)}" y="${cy + 58}" text-anchor="middle">${esc(Rt(total))}</text>`;
    }
    function dot(cy) { return `<circle cx="${X(srcX)}" cy="${cy}" r="${small ? 9 : 13}" fill="var(--text)"/><circle cx="${X(srcX)}" cy="${cy}" r="${small ? 3.5 : 5}" fill="var(--lamp)"/>`; }
    return `<svg viewBox="0 0 ${W} ${H}" style="direction:ltr;height:${H}px" role="group" aria-label="${t('map')}">${src}${g}</svg>`;
  },
  bind(root) {
    // the drawing is redone when its width changes: listen on the box
    const box = $('.topo', root);
    if (!box) return;
    const open = ev => { const g = ev.target.closest('g.exit'); if (g) { ev.preventDefault(); exitDrawer(g.dataset.exit); } };
    box.onclick = open;
    box.onkeydown = ev => { if (ev.key === 'Enter' || ev.key === ' ') open(ev); };
  },
};
