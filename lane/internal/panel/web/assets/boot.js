// Applies the saved theme and language before the page paints (no flash).
(function () {
  var d = document.documentElement;
  try {
    var t = localStorage.getItem('fl.theme') || (matchMedia('(prefers-color-scheme: light)').matches ? 'light' : 'dark');
    d.setAttribute('data-theme', t);
    var l = localStorage.getItem('fl.lang');
    if (l) { d.lang = l; d.dir = l === 'fa' ? 'rtl' : 'ltr'; }
  } catch (e) {}
})();
