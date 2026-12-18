// Launch countdown. Runs in <head>, before first paint: until the launch time (the data-launch-at attribute of <html>)
// the page shows only the countdown, and every other page of the site sends visitors to the home page. At zero the site
// opens by itself. This is a launch moment, not access control: the page's HTML is public.
(function () {
  var root = document.documentElement;
  var at = Date.parse(root.getAttribute('data-launch-at') || '');
  if (!at || Date.now() >= at) return;
  if (location.pathname !== '/' && location.pathname !== '/index.html') { location.replace('/'); return; }
  root.setAttribute('data-launch', 'pending');
  document.addEventListener('DOMContentLoaded', function () {
    var box = document.getElementById('launch');
    if (!box) return;
    var parts = { d: box.querySelector('[data-u="d"]'), h: box.querySelector('[data-u="h"]'), m: box.querySelector('[data-u="m"]'), s: box.querySelector('[data-u="s"]') };
    var local = box.querySelector('#launch-local');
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
        root.removeAttribute('data-launch');
        root.setAttribute('data-launched', '');
      }
    }
    tick();
    timer = setInterval(tick, 250);
  });
})();
