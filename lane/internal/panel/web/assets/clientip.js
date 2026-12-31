/* What the service on the exit sees as the client's address, for one forwarded port. */
Object.assign(I18N.fa, {
  ci_title: 'سرویس روی سرور خارج چه آدرسی از کاربر می‌بیند؟',
  ci_: 'آدرس تانل (پیش‌فرض)', ci_preserve: 'IP واقعی کاربر', ci_proxy_v2: 'IP واقعی، با هدر PROXY v2 (فقط TCP)',
  cih_: 'همه‌ی کاربران با یک آدرس دیده می‌شوند. روی هر سرویسی کار می‌کند.',
  cih_preserve: 'سرویس، IP و پورت خود کاربر را می‌بیند و لاگ و محدودیتش هم با همان کار می‌کند. یک بار روی سرور خارج اجرا کنید: sudo fastlane real-ip on‏. سایت‌هایی که کاربر باز می‌کند، مثل قبل IP سرور خارج را می‌بینند.',
  cih_proxy_v2: 'فقط اگر خود سرویس منتظر هدر PROXY v2 باشد (مثلاً acceptProxyProtocol در Xray)؛ وگرنه هیچ اتصالی کار نمی‌کند. کسی که مستقیم به سرویس برسد می‌تواند هدر جعلی بفرستد، پس سرویس را فقط روی 127.0.0.1 گوش بدهید. روی سرور خارج هم sudo fastlane real-ip on لازم است.',
  ci_from: 'فقط از این شبکه‌ها (اختیاری)', ci_from_h: 'مثلاً 203.0.113.0/24, 198.51.100.7, 2001:db8::/32 ؛ بقیه رد می‌شوند. خالی = همه.',
  ci_tag: 'IP واقعی', ci_tag_p: 'PROXY v2', ci_wait: 'IP واقعی دیده نمی‌شود', ci_closed: 'بسته: هدر PROXY آماده نیست',
  ci_w_off: 'سرور خارج هنوز اجازه نداده: آن‌جا اجرا کنید sudo fastlane real-ip on', ci_w_old: 'نسخه‌ی FastLane سرور خارج قدیمی است', 'ci_w_not asked yet': 'منتظر پاسخ سرور خارج',
});
Object.assign(I18N.en, {
  ci_title: 'What does the service on the exit see as the client’s address?',
  ci_: 'The tunnel’s address (default)', ci_preserve: 'The client’s own IP', ci_proxy_v2: 'The client’s own IP, in a PROXY v2 header (TCP only)',
  cih_: 'All clients appear with one address. Works with every service.',
  cih_preserve: 'The service sees the client’s own IP and port, and so do its logs and limits. Run once on the exit: sudo fastlane real-ip on. Websites the client opens see the exit’s IP, as before.',
  cih_proxy_v2: 'Only if the service itself waits for a PROXY v2 header (acceptProxyProtocol in Xray, for example); otherwise no connection works. Whoever reaches the service directly can send a made-up header, so let it listen on 127.0.0.1 only. The exit also needs: sudo fastlane real-ip on.',
  ci_from: 'Only from these networks (optional)', ci_from_h: 'For example 203.0.113.0/24, 198.51.100.7, 2001:db8::/32; others are refused. Empty = everyone.',
  ci_tag: 'Own IP', ci_tag_p: 'PROXY v2', ci_wait: 'Own IP not visible', ci_closed: 'Closed: no PROXY header yet',
  ci_w_off: 'The exit does not allow it yet: run there  sudo fastlane real-ip on', ci_w_old: 'The exit runs an older FastLane', 'ci_w_not asked yet': 'Waiting for the exit',
});

const ClientIP = {
  modes: ['', 'preserve', 'proxy_v2'],
  fields: f => `<div class="field"><label for="fci">${t('ci_title')}</label><select id="fci">${ClientIP.modes.map(m => `<option value="${m}" ${m === (f.client_ip || '') ? 'selected' : ''}>${t('ci_' + m)}</option>`).join('')}</select><span class="hint" id="fcih"></span></div>
      <div class="field"><label for="faf">${t('ci_from')}</label><input type="text" id="faf" dir="ltr" value="${esc((f.allow_from || []).join(', '))}"><span class="hint">${t('ci_from_h')}</span></div>`,
  bind(m) {
    const s = $('#fci', m), upd = () => { $('#fcih', m).innerHTML = ClientIP.cmd(t('cih_' + s.value)); };
    s.onchange = upd; upd();
  },
  read: m => ({ client_ip: $('#fci', m).value, allow_from: $('#faf', m).value.split(/[\s,،]+/).filter(Boolean) }),
  /* text with the command to run set apart, so that it stays in order in Persian */
  cmd: s => esc(s).replace('sudo fastlane real-ip on', c => `<code class="ltr">${c}</code>`),
  why(w) { const k = 'ci_w_' + w; return I18N.en[k] ? t(k) : w; },
  /* the tag in the list of ports */
  tag(f) {
    if (!f.client_ip) return '';
    const px = f.client_ip === 'proxy_v2';
    if (!f.hides_ip) return ` <span class="tag">${t(px ? 'ci_tag_p' : 'ci_tag')}</span>`;
    return `<div><span class="tag ${px ? 'bad' : 'warn'}">${t(px ? 'ci_closed' : 'ci_wait')}</span></div><div class="faint cinote" style="font-size:13.5px">${ClientIP.cmd(ClientIP.why(f.hides_ip))}</div>`;
  },
};
