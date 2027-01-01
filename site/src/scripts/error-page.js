// The browser side of yawfc.com/error: reads the box, looks the code up, draws the answer.
import { channels } from '../data/error-channels.js';
import { lookupCode, toJson } from '../data/error-lookup.js';

const input = document.getElementById('code');
const out = document.getElementById('result');
const form = document.getElementById('lookup');
let db = null;
let asJson = false;

const el = (tag, cls, text) => {
  const e = document.createElement(tag);
  if (cls) e.className = cls;
  if (text !== undefined) e.textContent = text;
  return e;
};

// Wiimmfi's text carries a little HTML (bold, links). Only those two survive; everything else is read as text.
function appendInfo(parent, html) {
  const doc = new DOMParser().parseFromString(html, 'text/html');
  (function walk(from, to) {
    for (const node of from.childNodes) {
      if (node.nodeType === Node.TEXT_NODE) { to.append(node.textContent); continue; }
      if (node.nodeType !== Node.ELEMENT_NODE) continue;
      const tag = node.tagName.toLowerCase();
      if (tag === 'a' && /^https?:\/\//i.test(node.getAttribute('href') || '')) {
        const a = el('a');
        a.href = node.getAttribute('href');
        a.rel = 'noopener';
        walk(node, a);
        to.append(a);
      } else if (tag === 'b' || tag === 'strong') {
        const b = el('b');
        walk(node, b);
        to.append(b);
      } else walk(node, to);
    }
  })(doc.body, parent);
}

