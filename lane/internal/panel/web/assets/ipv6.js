/* Which of this server's addresses a forwarded port answers on: IPv4, IPv6 or both. */
Object.assign(I18N.fa, {
  v6_title: 'کاربران با چه نوع آدرسی وصل می‌شوند؟', v6_: 'IPv4', v6_dual: 'IPv4 و IPv6', v6_ipv6: 'فقط IPv6',
  v6h_: 'مثل قبل. کسی با IPv6 به این پورت نمی‌رسد.',
  v6h_dual: 'هر دو با یک پلن: حجم، سرعت و تعداد اتصال با هم حساب می‌شود. این سرور باید خودش IPv6 داشته باشد و سرویس روی سرور خارج باید روی :: گوش بدهد، نه فقط 0.0.0.0.',
  v6h_ipv6: 'پورت فقط روی IPv6 این سرور باز می‌شود. سرویس روی سرور خارج باید روی :: گوش بدهد، نه فقط 0.0.0.0.',
  v6_none: 'این سرور الان آدرس IPv6 عمومی ندارد؛ تا نگیرد کسی با IPv6 نمی‌رسد.',
  v6_tag_dual: 'IPv4 + IPv6', v6_tag_ipv6: 'فقط IPv6', v6_bad: 'IPv6 بسته است', v6_deaf: 'سرویس روی IPv6 گوش نمی‌دهد',
  v6_deaf_h: 'روی سرور خارج، آدرس گوش‌دادن این پورت را :: بگذارید: ',
  'v6_w_not asked yet': 'منتظر پاسخ سرور خارج', v6_w_old: 'نسخه‌ی FastLane سرور خارج قدیمی است؛ اول آن را به‌روز کنید',
  'v6_w_no answer': 'بسته‌های IPv6 از این تانل نمی‌رسند (فایروال سرور خارج؟)', 'v6_w_no PROXY header yet': 'هدر PROXY برای IPv6 هنوز آماده نیست',
  v6_w_exit: 'سرور خارج می‌گوید: ', v6_w_rules: 'کرنل این سرور قانون‌های IPv6 را قبول نکرد: ', v6_ips: 'در IPv6 هر شبکه‌ی /64 یک کاربر حساب می‌شود و سقف IP برای هر خانواده جداست.',
});
Object.assign(I18N.en, {
  v6_title: 'What kind of address do clients connect with?', v6_: 'IPv4', v6_dual: 'IPv4 and IPv6', v6_ipv6: 'IPv6 only',
  v6h_: 'As before. Nobody reaches this port over IPv6.',
  v6h_dual: 'Both share one plan: traffic, speed and connections are counted together. This server needs IPv6 of its own, and the service on the exit must listen on ::, not only on 0.0.0.0.',
  v6h_ipv6: 'The port opens on this server’s IPv6 only. The service on the exit must listen on ::, not only on 0.0.0.0.',
  v6_none: 'This server has no public IPv6 address now; until it gets one, nobody can reach it over IPv6.',
  v6_tag_dual: 'IPv4 + IPv6', v6_tag_ipv6: 'IPv6 only', v6_bad: 'IPv6 closed', v6_deaf: 'Service not on IPv6',
  v6_deaf_h: 'On the exit, let this port listen on ::  ',
  'v6_w_not asked yet': 'Waiting for the exit', v6_w_old: 'The exit runs an older FastLane; update it first',
  'v6_w_no answer': 'IPv6 packets do not get through this tunnel (a firewall on the exit?)', 'v6_w_no PROXY header yet': 'The PROXY header for IPv6 is not ready yet',
  v6_w_exit: 'The exit says: ', v6_w_rules: 'This server’s kernel refused the rules for IPv6: ', v6_ips: 'With IPv6 each /64 network counts as one client, and the limit applies to each family on its own.',
});

const V6 = {
  field: f => `<div class="field"><label for="fv6">${t('v6_title')}</label><select id="fv6">${['', 'dual', 'ipv6'].map(m => `<option value="${m}" ${m === (f.listen || '') ? 'selected' : ''}>${t('v6_' + m)}</option>`).join('')}</select><span class="hint" id="fv6h"></span></div>`,
  bind(m) {
    const s = $('#fv6', m), upd = () => { $('#fv6h', m).textContent = t('v6h_' + s.value) + (s.value && !S.ov.has_v6 ? ' ' + t('v6_none') : ''); };
    s.onchange = upd; upd();
  },
  read: m => ({ listen: $('#fv6', m).value }),
  why(w) {
    const i = w.indexOf(': '), k = i > 0 ? 'v6_w_' + w.slice(0, i) : '';
    if (k && I18N.en[k]) return t(k) + w.slice(i + 2);
    return I18N.en['v6_w_' + w] ? t('v6_w_' + w) : w;
  },
  /* the tag in the list of ports */
  tag(f) {
    if (!f.listen) return '';
    const note = (cls, title, text) => `<div><span class="tag ${cls}">${title}</span></div><div class="faint cinote" style="font-size:13.5px">${text}</div>`;
    if (f.v6_why) return note(f.listen === 'ipv6' ? 'bad' : 'warn', t('v6_bad'), esc(V6.why(f.v6_why)));
    if (f.v6_deaf) return note('warn', t('v6_deaf'), `${t('v6_deaf_h')}<span class="ltr">${esc(f.v6_deaf)}</span>`);
    return ` <span class="tag">${t('v6_tag_' + f.listen)}</span>`;
  },
  /* one record of the DNS failover */
  dns: d => `<span class="ltr">${esc(d.record)} → ${esc(d.current || '…')}</span>${d.last_error ? ` <span class="tag bad" title="${esc(d.last_error)}">${t('failed')}</span>` : (d.down || []).length ? ` <span class="tag warn ltr">${t('h_down')}: ${d.down.map(esc).join(', ')}</span>` : ''}`,
};
