/* Servers over SSH: the second part of the page "servers". */
Object.assign(I18N.fa, {
  fl_title: 'مدیریت با SSH', fl_sub: 'نصب، به‌روزرسانی و وضعیت سرورها با اتصال‌های کوتاه؛ کار روی خود سرور جلو می‌رود و با قطع SSH متوقف نمی‌شود.',
  fl_add: 'افزودن با SSH', fl_none: 'با IP یا دامنه و یک بار رمز root، سرور خارج را اضافه کنید تا نصب و به‌روزرسانی‌اش از همین پنل انجام شود.',
  fl_addr: 'IP یا دامنه', fl_addr_hint: 'اگر پورت SSH چیز دیگری است: ‎1.2.3.4:2222', fl_user: 'کاربر SSH', fl_pass: 'رمز همین کاربر',
  fl_pass_hint: 'فقط یک بار برای گذاشتن کلید پنل به کار می‌رود و ذخیره نمی‌شود. اگر کلید را خودتان گذاشته‌اید، خالی بگذارید.',
  fl_key: 'کلید پنل را خودم می‌گذارم', fl_key_hint: 'این خط را به ‎~/.ssh/authorized_keys‎ همان کاربر اضافه کنید:',
  fl_next: 'ادامه', fl_hk: 'این سرور همان است؟', fl_hk_text: 'اثر انگشت کلید سرور را با آن‌چه ارائه‌دهنده یا خود سرور نشان می‌دهد مقایسه کنید. تا تأیید شما نه رمزی فرستاده می‌شود و نه فرمانی.',
  fl_hk_how: 'روی خود سرور:', fl_hk_yes: 'همان است، اضافه کن', fl_adding: 'در حال اتصال…', fl_added: 'سرور اضافه شد',
  fl_prepare: 'بررسی و پیش‌نیازها', fl_install: 'نصب {0}', fl_update: 'به‌روزرسانی به {0}', fl_measure: 'سنجش توان', fl_move: 'تغییر آدرس',
  fl_install_q: 'نسخه‌ی {0} روی {1} نصب شود؟ امضا و چک‌سام روی خود سرور بررسی می‌شود. اگر FastLane روی آن در حال کار باشد، تانل‌هایش چند ثانیه قطع می‌شوند.',
  fl_s_prepare: 'بررسی سرور', fl_s_download: 'دانلود روی سرور', fl_s_panel_download: 'دانلود با پنل', fl_s_send: 'فرستادن از پنل', fl_s_install: 'نصب', fl_s_measure: 'سنجش',
  fl_running: 'در حال اجرا', fl_done: 'انجام شد', fl_failed: 'ناموفق', fl_log: 'گزارش', fl_task: 'شناسه‌ی کار', fl_no_fl: 'FastLane نصب نیست', fl_disk: 'دیسک', fl_load: 'بار',
  fl_exits: 'خروجی‌های این سرور', fl_machine: 'سیستم', fl_service: 'سرویس', fl_devs: 'رابط‌های تانل', fl_never: 'هنوز بررسی نشده', fl_checked: 'آخرین بررسی',
  fl_move_text: 'سرور با کلید میزبان و شناسه‌ی ماشین در آدرس تازه شناسایی می‌شود. اگر همان سرور نباشد هیچ چیز عوض نمی‌شود. خروجی‌هایی که روی این سرورند به آدرس تازه وصل می‌شوند.',
  fl_moved: 'آدرس عوض شد', fl_rm_q: 'کلید پنل و فایل‌های موقتش از سرور پاک شود و سرور از فهرست برود؟ خود FastLane روی سرور می‌ماند.',
  fl_rm_force: 'سرور در دسترس نیست و کلید پنل روی آن می‌ماند. با این حال از فهرست حذف شود؟', fl_no_key: 'این نسخه کلید امضای ریلیز ندارد و نمی‌تواند روی سرور دیگر نصب کند.',
});
Object.assign(I18N.en, {
  fl_title: 'Managed over SSH', fl_sub: 'Install, update and watch servers over short connections; the work runs on the server itself and goes on when SSH is cut.',
  fl_add: 'Add over SSH', fl_none: 'Add a server abroad with its IP or domain and, once, its root password. Then install and update it from this panel.',
  fl_addr: 'IP or domain', fl_addr_hint: 'If SSH is on another port: 1.2.3.4:2222', fl_user: 'SSH user', fl_pass: 'Password of that user',
  fl_pass_hint: 'Used once to put the panel\'s key there, and not stored. Leave it empty if you put the key there yourself.',
  fl_key: 'I put the panel\'s key there myself', fl_key_hint: 'Add this line to ~/.ssh/authorized_keys of that user:',
  fl_next: 'Continue', fl_hk: 'Is this the right server?', fl_hk_text: 'Compare the fingerprint of its host key with what your provider or the server itself shows. No password and no command is sent until you confirm.',
  fl_hk_how: 'On the server:', fl_hk_yes: 'It matches, add it', fl_adding: 'Connecting…', fl_added: 'Server added',
  fl_prepare: 'Check and prepare', fl_install: 'Install {0}', fl_update: 'Update to {0}', fl_measure: 'Measure', fl_move: 'Change address',
  fl_install_q: 'Install {0} on {1}? The server checks the signature and checksum itself. If FastLane runs there, its tunnels drop for a few seconds.',
  fl_s_prepare: 'checking the server', fl_s_download: 'downloading on the server', fl_s_panel_download: 'downloading to the panel', fl_s_send: 'sending from the panel', fl_s_install: 'installing', fl_s_measure: 'measuring',
  fl_running: 'Running', fl_done: 'Done', fl_failed: 'Failed', fl_log: 'Log', fl_task: 'Task', fl_no_fl: 'FastLane is not installed', fl_disk: 'Disk', fl_load: 'Load',
  fl_exits: 'Exits on this server', fl_machine: 'System', fl_service: 'Service', fl_devs: 'Tunnel devices', fl_never: 'Not checked yet', fl_checked: 'Last check',
  fl_move_text: 'The server is recognised at the new address by its host key and machine id. If it is not the same server, nothing changes. Exits on this server are pointed to the new address.',
  fl_moved: 'Address changed', fl_rm_q: 'Remove the panel\'s key and temporary files from the server, and the server from this list? FastLane itself stays on the server.',
  fl_rm_force: 'The server cannot be reached, so the panel\'s key stays on it. Remove it from the list anyway?', fl_no_key: 'This build has no release key, so it cannot install on another server.',
});

