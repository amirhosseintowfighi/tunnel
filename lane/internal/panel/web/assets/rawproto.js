/* Forwarding of protocols without ports: a VPN with L2TP over IPsec, GRE, ESP, ping. */
Object.assign(I18N.fa, {
  rp_l2tp: 'VPN با L2TP/IPsec', rp_ip: 'پروتکل IP', rp_which: 'کدام پروتکل‌ها',
  rp_l2tp_h: 'پورت‌های UDP ‏500، ‏1701 و 4500 و پروتکل ESP با هم به سرور خارج می‌روند. سرویس L2TP/IPsec باید روی خود سرور خارج نصب باشد.',
  rp_net: 'در «فقط از این شبکه‌ها» شبکه‌ی کاربران را بنویسید (IPv4 حداکثر ‎/8‎، ‏IPv6 حداکثر ‎/16‎). بقیه‌ی بسته‌ها به سرور خارج نمی‌روند.',
  rp_warn: 'پیش از روشن کردن بدانید',
  rp_w_nat: 'ESP معمولاً از مودم و NAT رد نمی‌شود. کاربر باید از NAT-T (پورت UDP 4500) استفاده کند؛ بیشتر گوشی‌ها و ویندوز خودشان این کار را می‌کنند.',
  rp_w_one: 'GRE و ESP پورت ندارند. اگر چند کاربر دارید، پایین «IP واقعی کاربر» را انتخاب کنید؛ با آدرس تانل فقط یک کاربر هم‌زمان کار می‌کند.',
  rp_w_block: 'ممکن است GRE و ESP در مسیر بسته باشند. «تست مسیر» در صفحه‌ی خروجی فقط راه بین دو سرور را می‌سنجد، نه راه کاربر تا این سرور.',
  rp_w_ah: 'AH آدرس بسته را امضا می‌کند و این‌جا آدرس عوض می‌شود؛ پس IPsec معمولی با AH کار نمی‌کند.',
  rp_w_ping: 'پینگ این شبکه‌ها به این سرور را از این به بعد سرور خارج جواب می‌دهد.',
  rp_w_law: 'ترافیک این شبکه‌ها با IP سرور شما بیرون می‌رود و مسئولیتش با شماست. قوانین دیتاسنتر را ببینید و فقط شبکه‌ی کاربران خودتان را بنویسید.',
  rp_ok: 'خواندم و می‌پذیرم', rp_need_ok: 'اول هشدار را بپذیرید.', rp_need_net: 'شبکه‌ی کاربران را بنویسید.', rp_need_p: 'دست‌کم یک پروتکل انتخاب کنید.',
});
Object.assign(I18N.en, {
  rp_l2tp: 'VPN with L2TP/IPsec', rp_ip: 'IP protocol', rp_which: 'Which protocols',
  rp_l2tp_h: 'UDP ports 500, 1701 and 4500 and the protocol ESP go to the exit together. The L2TP/IPsec service has to be installed on the exit itself.',
  rp_net: 'Fill in your clients’ networks under “Only from these networks” (IPv4 up to /8, IPv6 up to /16). Other packets do not go to the exit.',
  rp_warn: 'Before you turn this on',
  rp_w_nat: 'ESP does not usually get through home routers and NAT. Clients should use NAT-T (UDP port 4500); most phones and Windows do so by themselves.',
  rp_w_one: 'GRE and ESP have no ports. With several clients choose “The client’s own IP” below; with the tunnel’s address only one client works at a time.',
  rp_w_block: 'GRE and ESP may be blocked on the way. The path test on the page of the exit looks at the way between the two servers only, not at the way from a client to this server.',
  rp_w_ah: 'AH signs the addresses of a packet, and they are changed here: ordinary IPsec with AH does not work.',
  rp_w_ping: 'From now on the exit answers the pings of these networks to this server.',
  rp_w_law: 'The traffic of these networks leaves with your server’s IP, and you answer for it. Check your provider’s rules and fill in only your own clients’ networks.',
  rp_ok: 'I have read this and accept it', rp_need_ok: 'Accept the warning first.', rp_need_net: 'Fill in your clients’ networks.', rp_need_p: 'Choose at least one protocol.',
});

const RawProto = {
  all: ['gre', 'esp', 'ah', 'icmp', 'icmpv6', 'ipip', '6in4', 'l2tpv3', 'sctp', 'udplite', 'ipcomp', 'etherip', 'mpls'],
  /* which button of the form a forward belongs to */
  kind: f => f.proto === 'udp' && f.ports === '500,1701,4500' && (f.ip_protos || []).join() === 'esp' ? 'l2tp-ipsec' : f.proto,
  label(f) {
    if (RawProto.kind(f) === 'l2tp-ipsec') return 'L2TP/IPsec';
    return f.proto === 'ip' ? 'IP' : f.proto === 'both' ? 'TCP + UDP' : f.proto.toUpperCase();
  },
  fields(f) {
    const on = f.ip_protos || [];
    return `<div id="rpbox" hidden><div class="hint" id="rpl2">${t('rp_l2tp_h')}</div>
      <div class="field" id="rpsel"><label>${t('rp_which')}</label><div class="carriers">${RawProto.all.map(p => `<label class="chip ltr" style="cursor:pointer"><input type="checkbox" value="${p}" ${on.includes(p) ? 'checked' : ''}> ${p.toUpperCase()}</label>`).join('')}</div></div>
      <div class="field"><label>${t('rp_warn')}</label><ul class="hint" id="rpw" style="margin:0;padding-inline-start:18px"></ul>
      <label style="display:flex;gap:8px;align-items:center;cursor:pointer;margin-top:8px"><input type="checkbox" id="rpok" ${on.length ? 'checked' : ''}> ${t('rp_ok')}</label></div></div>`;
  },
  picked: m => $$('#rpsel input:checked', m).map(i => i.value),
  update(m, kind) {
    const l2tp = kind === 'l2tp-ipsec', raw = kind === 'ip' || l2tp, has = p => l2tp ? p === 'esp' : RawProto.picked(m).includes(p);
    $('#rpbox', m).hidden = !raw;
    $('#rpl2', m).hidden = !l2tp;
    $('#rpsel', m).hidden = l2tp;
    $('#fportrow', m).hidden = raw;
    $('#fp', m).required = !raw;
    const w = ['net', has('esp') && 'w_nat', (has('esp') || has('gre')) && 'w_one', (has('esp') || has('gre')) && 'w_block', has('ah') && 'w_ah', (has('icmp') || has('icmpv6')) && 'w_ping', 'w_law'];
    $('#rpw', m).innerHTML = w.filter(Boolean).map(k => `<li>${t('rp_' + k)}</li>`).join('');
  },
  bind(m, kind) {
    RawProto.update(m, kind());
    $$('#rpsel input', m).forEach(i => i.onchange = () => RawProto.update(m, kind()));
  },
  /* puts the choice into the request; returns what is missing */
  read(m, body, old) {
    if (body.proto !== 'ip' && body.proto !== 'l2tp-ipsec') {
      if (old?.ip_protos && old.proto !== 'ip' && RawProto.kind(old) !== 'l2tp-ipsec') body.ip_protos = old.ip_protos; // made with the API
      return '';
    }
    body.ports = '';
    body.to = 0;
    if (body.proto === 'ip') body.ip_protos = RawProto.picked(m);
    body.accept_ip_protos = $('#rpok', m).checked;
    if (body.proto === 'ip' && !body.ip_protos.length) return t('rp_need_p');
    if (!body.allow_from.length) return t('rp_need_net');
    return body.accept_ip_protos ? '' : t('rp_need_ok');
  },
};
