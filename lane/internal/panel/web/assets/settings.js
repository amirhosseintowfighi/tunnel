'use strict';
/* Settings page. It is not repainted by the live poll (forms keep what you type). */

const Settings = {
  sec: 'failover', data: {},
  enter() { Settings.load(); },
  async load() {
    try {
      const me = await api('me');
      const adm = me.role === 'admin', none = Promise.resolve(null);
      const [panel, tokens, hook, tg, users, audit] = await Promise.all(adm
        ? [api('settings/panel'), api('tokens'), api('settings/webhook'), api('telegram'), api('users'), api('audit?n=300')]
        : [none, none, none, none, none, none]);
      Settings.data = Object.assign(Settings.data, { me, panel, tokens, hook, tg, users, audit });
      if (S.page === 'settings') paint(true);
    } catch (e) {}
  },
  html() {
    const adm = (S.ov.role || 'admin') === 'admin';
    const secs = adm ? [['failover', t('set_failover')], ['account', t('set_account')], ['users', t('set_users')], ['activity', t('set_activity')], ['access', t('set_access')], ['look', t('set_look')], ['notify', t('set_notify')], ['api', t('set_api')], ['backup', t('set_backup')], ['system', t('set_system')]]
      : [['account', t('set_account')], ['look', t('set_look')]];
    if (!secs.some(x => x[0] === Settings.sec)) Settings.sec = secs[0][0];
    return head(t('settings')) + `<div class="settings"><nav aria-label="${t('settings')}">${secs.map(([k, l]) => `<button data-sec2="${k}" aria-current="${k === Settings.sec}">${l}</button>`).join('')}</nav>
      <section id="secbody">${(SECS[Settings.sec] || SECS.failover).html()}</section></div>`;
  },
  bind(root) {
    $$('[data-sec2]', root).forEach(b => b.onclick = () => { Settings.sec = b.dataset.sec2; paint(true); });
    SECS[Settings.sec]?.bind?.($('#secbody', root));
  },
};

const card = (title, body, sub) => `<div class="panel"><header><h2>${title}</h2></header><div class="body form">${sub ? `<p class="mute" style="margin:0">${sub}</p>` : ''}${body}</div></div>`;
const fld = (id, label, attrs = '', hint = '') => `<div class="field"><label for="${id}">${label}</label><input id="${id}" ${attrs}>${hint ? `<span class="hint">${hint}</span>` : ''}</div>`;
const msgOut = (el, e) => { el.className = 'msg ' + (e ? 'err' : 'ok'); el.textContent = e ? e.message : t('saved'); };

