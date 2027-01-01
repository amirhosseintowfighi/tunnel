/* Engines over links: which path frp, backhaul and xray take to the exit. */
Object.assign(I18N.fa, {
  wy_btn: 'مسیر', wy_title: 'مسیر {0} تا سرور خارج', wy_h: 'فقط مسیر اتصال عوض می‌شود. تنظیمات خود {0} دست نمی‌خورد و روی سرور خارج هم چیزی عوض نمی‌شود.',
  wy_over: 'از داخل', wy_direct: 'هیچ لینکی (مستقیم، معمول)', wy_path: 'کدام راه؟', wy_auto: 'خودکار: لینک تا وقتی سالم است، وگرنه آدرس عمومی', wy_gre: 'همیشه لینک', wy_public: 'همیشه آدرس عمومی',
  wy_auto_h: 'لینک با بسته‌های کامل سنجیده می‌شود. بعد از چند شکست پشت‌سرهم سراغ آدرس عمومی می‌رود و وقتی لینک مدتی سالم ماند برمی‌گردد. در هر جابه‌جایی، موتور یک بار دوباره وصل می‌شود.', wy_gre_h: 'اگر لینک قطع شود، این موتور هم قطع است و تانل‌های دیگر جایش را می‌گیرند.', wy_public_h: 'لینک روشن می‌ماند ولی استفاده نمی‌شود.',
  wy_none: 'اول یک لینک بسازید: «افزودن تانل» و یکی از link-gre، link-6to4، link-4in6 یا link-wss.', wy_tag: 'لینک', wy_tag_h: 'فقط موتورها را حمل می‌کند؛ خودش ترافیک نمی‌برد.', wy_on: 'از {0}', wy_off: 'آدرس عمومی، به‌جای {0}', wy_set: '{0} از {1}', wy_ok: 'می‌دانم',
});
Object.assign(I18N.en, {
  wy_btn: 'Path', wy_title: 'The path of {0} to the exit', wy_h: 'Only the way the connections take changes. The settings of {0} stay as they are, and nothing changes on the exit.',
  wy_over: 'Through', wy_direct: 'No link (straight, usual)', wy_path: 'Which way?', wy_auto: 'Automatic: the link while it works, otherwise the public address', wy_gre: 'Always the link', wy_public: 'Always the public address',
  wy_auto_h: 'The link is checked with full packets. After a few failures in a row the public address takes over, and once the link has been well for a while it is used again. The engine reconnects once at each change.', wy_gre_h: 'If the link breaks, so does this engine, and the other tunnels take its place.', wy_public_h: 'The link stays up but is not used.',
  wy_none: 'Make a link first: “Add a tunnel”, then link-gre, link-6to4, link-4in6 or link-wss.', wy_tag: 'link', wy_tag_h: 'Only carries engines; it takes no traffic itself.', wy_on: 'over {0}', wy_off: 'public address, not {0}', wy_set: '{0} over {1}', wy_ok: 'I know',
});

const Ways = {
  /* what an engine does now, for the lists; a link is marked as one */
  tag(c) {
    if (c.proto === 'link') return ` <span class="tag" title="${esc(t('wy_tag_h'))}">${t('wy_tag')}</span>`;
    if (!c.over) return '';
    const on = c.way !== 'public';
    return ` <span class="tag ${!c.way ? '' : on ? 'ok' : 'warn'}" title="${esc(c.way_note || '')}">${t(on ? 'wy_on' : 'wy_off', `<span class="ltr">${esc(c.over)}</span>`)}</span>`;
  },
  async form(exit, v, name) {
    const c = v.carriers.find(x => x.name === name), links = v.carriers.filter(x => x.proto === 'link' && !x.off);
    let text = {};
    try { text = (await api('risks')).link || {}; } catch { /* only a hint */ }
    const back = () => { closeOverlay(); exitDrawer(exit, 'tun'); };
    modal(`<h2>${t('wy_title', `<span class="ltr">${esc(name)}</span>`)}</h2><div class="form"><p class="mute" style="margin:0">${t('wy_h', `<span class="ltr">${esc(name)}</span>`)}</p>
      ${links.length ? `<div class="field"><label for="wo">${t('wy_over')}</label><select id="wo"><option value="">${t('wy_direct')}</option>${links.map(l => `<option ${l.name === c.over ? 'selected' : ''}>${esc(l.name)}</option>`).join('')}</select></div>
      <div class="field" id="wpf"><label for="wp">${t('wy_path')}</label><select id="wp">${['auto', 'gre', 'public'].map(p => `<option value="${p}" ${(c.path || 'auto') === p ? 'selected' : ''}>${t('wy_' + p)}</option>`).join('')}</select><span class="hint" id="wh"></span></div>` : `<p style="margin:0">${t('wy_none')}</p>`}
      <p class="mute" style="margin:0">${esc(text[LANG] || text.en || '')}</p></div>
      <div class="foot"><button class="btn" id="wc">${t('cancel')}</button>${links.length ? `<button class="btn pri" id="wy">${t('save')}</button>` : ''}</div>`, m => {
      $('#wc', m).onclick = back;
      if (!links.length) return;
      const upd = () => { $('#wpf', m).hidden = !$('#wo', m).value; $('#wh', m).textContent = t(`wy_${$('#wp', m).value}_h`); };
      $('#wo', m).onchange = $('#wp', m).onchange = upd; upd();
      $('#wy', m).onclick = async () => {
        const over = $('#wo', m).value, p = $('#wp', m).value;
        await act(() => post(`exits/${encodeURIComponent(exit)}/carriers/way`, { name, over, path: over && p !== 'auto' ? p : '' }), t('saved'));
        back(); Tunnels.load(exit); refresh();
      };
    });
  },
};
