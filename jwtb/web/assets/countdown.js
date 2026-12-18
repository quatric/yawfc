// Counts down to the launch time (data-launch-at on .clock) and reloads the page at zero, when the server opens the site.
(function () {
  var box = document.querySelector('.clock');
  if (!box) return;
  var at = Date.parse(box.getAttribute('data-launch-at') || '');
  if (!at) return;
  var parts = { d: box.querySelector('[data-u="d"]'), h: box.querySelector('[data-u="h"]'), m: box.querySelector('[data-u="m"]'), s: box.querySelector('[data-u="s"]') };
  var local = document.getElementById('launch-local');
  try {
    var when = new Intl.DateTimeFormat(undefined, { weekday: 'long', month: 'long', day: 'numeric', hour: 'numeric', minute: '2-digit', timeZoneName: 'short' }).format(new Date(at));
    if (local) local.textContent = 'That is ' + when + ' where you are.';
  } catch (e) {}
  function pad(n) { return n < 10 ? '0' + n : String(n); }
  var timer;
  function tick() {
    var left = Math.max(0, at - Date.now());
    var s = Math.floor(left / 1000);
    parts.d.textContent = Math.floor(s / 86400);
    parts.h.textContent = pad(Math.floor(s % 86400 / 3600));
    parts.m.textContent = pad(Math.floor(s % 3600 / 60));
    parts.s.textContent = pad(s % 60);
    if (left === 0) {
      clearInterval(timer);
      // the server opens the site at the same instant; try again until it does (a skewed clock may be a moment early)
      var tries = 0;
      (function reload() { if (tries++ < 20) setTimeout(function () { fetch('/', { cache: 'no-store' }).then(function (r) { if (r.ok) location.reload(); else reload(); }, reload); }, 1000); })();
    }
  }
  tick();
  timer = setInterval(tick, 250);
})();
