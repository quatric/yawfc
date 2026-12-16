// Looks a typed error code up in everything the error page knows. No DOM in here, so it can be tested on its own.
import { channelResults, parseCode } from './error-channels.js';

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

  // Five-digit codes come in families ("513--"), so a short entry is read as the start of one, and a
  // zero-padded six-digit one ("051330") as the five-digit code it is.
  const family = digits.length < 5 ? digits : n < 100000 ? String(n).padStart(5, '0') : null;

  const channelHits = channelResults(n, p.only);
  const known = n >= 10000 && !p.only ? db.known[n] ?? [] : [];
  const families = family && !p.only ? db.prefixes.filter((f) => family.startsWith(f[0])) : [];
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
