// Looks a typed error code up in everything the error page knows. No DOM in here, so it can be tested on its own.
import { channelResults, channels, parseCode } from './error-channels.js';

/** The chain id for a code: the run in `runs` that starts at or below it. `runs` is [first code, chain id, ...]. */
export function chainAt(runs, code) {
  let lo = 0;
  let hi = runs.length / 2 - 1;
  let found = 0;
  while (lo <= hi) {
    const mid = (lo + hi) >> 1;
    if (runs[mid * 2] <= code) { found = runs[mid * 2 + 1]; lo = mid + 1; } else hi = mid - 1;
  }
  return found;
}

/**
 * @param db  the parsed error-codes.json
 * @param text  what was typed: "237892", "051330", "NEWS000006", or the start of a five-digit code like "513"
 * @returns null if `text` is not a code, else everything known about it
 */
export function lookupCode(db, text) {
  const p = parseCode(text);
  if (!p) return null;
  const { n, digits } = p;

  // Leading zeros do not change a code, so everything below works on the number: "00521", "521" and "0521"
  // are the same. Five-digit codes come in families ("513--"), so a number shorter than five digits is
  // read as the start of one, and a six-digit one with a zero in front ("051330") as the five-digit code it is.
  const family = n < 100000 ? String(n) : null;

  const channelHits = channelResults(n, p.only);
  const known = !p.only ? db.known[n] ?? [] : [];
  // A family covers one length of code: five digits unless the entry says six.
  const families = p.only ? [] : db.prefixes.filter(([start, , , , size = 5]) =>
    (size === 5 ? family !== null : n >= 100000 && n < 1000000) && String(n).startsWith(start));
  const notes = family && !p.only ? Object.entries(db.notes).filter(([k]) => family.startsWith(k)).map(([, v]) => v) : [];
  const wiimmfi = p.only ? [] : db.sets[chainAt(db.runs, n)].map((i) => db.entries[i]);

  return {
    ...p,
    family,
    channels: channelHits,
    known,
    families,
    notes,
    wiimmfi,
    found: channelHits.length + known.length + families.length + notes.length + wiimmfi.length > 0,
  };
}

const plain = (html) => html.replace(/<[^>]*>/g, '').replace(/&lt;/g, '<').replace(/&gt;/g, '>').replace(/&quot;/g, '"').replace(/&amp;/g, '&');

/** The same answer as plain data, for the JSON view: no HTML, channel ids turned into names. */
export function toJson(res) {
  return {
    code: res.digits,
    prefix: res.prefix,
    found: res.found,
    channels: res.channels.map((r) => ({ channels: r.ch.map((id) => channels[id].name), title: r.title, text: r.text, kind: r.kind })),
    known: res.known.map((k) => ({ text: k.t, group: k.g ?? null, symbol: k.s ?? null })),
    families: res.families.map(([prefix, group, text, symbol, size = 5]) => ({ prefix, size, group, text, symbol: symbol || null })),
    notes: res.notes,
    wiimmfi: res.wiimmfi.map(([type, pattern, info]) => ({ type, pattern, info: plain(info) })),
  };
}

/** One or two plain sentences about a result, for meta descriptions and structured data. */
export function summary(res) {
  const first = res.channels[0];
  const parts = [];
  if (res.known[0]) parts.push(res.known[0].t.split('\n')[0]);
  if (first) parts.push(`${first.title}. ${first.text}`);
  const err = res.wiimmfi.find((e) => e[0] === 'Error') ?? res.wiimmfi[res.wiimmfi.length - 1];
  if (err) parts.push(plain(err[2]));
  const text = parts.join(' ').replace(/\s+/g, ' ').trim();
  return text.length > 280 ? `${text.slice(0, 277).replace(/\s+\S*$/, '')}...` : text;
}