const Fleet = {
  data: null,
  async load() {
    Fleet.data = await api('fleet');
    clearTimeout(Fleet.iv); // a running task is followed closely
    if (Fleet.data.servers.some(v => v.task?.state === 'running')) Fleet.iv = setTimeout(() => { if (S.page === 'servers') Fleet.refresh(); }, 2000);
  },
  async refresh() { try { await Fleet.load(); if (S.page === 'servers') paint(true); } catch (e) {} },
  find: n => Fleet.data?.servers.find(v => v.name === n),
  taskLine(k) {
    const state = k.state === 'running' ? `${t('fl_running')}: ${t('fl_s_' + k.step)}` : t('fl_' + k.state);
    return `<span class="tag ${k.state === 'failed' ? 'bad' : k.state === 'done' ? 'ok' : 'warn'}">${state}</span>`;
  },
  card(v) {
    const s = v.status, k = v.task, busy = k?.state === 'running';
    const pct = (a, b) => `<span class="num">${b ? Math.round(100 * a / b) : 0}%</span>`;
    const have = s?.version, to = Fleet.data.version;
    const dot = !v.checked || (v.ok && !have) ? 'none' : !v.ok ? 'bad' : have && s.service !== 'active' ? 'warn' : 'ok';
    const state = !v.checked ? t('fl_never') : !v.ok ? t('srv_unreach') : !have ? t('fl_no_fl') : s.service === 'active' ? t('h_ok') : `${t('fl_service')}: <span class="ltr">${esc(s.service)}</span>`;
    const inst = to && Fleet.data.can_install && have !== to;
    return `<article class="panel exitcard srvcard" data-fl="${esc(v.name)}">
      <div><h3>${esc(v.name)}</h3><div class="host"><span class="ltr">${esc(v.user)}@${esc(v.addr)}</span></div>
        <div class="state">${signal(v.ok, dot)}${state}</div></div>
      ${s && v.ok ? `<div class="figs"><div><span>${t('down')}</span><b>${R(s.rx_bps)}</b></div><div><span>${t('up')}</span><b>${R(s.tx_bps)}</b></div></div>
        <dl class="kv"><div><dt>${t('cpu')}</dt><dd class="num">${fmtN(s.cpu, 0)}%</dd></div><div><dt>${t('memory')}</dt><dd>${pct(s.mem_used, s.mem_total)}</dd></div><div><dt>${t('fl_disk')}</dt><dd>${pct(s.disk_used, s.disk_total)}</dd></div>
          <div><dt>${t('uptime')}</dt><dd>${dur(s.uptime)}</dd></div>${have ? `<div><dt>${t('version')}</dt><dd class="ltr">${esc(have)}</dd></div><div><dt>${t('fl_devs')}</dt><dd class="num">${s.tunnels}</dd></div>` : ''}
          <div><dt>${t('fl_machine')}</dt><dd class="ltr">${esc(s.os)}, ${esc(s.arch)}</dd></div>
          ${v.exits ? `<div><dt>${t('fl_exits')}</dt><dd class="ltr">${v.exits.map(esc).join(', ')}</dd></div>` : ''}</dl>` : v.error ? `<p class="msg err wide">${esc(v.error)}</p>` : ''}
      ${k ? `<div class="wide fltask">${Fleet.taskLine(k)}<button class="btn sm ghost" data-fllog>${t('fl_log')}</button>${k.error ? `<p class="msg err ltr">${esc(k.error)}</p>` : ''}</div>` : ''}
      <div class="acts">
        ${inst ? `<button class="btn sm" data-fltask="install" ${busy ? 'disabled' : ''}>${t(have ? 'fl_update' : 'fl_install', to)}</button>` : ''}
        <button class="btn sm ghost" data-fltask="prepare" ${busy ? 'disabled' : ''}>${t('fl_prepare')}</button>
        <button class="btn sm ghost" data-fltask="measure" ${busy ? 'disabled' : ''}>${t('fl_measure')}</button>
        <button class="btn sm ghost" data-flmove ${busy ? 'disabled' : ''}>${t('fl_move')}</button><span class="sp"></span>
        <button class="btn sm ghost danger" data-flrm ${busy ? 'disabled' : ''} aria-label="${t('remove')}">${icon('trash')}</button></div>
    </article>`;
  },
  html() {
    const d = Fleet.data;
    if (!d) return '';
    if (Servers.list && !Servers.list.length && !d.servers.length) return ''; // one invitation is enough, with both buttons
    return `<div class="panel flhead"><div><h2>${t('fl_title')}</h2><p>${t('fl_sub')}</p></div><div class="acts"><button class="btn" id="addFl">${icon('plus')}${t('fl_add')}</button></div></div>
      ${d.servers.length && !d.can_install ? `<p class="hint">${t('fl_no_key')}</p>` : ''}
      ${d.servers.length ? `<div class="exits">${d.servers.map(Fleet.card).join('')}</div>` : `<div class="panel empty"><div>${t('fl_none')}</div></div>`}`;
  },
  bind(root) {
    const on = (sel, fn) => $$(sel, root).forEach(b => b.onclick = () => fn(b.closest('[data-fl]')?.dataset.fl, b));
    on('#addFl', () => Fleet.add());
    on('[data-fllog]', Fleet.log);
    on('[data-flmove]', Fleet.move);
    on('[data-flrm]', Fleet.remove);
    on('[data-fltask]', async (name, b) => {
      const kind = b.dataset.fltask, version = kind === 'install' ? Fleet.data.version : '';
      if (version && !await confirmBox(t('fl_install_q', version, name), t(Fleet.find(name)?.status?.version ? 'fl_update' : 'fl_install', version))) return;
      try { await post(`fleet/${encodeURIComponent(name)}/task`, { kind, version }); } catch (e) { toast(e.message, true); }
      Fleet.refresh();
    });
  },
  log(name) {
    const d = drawer(`${t('fl_log')}: ${esc(name)}`, [['log', t('fl_log')]], () => {
      const k = Fleet.find(name)?.task;
      return k ? `<p>${Fleet.taskLine(k)} <span class="hint">${t('fl_task')} <span class="ltr">${esc(k.id)}</span>, ${dtStr(k.started)}</span></p><pre class="ulog ltr">${esc(k.log)}</pre>${k.error ? `<p class="msg err ltr">${esc(k.error)}</p>` : ''}` : '';
    });
    const iv = setInterval(() => { if (S.drawer !== d) return clearInterval(iv); d.update(); }, 2000);
  },
  move(name) {
    modal(`<h2>${t('fl_move')}: ${esc(name)}</h2><p>${t('fl_move_text')}</p><div class="form">
      <div class="field"><label for="fma">${t('fl_addr')}</label><input type="text" id="fma" dir="ltr" autocomplete="off" value="${esc(Fleet.find(name)?.addr || '')}"></div><span class="msg" id="fmm"></span></div>
      <div class="foot"><button class="btn" id="fmx">${t('cancel')}</button><button class="btn pri" id="fmy">${t('fl_move')}</button></div>`, m => {
      $('#fmx', m).onclick = closeOverlay;
      $('#fmy', m).onclick = async () => {
        const b = $('#fmy', m); b.disabled = true; $('#fmm', m).className = 'msg'; $('#fmm', m).textContent = t('fl_adding');
        try { const r = await post(`fleet/${encodeURIComponent(name)}/move`, { addr: $('#fma', m).value }); closeOverlay(); toast(t('fl_moved') + (r.exits?.length ? ': ' + r.exits.join(', ') : '')); Fleet.refresh(); }
        catch (e) { b.disabled = false; msgOut($('#fmm', m), e); }
      };
    });
  },
  async remove(name) {
    if (!await confirmBox(t('fl_rm_q'), t('remove'), true)) return;
    const url = `fleet/${encodeURIComponent(name)}/remove`;
    try { await post(url); } catch (e) {
      if (!e.data?.unreached) toast(e.message, true);
      else if (await confirmBox(t('fl_rm_force'), t('remove'), true)) await post(url, { force: true }).catch(e => toast(e.message, true));
    }
    Fleet.refresh();
  },
  add() {
    modal(`<h2>${t('fl_add')}</h2><div class="form" id="f1">
      <div class="field"><label for="fn">${t('display_name')}</label><input type="text" id="fn" dir="ltr" maxlength="32" placeholder="de-1" autocomplete="off"></div>
      <div class="field"><label for="fa">${t('fl_addr')}</label><input type="text" id="fa" dir="ltr" placeholder="1.2.3.4" autocomplete="off"><span class="hint">${t('fl_addr_hint')}</span></div>
      <div class="field"><label for="fu">${t('fl_user')}</label><input type="text" id="fu" dir="ltr" value="root" autocomplete="off"></div>
      <div class="field"><label for="fp">${t('fl_pass')}</label><input type="password" id="fp" dir="ltr" autocomplete="off"><span class="hint">${t('fl_pass_hint')}</span></div>
      <button class="btn sm ghost" id="fk" style="align-self:flex-start">${t('fl_key')}</button>
      <div id="fkb" class="hide"><p class="hint">${t('fl_key_hint')}</p><div class="secret"><code class="ltr" style="flex:1;word-break:break-all"></code><button class="iconbtn" aria-label="${t('copy')}">${icon('copy')}</button></div></div></div>
      <div id="f2" class="hide"><h3>${t('fl_hk')}</h3><p>${t('fl_hk_text')}</p><div class="secret"><code class="ltr" style="flex:1;word-break:break-all"></code></div>
        <p class="hint">${t('fl_hk_how')}<br><code class="ltr">for k in /etc/ssh/ssh_host_*.pub; do ssh-keygen -lf $k; done</code></p></div>
      <span class="msg" id="fm"></span>
      <div class="foot"><button class="btn" id="fx">${t('cancel')}</button><button class="btn pri" id="fy">${t('fl_next')}</button></div>`, m => {
      let key = '';
      const back = () => { key = ''; $('#f1', m).classList.remove('hide'); $('#f2', m).classList.add('hide'); $('#fy', m).textContent = t('fl_next'); };
      $('#fx', m).onclick = () => { if (key) back(); else closeOverlay(); };
      $('#fk', m).onclick = async () => {
        try { const r = await post('fleet/key'); $('#fkb code', m).textContent = r.line; $('#fkb', m).classList.remove('hide'); $('#fkb button', m).onclick = () => copy(r.line); } catch (e) { msgOut($('#fm', m), e); }
      };
      $('#fy', m).onclick = async () => {
        const b = $('#fy', m); b.disabled = true; $('#fm', m).className = 'msg'; $('#fm', m).textContent = t('fl_adding');
        // the password leaves this page only after the host key is confirmed
        try { await post('fleet', { name: $('#fn', m).value, addr: $('#fa', m).value, user: $('#fu', m).value, password: key ? $('#fp', m).value : '', host_key: key }); closeOverlay(); toast(t('fl_added')); Fleet.refresh(); }
        catch (e) {
          b.disabled = false;
          if (!e.data?.host_key) { back(); return msgOut($('#fm', m), e); }
          key = e.data.host_key; $('#fm', m).textContent = ''; b.textContent = t('fl_hk_yes');
          $('#f2 code', m).textContent = e.data.fingerprint; $('#f1', m).classList.add('hide'); $('#f2', m).classList.remove('hide');
        }
      };
    });
  },
};
