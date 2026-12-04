// Astro prefixes every page with a doctype; only layout.html is a whole document, the others are body fragments.
import { readdirSync, readFileSync, writeFileSync } from 'node:fs';
const dir = '../jwtb/web/t/';
for (const f of readdirSync(dir)) {
  if (f === 'layout.html') continue;
  writeFileSync(dir + f, readFileSync(dir + f, 'utf8').replace(/^<!DOCTYPE html>\s*/i, '').trimEnd() + '\n');
}
