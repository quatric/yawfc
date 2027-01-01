// node site/src/data/error-lookup.test.mjs   (needs site/public/error-codes.json from tools/gen_error_codes.py)
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { chainAt, lookupCode } from './error-lookup.js';
import { parseCode } from './error-channels.js';

const db = JSON.parse(readFileSync(new URL('../../public/error-codes.json', import.meta.url), 'utf8'));
const titles = (r) => r.channels.map((c) => c.title);
const wiimmfiTypes = (r) => r.wiimmfi.map((e) => e[0]);

// typing
assert.equal(parseCode('hello'), null);
assert.equal(parseCode(''), null);
assert.equal(parseCode('12345678'), null);
assert.deepEqual(parseCode(' NEWS 000006 '), { n: 6, digits: '000006', prefix: 'NEWS', only: 'news' });
assert.equal(parseCode('237-892').n, 237892);

// chain lookup: before the first run, inside one, after the last
assert.equal(chainAt([10, 1, 20, 0], 5), 0);
assert.equal(chainAt([10, 1, 20, 0], 10), 1);
assert.equal(chainAt([10, 1, 20, 0], 19), 1);
assert.equal(chainAt([10, 1, 20, 0], 99), 0);

// a ban code: both exact descriptions and Wiimmfi's chain
const ban = lookupCode(db, '20102');
assert.ok(ban.found);
assert.equal(ban.known.length, 2);
assert.ok(ban.wiimmfi.length > 0);

// a six-digit code with leading zero is the same code
assert.deepEqual(lookupCode(db, '020102').known, ban.known);

// Everybody Votes / Check Mii Out: 404 from the server
const notFound = lookupCode(db, '237892');
assert.ok(titles(notFound).includes('HTTP status 404'));
assert.deepEqual(notFound.channels[0].ch, ['vote', 'cmoc']);

// connection codes name the interface and the SOStartup error
const conn = lookupCode(db, '51330');
assert.ok(titles(conn).includes('Connection failed on Wii network settings 1 (wireless)'));
assert.ok(conn.families.some((f) => f[0] === '513'), 'the 513-- family');

// 231000 is the common transport failure; 231405 is an SSL detail
assert.match(lookupCode(db, '231000').channels[0].text, /common transport failure/);
assert.equal(lookupCode(db, '231405').channels[0].title, 'SSL or certificate failure, detail 5');

// Check Mii Out's own families
assert.equal(lookupCode(db, '258404').channels[0].title, 'HTTP status 404');
assert.equal(lookupCode(db, '257100').channels[0].title, 'X-RESULT 100');
assert.equal(lookupCode(db, '252301').channels[0].kind, 'inferred');

// News and Forecast: the prefix limits which channel answers
assert.equal(lookupCode(db, 'NEWS000006').channels.length, 1);
assert.equal(lookupCode(db, 'NEWS000006').channels[0].ch.join(), 'news,forecast');
assert.equal(lookupCode(db, 'FORE000099').channels[0].title, 'Shown as NEWS000099 or FORE000099');
assert.equal(lookupCode(db, 'NEWS000004').channels[0].kind, 'absent');
assert.deepEqual(lookupCode(db, 'NEWS237892').channels, [], 'a prefix keeps other channels\' codes out');

// Nintendo Channel: literal codes, and codes the binary never builds
assert.equal(lookupCode(db, '262000').channels[0].kind, 'documented');
assert.equal(lookupCode(db, '262204').channels[0].kind, 'absent');

// WiiConnect24 codes
assert.equal(lookupCode(db, '109106').channels[0].title, 'WiiConnect24 error');
assert.equal(lookupCode(db, '109018').channels[0].title, 'WiiConnect24 error, IOS error -18');
assert.equal(lookupCode(db, '109019').channels[0].title, 'WiiConnect24 error, IOS error -19');
assert.equal(lookupCode(db, '109015').channels.length, 0, 'IOS error -15 is not on the channel\'s list');
assert.equal(lookupCode(db, '50299').channels[0].title, 'No network configuration');

// a short entry is the start of a five-digit family, with its note
const dns = lookupCode(db, '521');
assert.equal(dns.families[0][0], '521');
assert.equal(dns.notes.length, 1);
assert.equal(dns.wiimmfi.length, 0);

// the dropped sentence does not ship
assert.ok(!JSON.stringify(db.notes).includes('check it ASAP'));

// nothing known
const none = lookupCode(db, '999999');
assert.equal(none.found, false);
assert.equal(wiimmfiTypes(none).length, 0);

// codes from the Error Codes support page (tools/gen_error_codes.py, EXTRA_*)
assert.equal(lookupCode(db, '00008').known[0].t, 'Low-level Nintendo DS wireless library startup error.');
assert.equal(lookupCode(db, '00710').known[0].t, 'Low-level Nintendo DS wireless library startup error.');
// leading zeros never change the answer
const same = (a, b) => {
  const strip = (text) => { const { code, ...rest } = toJson(lookupCode(db, text)); return rest; };
  assert.deepEqual(strip(a), strip(b), `${a} and ${b} should match`);
};
same('8', '00008');
same('4', '00004');
same('521', '00521');
same('50500', '050500');
same('52003', '052003');
same('20102', '020102');
assert.equal(lookupCode(db, '50001').known[0].t, 'No access point was found during the scan.');
assert.equal(lookupCode(db, '052103').known[0].t, 'Nintendo Wi-Fi USB Connector connection failure.');
assert.equal(lookupCode(db, '340605').known[0].t, 'Flipnote Studio reported internal transport error 5.');
assert.equal(lookupCode(db, '050500').families[0][0], '505');
assert.equal(lookupCode(db, '050600').families[0][0], '506');
assert.equal(lookupCode(db, '020500').families[0][0], '205');
assert.ok(lookupCode(db, '050150').notes.some((n) => n.includes('could not reach the Internet')));

// the generated table reproduces Wiimmfi's own class names
assert.ok(wiimmfiTypes(lookupCode(db, '100000')).includes('Class'));

// Square Enix codes, and families of six-digit codes
assert.equal(lookupCode(db, '10030').known[0].g, 'Square Enix games');
assert.equal(lookupCode(db, '11101').known.at(-1).g, 'Dragon Quest IX');
assert.equal(lookupCode(db, '207912').families[0][0], '2079');
assert.deepEqual(lookupCode(db, '205942').families.map((f) => f[0]), ['20594', '2059', '205', '20']);
assert.equal(toJson(lookupCode(db, '207912')).families[0].size, 6);
assert.ok(lookupCode(db, '20102').families.every((f) => (f[4] ?? 5) === 5), 'six-digit families stay off five-digit codes');

console.log('ok');

import { toJson } from './error-lookup.js';
const j = toJson(lookupCode(db, '237892'));
assert.equal(j.code, '237892');
assert.deepEqual(j.channels[0].channels, ['Everybody Votes Channel', 'Check Mii Out Channel']);
assert.ok(!JSON.stringify(toJson(lookupCode(db, '20110'))).includes('<a '));
console.log('json ok');
