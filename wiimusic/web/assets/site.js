'use strict';
// Dark mode follows the system until the reader picks one.
{
  const root = document.documentElement, button = document.querySelector('.theme'), system = matchMedia('(prefers-color-scheme: dark)');
  const show = t => {
    root.dataset.theme = t;
    button.setAttribute('aria-pressed', t === 'dark');
    dispatchEvent(new Event('themechange'));
  };
  show(root.dataset.theme);
  button.addEventListener('click', () => {
    const t = root.dataset.theme === 'dark' ? 'light' : 'dark';
    try { localStorage.setItem('theme', t); } catch { /* not remembered */ }
    show(t);
  });
  system.addEventListener('change', e => {
    let picked = null;
    try { picked = localStorage.getItem('theme'); } catch { /* none */ }
    if (!picked) show(e.matches ? 'dark' : 'light');
  });
}

// Dates arrive in UTC and are shown in the reader's own time zone.
for (const t of document.querySelectorAll('time[datetime]')) {
  const d = new Date(t.dateTime);
  if (isNaN(d)) continue;
  t.textContent = d.toLocaleString(undefined, 'time' in t.dataset ? { year: 'numeric', month: 'long', day: 'numeric', hour: 'numeric', minute: '2-digit', timeZoneName: 'short' } : { dateStyle: 'long' });
}

for (const e of document.querySelectorAll('.copy')) {
  e.title = 'Copy';
  e.addEventListener('click', async () => {
    try { await navigator.clipboard.writeText(e.textContent.trim()); } catch { return; }
    e.classList.add('copied');
    setTimeout(() => e.classList.remove('copied'), 1500);
  });
}

for (const f of document.querySelectorAll('form[data-form]')) {
  const out = f.querySelector('[role=status]'), button = f.querySelector('button'), number = f.elements.number;
  try { number.value = localStorage.getItem('wii-number') || ''; } catch { /* storage is off */ }
  f.addEventListener('submit', async ev => {
    ev.preventDefault();
    button.disabled = true;
    out.className = ''; out.textContent = 'Sending…';
    try {
      const r = await fetch(f.action, { method: 'POST', headers: { Accept: 'application/json' }, body: new URLSearchParams(new FormData(f)) });
      const a = await r.json();
      out.className = a.ok ? 'good' : 'bad';
      out.textContent = a.title + '. ' + a.text;
      if (a.ok) try { localStorage.setItem('wii-number', number.value); } catch { /* storage is off */ }
    } catch {
      out.className = 'bad';
      out.textContent = "The site didn't answer. Check your connection and try again.";
    }
    button.disabled = false;
  });
}

const list = document.getElementById('list');
if (list) {
  const find = document.getElementById('find'), song = document.getElementById('song'), count = document.getElementById('count');
  const cards = [...list.children];
  for (const s of [...new Set(cards.map(c => c.dataset.song))].sort((a, b) => a.localeCompare(b))) song.add(new Option(s, s));
  const fold = s => s.normalize('NFKD').replace(/\p{M}/gu, '').toLowerCase();
  const show = () => {
    const words = fold(find.value).split(/\s+/).filter(Boolean);
    let n = 0;
    for (const c of cards) {
      const text = fold(c.dataset.find);
      c.hidden = !((!song.value || c.dataset.song === song.value) && words.every(w => text.includes(w)));
      n += !c.hidden;
    }
    count.textContent = n ? `${n} ${n === 1 ? 'song' : 'songs'}` : 'No songs match. Try fewer words.';
  };
  find.addEventListener('input', show);
  song.addEventListener('change', show);
  show();
}