const SECS = {
  failover: {
    html() {
      const s = S.ov.settings;
      return card(t('set_failover'), `
        <label style="display:flex;gap:12px;align-items:center"><button type="button" class="switch" role="switch" id="so" aria-checked="${s.speed_test}"></button><span><b>${t('auto_speed')}</b><br><span class="mute" style="font-size:13px">${t('auto_speed_hint')}</span></span></label>
        <div class="row2">${fld('sg', t('budget'), `type="number" step="0.5" min="0.1" dir="ltr" value="${s.speed_budget_gb}"`)}
          <div class="field"><label for="st">${t('strategy')}</label><select id="st"><option value="fastest" ${s.strategy === 'fastest' ? 'selected' : ''}>${t('s_fastest')}</option><option value="ordered" ${s.strategy === 'ordered' ? 'selected' : ''}>${t('s_ordered')}</option></select></div></div>
        <div class="row3">${fld('sc', t('check_every'), `type="text" dir="ltr" value="${esc(s.check_every)}"`)}${fld('ss', t('speed_every'), `type="text" dir="ltr" value="${esc(s.speed_every)}"`)}${fld('sb', t('speed_bytes'), `type="number" dir="ltr" value="${s.speed_bytes}"`)}</div>
        <div class="row2">${fld('sh', t('hysteresis'), `type="number" step="0.05" min="1" max="5" dir="ltr" value="${s.hysteresis}"`, '× 1.2 = 20%')}</div>
        <div style="display:flex;gap:12px;align-items:center"><button class="btn pri" id="sv">${t('save')}</button><span class="msg" id="sm"></span></div>`);
    },
    bind(r) {
      $('#so', r).onclick = e => e.currentTarget.setAttribute('aria-checked', e.currentTarget.getAttribute('aria-checked') !== 'true');
      $('#sv', r).onclick = async () => {
        try {
          await post('settings', { check_every: $('#sc', r).value, speed_test: $('#so', r).getAttribute('aria-checked') === 'true', speed_budget_gb: +$('#sg', r).value, speed_every: $('#ss', r).value, speed_bytes: +$('#sb', r).value, hysteresis: +$('#sh', r).value, strategy: $('#st', r).value });
          msgOut($('#sm', r)); refresh();
        } catch (e) { msgOut($('#sm', r), e); }
      };
    },
  },
  account: {
    setup: null, codes: null,
    html() {
      const d = Settings.data, me = d.me || {}, p = d.panel || {}, A = SECS.account;
      const adm = me.role === 'admin', main = adm && p.user && me.name === p.user;
      const pass = card(t('change_pass'), `<div class="row2">${fld('po', t('cur_pass'), 'type="password" autocomplete="current-password" dir="ltr"')}${fld('pn', t('new_pass'), 'type="password" autocomplete="new-password" minlength="8" dir="ltr"')}</div>
          <div style="display:flex;gap:12px;align-items:center"><button class="btn pri" id="pc">${t('change_pass')}</button><span class="msg" id="pm"></span></div>`,
        me.name ? `${t('username')}: <b class="ltr">${esc(me.name)}</b> · ${t(me.role === 'viewer' ? 'r_viewer' : 'r_admin')}` : '');
      let two;
      if (A.codes) {
        two = `<p style="margin:0">${t('rec_once')}</p><div class="codes ltr">${A.codes.map(c => `<code>${esc(c)}</code>`).join('')}</div>
          <div style="display:flex;gap:8px"><button class="btn" data-copy="${esc(A.codes.join('\n'))}">${icon('copy')}${t('copy')}</button><button class="btn pri" id="tdone">${t('confirm')}</button></div>`;
      } else if (A.setup) {
        two = `<p style="margin:0">${t('two_scan')}</p>
          <div class="field"><label>${t('two_secret')}</label><div class="secret"><code class="ltr" style="flex:1;word-break:break-all;letter-spacing:.08em">${esc(A.setup.secret.replace(/(.{4})/g, '$1 ').trim())}</code><button class="iconbtn" data-copy="${esc(A.setup.secret)}" aria-label="${t('copy')}">${icon('copy')}</button></div></div>
          <div class="field"><label>${t('two_link')}</label><div class="secret"><a class="ltr" style="flex:1;word-break:break-all;font-size:12.5px" href="${esc(A.setup.uri)}">${esc(A.setup.uri)}</a><button class="iconbtn" data-copy="${esc(A.setup.uri)}" aria-label="${t('copy')}">${icon('copy')}</button></div></div>
          <div class="row2">${fld('tcode', t('two_code'), 'type="text" inputmode="numeric" autocomplete="one-time-code" maxlength="6" dir="ltr" placeholder="123456"')}</div>
          <div style="display:flex;gap:8px;align-items:center"><button class="btn pri" id="ten">${t('two_enable')}</button><button class="btn ghost" id="tcan">${t('cancel')}</button><span class="msg" id="tmm"></span></div>`;
      } else if (me.two_step) {
        two = `<p style="margin:0"><span class="tag ok">${t('two_on')}</span> <span class="mute">${t('rec_left', me.recovery_left)}</span></p>
          <div class="row2">${fld('tpass', t('cur_pass'), 'type="password" autocomplete="current-password" dir="ltr"')}</div>
          <div style="display:flex;gap:8px;align-items:center"><button class="btn danger" id="toff">${t('two_disable')}</button><span class="msg" id="tmm"></span></div>`;
      } else {
        two = `<p style="margin:0"><span class="tag">${t('two_off')}</span></p><div style="display:flex;gap:8px;align-items:center"><button class="btn pri" id="tst">${t('two_start')}</button><span class="msg" id="tmm"></span></div>`;
      }
      return pass + card(t('two_step'), two, t('two_hint')) +
        (adm ? card(t('sessions_l'), `<div class="row2">${fld('idm', t('idle_l'), `type="number" min="5" max="1440" dir="ltr" value="${me.idle_minutes || 60}"`, t('idle_hint'))}</div>
          <div style="display:flex;gap:12px;align-items:center"><button class="btn pri" id="ids">${t('save')}</button><span class="msg" id="idmm"></span></div>`) : '') +
        (main ? card(t('change_user'), `<div class="row2">${fld('un', t('username'), `type="text" dir="ltr" value="${esc(p.user || '')}"`)}</div>
          <div style="display:flex;gap:12px;align-items:center"><button class="btn pri" id="uc">${t('save')}</button><span class="msg" id="um"></span></div>`) : '');
    },
    bind(r) {
      const A = SECS.account, q = id => $(id, r);
      q('#pc').onclick = async () => {
        try { await post('me/password', { old: q('#po').value, new: q('#pn').value }); toast(t('pass_changed')); setTimeout(showLogin, 900); } catch (e) { msgOut(q('#pm'), e); }
      };
      q('#tst') && (q('#tst').onclick = async () => { try { A.setup = await post('me/2fa/start'); paint(true); } catch (e) { msgOut(q('#tmm'), e); } });
      q('#tcan') && (q('#tcan').onclick = () => { A.setup = null; paint(true); });
      if (q('#ten')) {
        q('#tcode').focus();
        const go2 = async () => { try { const x = await post('me/2fa/enable', { secret: A.setup.secret, code: q('#tcode').value.trim() }); A.setup = null; A.codes = x.recovery; await Settings.load(); paint(true); } catch (e) { msgOut(q('#tmm'), e); } };
        q('#ten').onclick = go2;
        q('#tcode').onkeydown = e => { if (e.key === 'Enter') go2(); };
      }
      q('#tdone') && (q('#tdone').onclick = () => { A.codes = null; paint(true); });
      q('#toff') && (q('#toff').onclick = async () => { try { await post('me/2fa/disable', { pass: q('#tpass').value }); await Settings.load(); toast(t('saved')); } catch (e) { msgOut(q('#tmm'), e); } });
      q('#ids') && (q('#ids').onclick = async () => { try { await post('settings/idle', { minutes: +q('#idm').value }); msgOut(q('#idmm')); Settings.load(); } catch (e) { msgOut(q('#idmm'), e); } });
      q('#uc') && (q('#uc').onclick = async () => { try { await post('settings/user', { user: q('#un').value }); msgOut(q('#um')); Settings.load(); } catch (e) { msgOut(q('#um'), e); } });
    },
  },
  users: {
    html() {
      const us = Settings.data.users || [], me = Settings.data.me || {};
      return card(t('add_user'), `<div class="row3">${fld('nun', t('username'), 'type="text" dir="ltr" maxlength="32" autocomplete="off"')}${fld('nup', t('password'), 'type="password" dir="ltr" autocomplete="new-password" minlength="8"')}
          <div class="field"><label for="nur">${t('role')}</label><select id="nur"><option value="viewer">${t('r_viewer')}</option><option value="admin">${t('r_admin')}</option></select></div></div>
          <div style="display:flex;gap:12px;align-items:center"><button class="btn pri" id="nua">${t('add_user')}</button><span class="msg" id="num"></span></div>`, t('users_hint')) +
        `<div class="panel"><div class="scroll"><table class="tbl"><thead><tr><th>${t('username')}</th><th>${t('role')}</th><th>${t('two_step')}</th><th>${t('created')}</th><th></th></tr></thead><tbody>
          ${us.map(u => `<tr><td><b class="ltr">${esc(u.name)}</b>${u.name === me.name ? ` <span class="mute">(${t('you')})</span>` : ''}${u.main ? ` <span class="tag">${t('u_main')}</span>` : ''}</td>
            <td><span class="tag ${u.role === 'admin' ? '' : 'mute'}">${t('r_' + u.role)}</span></td>
            <td>${u.two_step ? `<span class="tag ok">${t('two_on')}</span>` : `<span class="mute">${t('two_off')}</span>`}</td>
            <td>${u.created ? dateStr(u.created) : '—'}</td>
            <td class="end">${!u.main && u.two_step ? `<button class="btn sm ghost" data-ur2="${esc(u.name)}">${t('reset2')}</button>` : ''}${!u.main && u.name !== me.name ? `<button class="btn sm ghost danger" data-urm="${esc(u.name)}" aria-label="${t('remove')}">${icon('trash')}</button>` : ''}</td></tr>`).join('')}
          </tbody></table></div></div>`;
    },
    bind(r) {
      $('#nua', r).onclick = async () => {
        try { await post('users', { name: $('#nun', r).value.trim(), pass: $('#nup', r).value, role: $('#nur', r).value }); toast(t('saved')); await Settings.load(); } catch (e) { msgOut($('#num', r), e); }
      };
      $$('[data-urm]', r).forEach(b => b.onclick = async () => { if (await confirmBox(`${t('remove')}: ${b.dataset.urm}`, t('remove'), true)) { await post('users/remove', { name: b.dataset.urm }).catch(e => toast(e.message, true)); Settings.load(); } });
      $$('[data-ur2]', r).forEach(b => b.onclick = async () => { if (await confirmBox(`${t('reset2')}: ${b.dataset.ur2}`, t('reset2'), true)) { await post('users/reset-2fa', { name: b.dataset.ur2 }).catch(e => toast(e.message, true)); Settings.load(); } });
    },
  },
  activity: {
    html() {
      const xs = (Settings.data.audit || []).slice().reverse();
      return `<div class="panel"><header><h2>${t('set_activity')}</h2><button class="btn sm" id="aref">${icon('restart')}</button></header><div class="body" style="padding-bottom:0"><p class="mute" style="margin:0">${t('activity_hint')}</p></div>
        <div class="scroll">${xs.length ? `<table class="tbl"><thead><tr><th>${t('act_when')}</th><th>${t('act_who')}</th><th>${t('act_what')}</th><th>${t('act_ip')}</th><th>${t('act_res')}</th></tr></thead><tbody>
        ${xs.map(x => `<tr><td>${dtStr(x.t)}</td><td class="ltr">${esc(x.who || '—')}</td><td class="ltr"><code>${esc(x.action)}</code>${x.detail ? ` <span class="mute">${esc(x.detail)}</span>` : ''}</td><td class="ltr mute">${esc(x.ip)}</td>
          <td>${x.status ? `<span class="tag ${x.status < 400 ? 'ok' : 'bad'}">${x.status}</span>` : ''}</td></tr>`).join('')}</tbody></table>` : `<div class="empty">${t('no_activity')}</div>`}</div></div>`;
    },
    bind(r) { $('#aref', r).onclick = () => Settings.load(); },
  },
  access: {
    html() {
      const p = Settings.data.panel || {};
      const port = (p.listen || '').split(':').pop();
      return card(t('set_access'), `<div class="row2">${fld('ap', t('panel_port'), `type="number" min="1024" max="65535" dir="ltr" value="${esc(port)}"`)}
          ${fld('aq', t('secret_path'), `type="text" dir="ltr" value="${esc((p.path || '').replace(/^\//, ''))}" placeholder="k7m2xq9p4d"`, t('secret_hint'))}</div>
          <div style="display:flex;gap:8px;align-items:center;flex-wrap:wrap"><button class="btn pri" id="as">${t('apply_restart')}</button><button class="btn" id="ag">${t('random')}</button><span class="msg" id="am"></span></div>`);
    },
    bind(r) {
      $('#ag', r).onclick = () => { const a = 'abcdefghjkmnpqrstuvwxyz23456789'; $('#aq', r).value = Array.from(crypto.getRandomValues(new Uint8Array(10)), b => a[b % a.length]).join(''); };
      $('#as', r).onclick = async () => {
        const port = +$('#ap', r).value, path = $('#aq', r).value.trim().replace(/^\/|\/$/g, '');
        try {
          await post('settings/access', { port, path });
          const url = `${location.protocol}//${location.hostname}:${port}/${path ? path + '/' : ''}`;
          modal(`<h2>${t('saved')}</h2><p>${t('new_addr')}</p><div class="code"><code>${esc(url)}</code><button class="iconbtn" data-copy="${esc(url)}">${icon('copy')}</button></div><div class="foot"><a class="btn pri" href="${esc(url)}">${t('confirm')}</a></div>`);
        } catch (e) { msgOut($('#am', r), e); }
      };
    },
  },
  look: {
    html() {
      const p = Settings.data.panel || {};
      const theme = document.documentElement.getAttribute('data-theme');
      return card(t('set_look'), `<div class="field"><label>${t('language')}</label><div class="seg" data-g="lang"><button data-v="fa" aria-pressed="${(p.lang || 'fa') === 'fa'}">فارسی</button><button data-v="en" aria-pressed="${p.lang === 'en'}">English</button></div></div>
        <div class="field"><label>${t('theme_l')}</label><div class="seg" data-g="theme"><button data-v="dark" aria-pressed="${theme === 'dark'}">${t('dark')}</button><button data-v="light" aria-pressed="${theme === 'light'}">${t('light')}</button></div></div>`);
    },
    bind(r) {
      $$('[data-g=lang] button', r).forEach(b => b.onclick = async () => { try { await post('settings/lang', { lang: b.dataset.v }); } catch (e) {} Settings.data.panel.lang = b.dataset.v; setLang(b.dataset.v); shell(); paint(true); });
      $$('[data-g=theme] button', r).forEach(b => b.onclick = () => { if (document.documentElement.getAttribute('data-theme') !== b.dataset.v) toggleTheme(); paint(true); });
    },
  },
  notify: {
    pairing: null,
    html() {
      const g = Settings.data.tg || {}, h = Settings.data.hook || {};
      const st = g.status || {}, route = g.route || 'auto', P = SECS.notify.pairing;
      const botState = !g.bot ? '' : st.running ? `<span class="tag ok">${t('bot_running')}</span>${st.username ? ` <a class="ltr" href="https://t.me/${esc(st.username)}" target="_blank" rel="noopener">@${esc(st.username)}</a>` : ''}${st.via ? ` <span class="mute">· ${t('bot_via')}: <span class="ltr">${esc(st.via.startsWith('tunnel') ? t('rt_tunnel') + ' (' + st.via.slice(7) + ')' : t('rt_direct'))}</span></span>` : ''}`
        : `<span class="tag ${st.error ? 'bad' : 'warn'}">${st.error ? t('bot_error') : t('bot_starting')}</span>${st.error ? ` <span class="mute ltr">${esc(st.error)}</span>` : ''}`;
      return card(t('tg'), `<div class="row2">${fld('tt', t('bot_token'), `type="password" dir="ltr" placeholder="${g.has_token ? '••••••••' : '123456:ABC…'}"`)}${fld('tc', t('chat_id'), `type="text" dir="ltr" value="${esc(g.chat_id || '')}"`, t('chat_opt'))}</div>
          <div class="row2"><div class="field"><label>${t('msg_lang')}</label><div class="seg" data-g="tl"><button data-v="fa" aria-pressed="${(g.lang || 'fa') === 'fa'}">فارسی</button><button data-v="en" aria-pressed="${g.lang === 'en'}">English</button></div></div>
          <div class="field"><label>${t('tg_route')}</label><div class="seg" data-g="tr">${['auto', 'direct', 'tunnel'].map(v => `<button data-v="${v}" aria-pressed="${route === v}">${t('rt_' + v)}</button>`).join('')}</div><span class="hint">${t('tg_route_hint')}</span></div></div>
          <label style="display:flex;gap:12px;align-items:center"><button type="button" class="switch" role="switch" id="tb" aria-checked="${!!g.bot}"></button><span><b>${t('bot_on')}</b><br><span class="mute" style="font-size:13px">${t('bot_on_hint')}</span></span></label>
          ${botState ? `<p style="margin:0">${botState}</p>` : ''}
          <div style="display:flex;gap:8px;flex-wrap:wrap;align-items:center"><button class="btn pri" id="ts">${t('save')}</button><button class="btn" id="tx" ${g.has_token ? '' : 'disabled'}>${t('send_test')}</button>${g.has_token ? `<button class="btn ghost danger" id="to">${t('disable')}</button>` : ''}<span class="msg" id="tm"></span></div>`, t('tg_hint')) +
        (g.bot ? card(t('tg_accounts'), `<div class="row2"><div class="field"><label for="tpr">${t('role')}</label><select id="tpr"><option value="admin">${t('r_admin')}</option><option value="viewer">${t('r_viewer')}</option></select></div>
            <div class="field"><label>&nbsp;</label><button class="btn pri" id="tpc">${t('pair_new')}</button></div></div>
          ${P ? `<div><p style="margin:0 0 6px">${t('pair_how')}</p><div class="secret"><code class="ltr" style="flex:1">/pair ${esc(P.code)}</code><button class="iconbtn" data-copy="/pair ${esc(P.code)}" aria-label="${t('copy')}">${icon('copy')}</button></div>
            ${P.link ? `<p style="margin:8px 0 0"><a class="btn sm" href="${esc(P.link)}" target="_blank" rel="noopener">${t('pair_open')}</a></p>` : ''}</div>` : ''}
          <span class="msg" id="tpm"></span>
          ${(g.users || []).length ? `<div class="scroll"><table class="tbl"><thead><tr><th>${t('username')}</th><th>${t('role')}</th><th>${t('alerts')}</th><th>${t('created')}</th><th></th></tr></thead><tbody>
            ${g.users.map(u => `<tr><td><b class="ltr">${esc(u.name || String(u.id))}</b> <span class="mute ltr">${u.id}</span></td><td><span class="tag">${t('r_' + u.role)}</span></td><td>${u.muted ? `<span class="mute">${t('two_off')}</span>` : t('two_on')}</td><td>${u.paired ? dateStr(u.paired) : '—'}</td>
              <td class="end"><button class="btn sm ghost danger" data-tgrm="${u.id}" aria-label="${t('remove')}">${icon('trash')}</button></td></tr>`).join('')}</tbody></table></div>` : `<p class="mute" style="margin:0">${t('no_tg_users')}</p>`}`, t('tg_accounts_hint')) : '') +
        card(t('webhook'), `${fld('wu', t('url'), `type="url" dir="ltr" value="${esc(h.url || '')}" placeholder="https://example.com/hook"`)}
          ${fld('ws', t('sign_secret'), 'type="password" dir="ltr"', h.has_secret ? t('keep_secret') : '')}
          <div style="display:flex;gap:8px;flex-wrap:wrap;align-items:center"><button class="btn pri" id="wsv">${t('save')}</button><button class="btn" id="wt" ${h.url ? '' : 'disabled'}>${t('send_test')}</button><span class="msg" id="wm"></span></div>`, t('webhook_hint')) +
        `<div class="panel"><header><h2>${t('events')}</h2></header><div class="body">${eventList(S.ov.events, 20)}</div></div>`;
    },
    bind(r) {
      ['tl', 'tr'].forEach(g => $$(`[data-g=${g}] button`, r).forEach(b => b.onclick = () => $$(`[data-g=${g}] button`, r).forEach(x => x.setAttribute('aria-pressed', x === b))));
      $('#tb', r).onclick = e => e.currentTarget.setAttribute('aria-checked', e.currentTarget.getAttribute('aria-checked') !== 'true');
      $('#ts', r).onclick = async () => {
        try {
          await post('telegram', { bot_token: $('#tt', r).value.trim(), chat_id: $('#tc', r).value.trim(), lang: $('[data-g=tl] [aria-pressed=true]', r).dataset.v,
            route: $('[data-g=tr] [aria-pressed=true]', r).dataset.v, bot: $('#tb', r).getAttribute('aria-checked') === 'true' });
          msgOut($('#tm', r)); Settings.load(); setTimeout(() => S.page === 'settings' && Settings.sec === 'notify' && Settings.load(), 4000);
        } catch (e) { msgOut($('#tm', r), e); }
      };
      $('#tpc', r) && ($('#tpc', r).onclick = async () => { try { SECS.notify.pairing = await post('telegram/pair', { role: $('#tpr', r).value }); paint(true); } catch (e) { msgOut($('#tpm', r), e); } });
      $$('[data-tgrm]', r).forEach(b => b.onclick = async () => { if (await confirmBox(`${t('remove')}: ${b.dataset.tgrm}`, t('remove'), true)) { await post('telegram/users/remove', { id: +b.dataset.tgrm }).catch(e => toast(e.message, true)); Settings.load(); } });
      $('#tx', r).onclick = async () => { try { await post('telegram/test'); $('#tm', r).className = 'msg ok'; $('#tm', r).textContent = t('sent'); } catch (e) { msgOut($('#tm', r), e); } };
      $('#to', r) && ($('#to', r).onclick = async () => { try { await post('telegram', { off: true }); Settings.load(); } catch (e) { msgOut($('#tm', r), e); } });
      $('#wsv', r).onclick = async () => { try { await post('settings/webhook', { url: $('#wu', r).value.trim(), secret: $('#ws', r).value }); msgOut($('#wm', r)); Settings.load(); } catch (e) { msgOut($('#wm', r), e); } };
      $('#wt', r).onclick = async () => { try { await post('settings/webhook/test'); $('#wm', r).className = 'msg ok'; $('#wm', r).textContent = t('sent'); } catch (e) { msgOut($('#wm', r), e); } };
    },
  },
  api: {
    fresh: null,
    html() {
      const ts = Settings.data.tokens || [];
      return card(t('create_token'), `<div class="row2">${fld('kn', t('token_name'), 'type="text" maxlength="40"')}
          <div class="field"><label for="ks">${t('scope_l')}</label><select id="ks"><option value="read">${t('sc_read')}</option><option value="ports">${t('sc_ports')}</option><option value="full">${t('sc_full')}</option></select></div></div>
          ${SECS.api.fresh ? `<div><p style="margin:0 0 6px">${t('token_once')}</p><div class="secret"><code class="ltr" style="flex:1;word-break:break-all">${esc(SECS.api.fresh)}</code><button class="iconbtn" data-copy="${esc(SECS.api.fresh)}">${icon('copy')}</button></div></div>` : ''}
          <div style="display:flex;gap:12px;align-items:center"><button class="btn pri" id="kc">${t('create_token')}</button><span class="msg" id="km"></span></div>`, t('tokens_hint')) +
        `<div class="panel"><div class="scroll">${ts.length ? `<table class="tbl"><thead><tr><th>${t('token_name')}</th><th>${t('scope_l')}</th><th>${t('created')}</th><th>${t('last_used')}</th><th></th></tr></thead><tbody>
          ${ts.map(k => `<tr><td><b>${esc(k.name)}</b></td><td><span class="tag">${t('sc_' + k.scope)}</span></td><td>${dateStr(k.created)}</td><td>${ago(k.last_used)}</td><td class="end"><button class="btn sm ghost danger" data-krm="${esc(k.name)}">${icon('trash')}</button></td></tr>`).join('')}</tbody></table>` : `<div class="empty">${t('no_tokens')}</div>`}</div></div>`;
    },
    bind(r) {
      $('#kc', r).onclick = async () => {
        try { const x = await post('tokens', { name: $('#kn', r).value, scope: $('#ks', r).value }); SECS.api.fresh = x.token; await Settings.load(); } catch (e) { msgOut($('#km', r), e); }
      };
      $$('[data-krm]', r).forEach(b => b.onclick = async () => { if (await confirmBox(`${t('remove')}: ${b.dataset.krm}`, t('remove'), true)) { await post('tokens/remove', { name: b.dataset.krm }).catch(e => toast(e.message, true)); SECS.api.fresh = null; Settings.load(); } });
    },
  },
  backup: {
    html() {
      return card(t('set_backup'), `<div style="display:flex;gap:8px;flex-wrap:wrap"><a class="btn pri" href="api/backup" download>${icon('down')}${t('download_backup')}</a>
        <label class="btn">${t('restore')}<input type="file" id="bf" accept=".json,application/json" class="hide"></label></div><span class="msg" id="bm"></span>`, t('backup_hint'));
    },
    bind(r) {
      $('#bf', r).onchange = async e => {
        const f = e.target.files[0];
        if (!f || !(await confirmBox(t('restore_q'), t('restore'), true))) return;
        try { await api('backup/restore', { method: 'POST', body: await f.text() }); toast(t('restoring')); setTimeout(() => location.reload(), 6000); } catch (er) { toast(er.message, true); }
      };
    },
  },
  system: {
    html() {
      const u = S.update;
      return card(t('boost'), `<div><button class="btn pri" id="yb">${t('boost')}</button> <span class="msg" id="ybm"></span></div>`, t('boost_hint')) +
        card(t('version'), `<dl class="kv"><dt>${t('version')}</dt><dd class="ltr">${esc(S.ov.version)}</dd>${u?.latest ? `<dt>GitHub</dt><dd class="ltr">${esc(u.latest)}</dd>` : ''}</dl>
          ${u?.available ? `<p style="margin:0">${t('update_avail', esc(u.latest))} — ${t('update_how')}</p><div class="code"><code>curl -fsSL https://raw.githubusercontent.com/amirhosseintowfighi/tunnel/main/lane/install.sh | sudo bash</code><button class="iconbtn" data-copy="curl -fsSL https://raw.githubusercontent.com/amirhosseintowfighi/tunnel/main/lane/install.sh | sudo bash">${icon('copy')}</button></div>` : u && !u.error ? `<p class="msg ok" style="margin:0">${t('up_to_date')}</p>` : u?.error ? `<p class="msg err" style="margin:0">${esc(u.error)}</p>` : ''}
          <div><button class="btn" id="yu">${t('check_update')}</button></div>`) +
        card(t('restart_service'), `<div><button class="btn danger" id="yr">${icon('restart')}${t('restart_service')}</button></div>`);
    },
    bind(r) {
      $('#yb', r).onclick = async () => { try { const x = await post('system/boost'); $('#ybm', r).className = 'msg ok'; $('#ybm', r).textContent = x.changed?.length ? t('boost_done') + ': ' + x.changed.join(', ') : t('nothing_changed'); refresh(); } catch (e) { msgOut($('#ybm', r), e); } };
      $('#yu', r).onclick = async () => { try { S.update = await api('update'); } catch (e) { S.update = { error: e.message }; } paint(true); };
      $('#yr', r).onclick = async () => { if (await confirmBox(t('restart_q'), t('restart_service'), true)) { await post('system/restart').catch(() => {}); toast(t('restarting')); setTimeout(() => location.reload(), 7000); } };
    },
  },
};

/* ---------------------------------------------------------------- wiring */
const PAGEFN = { dash: Dash, exits: Exits, ports: Ports, stats: Stats, speed: Speed, commands: Commands, settings: Settings, logs: Logs };
// check for a new release once per session, quietly
setTimeout(async () => { if (S.ov) { try { S.update = await api('update'); } catch (e) {} } }, 4000);
start();