// the advice text from the notes: blank lines split paragraphs, `x` is code
function appendRich(parent, text) {
  for (const para of text.split(/\n\s*\n/)) {
    const p = el('p');
    para.split('\n').forEach((line, i) => {
      if (i) p.append(document.createElement('br'));
      line.split(/`([^`]+)`/).forEach((part, j) => p.append(j % 2 ? el('code', null, part) : part));
    });
    parent.append(p);
  }
}

const panel = (title, icon, color) => {
  const sec = el('section', `panel res ${color}`);
  const h = el('h3');
  const i = el('i', `fa-solid ${icon}`);
  i.setAttribute('aria-hidden', 'true');
  h.append(i, title);
  sec.append(h);
  return sec;
};

function channelCard(r) {
  const card = el('article', `card kind-${r.kind}`);
  const badges = el('div', 'badges');
  for (const id of r.ch) {
    const c = channels[id];
    const a = el('a', 'badge', c.name);
    a.href = c.url;
    a.rel = 'noopener';
    a.title = `${c.name}${c.build ? ` (${c.build})` : ''}: ${c.section} of the write-up`;
    badges.append(a);
  }
  if (r.kind !== 'documented') badges.append(el('span', `badge kind`, r.kind === 'inferred' ? 'Best reading' : 'Never produced'));
  card.append(badges, el('h4', null, r.title), el('p', null, r.text));
  return card;
}

const TYPE_ORDER = ['Class', 'Section', 'Group', 'Error', 'Device', 'Solution', 'Note'];

function render(res, raw) {
  out.replaceChildren();
  if (!res) {
    out.append(el('p', 'msg', raw.trim() ? 'That does not look like an error code. Codes are made of 1 to 7 digits, like 20110 or 237892, and can start with NEWS or FORE.' : 'Type a code to see what it means.'));
    return;
  }
  const head = el('div', 'res-head');
  const isFamily = !res.known.length && !res.prefix && res.family !== null && res.family.length < 5;
  head.append(el('h2', null, isFamily ? `Codes starting with ${res.family}` : `Error ${res.prefix ?? ''}${res.digits}`));
  const tog = el('button', 'tab', asJson ? 'Show as cards' : 'View as JSON');
  tog.type = 'button';
  tog.setAttribute('aria-pressed', String(asJson));
  tog.addEventListener('click', () => { asJson = !asJson; setFormat(); render(res, raw); });
  head.append(tog);
  out.append(head);

  if (asJson) {
    const text = JSON.stringify(toJson(res), null, 2);
    const bar = el('div', 'badges');
    const copy = el('button', 'tab', 'Copy');
    copy.type = 'button';
    copy.addEventListener('click', () => navigator.clipboard.writeText(text).then(() => { copy.textContent = 'Copied'; setTimeout(() => { copy.textContent = 'Copy'; }, 1600); }));
    const dl = el('a', 'tab', 'Download');
    dl.href = URL.createObjectURL(new Blob([text], { type: 'application/json' }));
    dl.download = `error-${res.digits}.json`;
    bar.append(copy, dl);
    const pre = el('pre', 'json');
    pre.textContent = text;
    out.append(bar, pre);
    return;
  }

  if (!res.found) {
    const p = el('p', 'msg');
    p.append(`Nothing is listed for ${res.digits}. Codes from Wiimmfi's list, the games' own tables and the channel write-ups are all searched. Check the digits, or try the code without its leading zeros.`);
    out.append(p);
    return;
  }

  if (res.channels.length) {
    const sec = panel('From the channels', 'fa-tower-broadcast', 'c-green');
    sec.append(el('p', 'src', 'Read from the channels\' own code in the reverse-engineering write-ups.'));
    const list = el('div', 'cards');
    res.channels.forEach((r) => list.append(channelCard(r)));
    sec.append(list);
    out.append(sec);
  }

  if (res.known.length || res.families.length || res.notes.length) {
    const sec = panel(res.known.length ? 'What it means' : `Codes starting with ${res.family ?? res.families[0]?.[0] ?? res.digits}`, 'fa-circle-info', 'c-orange');
    const list = el('div', 'cards');
    for (const k of res.known) {
      const card = el('article', 'card');
      if (k.g || k.s) {
        const badges = el('div', 'badges');
        if (k.g) badges.append(el('span', 'badge kind', k.g));
        if (k.s) badges.append(el('code', 'sym', k.s));
        card.append(badges);
      }
      appendRich(card, k.t);
      list.append(card);
    }
    for (const [digits, group, text, symbol, size = 5] of res.families) {
      const card = el('article', 'card');
      const badges = el('div', 'badges');
      badges.append(el('span', 'badge kind', group), el('code', 'pattern', digits.padEnd(size, 'x')));
      if (symbol) badges.append(el('code', 'sym', symbol));
      card.append(badges);
      appendRich(card, text);
      list.append(card);
    }
    sec.append(list);
    if (res.notes.length) {
      const note = el('div', 'note');
      note.append(el('h4', null, 'Good to know'));
      res.notes.forEach((t) => appendRich(note, t));
      sec.append(note);
    }
    out.append(sec);
  }

  if (res.wiimmfi.length) {
    const sec = panel('In Wiimmfi\'s error list', 'fa-list-tree', 'c-blue');
    const src = el('p', 'src');
    src.append('From ');
    const a = el('a', null, 'Wiimmfi\'s error list');
    a.href = 'https://wiimmfi.de/error';
    a.rel = 'noopener';
    src.append(a, '. The pattern is the group of codes an entry covers, and each letter stands for a digit.');
    sec.append(src);
    const ol = el('ol', 'chain');
    for (const [type, name, info] of res.wiimmfi) {
      const li = el('li', `t-${TYPE_ORDER.includes(type) ? type.toLowerCase() : 'other'}`);
      const meta = el('div', 'badges');
      meta.append(el('span', 'badge kind', type), el('code', 'pattern', name));
      const body = el('p');
      appendInfo(body, info);
      li.append(meta, body);
      ol.append(li);
    }
    sec.append(ol);
    out.append(sec);
  }
}

function setFormat() {
  const url = new URL(location.href);
  if (asJson) url.searchParams.set('format', 'json'); else url.searchParams.delete('format');
  history.replaceState(null, '', url);
}

function run(raw, push = true) {
  render(lookupCode(db, raw), raw);
  if (!push) return;
  const url = new URL(location.href);
  if (raw.trim()) url.searchParams.set('code', raw.trim()); else url.searchParams.delete('code');
  history.replaceState(null, '', url);
}

async function start() {
  out.replaceChildren(el('p', 'msg', 'Loading the error lists...'));
  try {
    const r = await fetch('/error-codes.json');
    if (!r.ok) throw new Error(String(r.status));
    db = await r.json();
  } catch (e) {
    out.replaceChildren(el('p', 'msg', 'The error lists could not be loaded. Reload the page to try again.'));
    return;
  }
  const params = new URLSearchParams(location.search);
  asJson = params.get('format') === 'json';
  const first = params.get('code') || input.value;
  input.value = first;
  run(first, false);
  input.addEventListener('input', () => run(input.value));
  form.addEventListener('submit', (e) => { e.preventDefault(); run(input.value); });
  document.querySelectorAll('[data-example]').forEach((b) => b.addEventListener('click', () => {
    input.value = b.dataset.example;
    run(input.value);
    input.focus();
  }));
}

start();
