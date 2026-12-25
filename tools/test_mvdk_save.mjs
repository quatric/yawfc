// Checks mvdk-site/save.js against the save layout the game itself wrote.
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";

const { buildSave, buildMlmSave } = new Function(readFileSync(new URL("../mvdk-site/save.js", import.meta.url), "utf8") + "\nreturn { buildSave, buildMlmSave };")();

const level = new Uint8Array(60 + 4 * 2);
level.set([1, 2, 3, 4]);
level[0x34] = 2;
const save = buildSave(level);
assert.equal(save.length, 262144 + 122);
assert.equal(new TextDecoder().decode(save.subarray(0, 18)), "MUNCHKIN_SAVE_DATA");
for (const slot of [0x14000, 0x14000 + 25 * 0x700]) {
  const view = new DataView(save.buffer, slot, 0x700);
  let sum = 0x67d;
  for (let i = 4; i < 0x700; i += 2) sum += view.getUint16(i, true);
  assert.equal(view.getUint32(0, true), sum);
  assert.deepEqual(save.slice(slot + 8, slot + 12), new Uint8Array([1, 2, 3, 4]));
}
assert.deepEqual(save.slice(0x6a00, 0x6a06), new Uint8Array([0, 0, 0, 0, 255, 255]));
// A player's upload is marked as received, so the game lets it be played.
const own = new Uint8Array(60);
own[0x29] = 1;
assert.equal(buildSave(own)[0x14000 + 8 + 0x29], 4);
assert.equal(own[0x29], 1);
assert.throws(() => buildSave(new Uint8Array(10)));
assert.throws(() => buildSave(level.subarray(0, 62)));
// The block offsets of a save the game formatted itself.
const formatted = "100 600 b00 1000 1500 1a00 1f00 2400 2900 2e00 3300 3800 3d00 4200 4700 4c00 5100 5600 5b00 6000 6500 6a00 7000 7600 7c00 8200 8800 8e00 9400 9a00 a000 a600 a700 a800 b000 b800 c000 c800 d000 d800 e000 e800 f000 f800 10000 10800 10f00 11600 11d00 12400 12b00 13200 13900 14000 14700 14e00 15500 15c00 16300 16a00 17100 17800 17f00 18600 18d00 19400 19b00 1a200 1a900 1b000 1b700 1be00 1c500 1cc00 1d300 1da00 1e100 1e800 1ef00 1f600 1fd00 20400 20b00 21200 21900 22000 22700 22e00 23500 23c00 24300 24a00"
  .split(" ").map((h) => parseInt(h, 16));
const expected = new Uint8Array(262144).fill(0xff);
expected.fill(0, 0, 32).set(new TextEncoder().encode("MUNCHKIN_SAVE_DATA"));
for (const o of formatted) expected.fill(0, o, o + 4);
for (const slot of [0x14000, 0x14000 + 25 * 0x700]) expected.set(save.subarray(slot, slot + 0x700), slot);
assert.ok(Buffer.from(save.subarray(0, 262144)).equals(Buffer.from(expected)), "save differs from a formatted one");
// Mini-Land Mayhem!: the player record and slot the game accepted.
const mlm = buildMlmSave(new Uint8Array(2000).fill(1));
assert.equal(mlm.length, 524288 + 122);
assert.equal(new TextDecoder().decode(mlm.subarray(0, 9)), "PROTOTYPE");
assert.deepEqual([...mlm.subarray(0x2200, 0x2204)], [0xd9, 0x32, 0x01, 0x00]);
assert.equal(new DataView(mlm.buffer).getUint32(0x4d00, true), (2001 + 0x101 * 998) >>> 0);
assert.deepEqual([...mlm.subarray(0x4d08, 0x4d0a)], [1, 1]);
assert.deepEqual([...mlm.subarray(0x5500, 0x5506)], [0, 0, 0, 0, 255, 255]);
assert.throws(() => buildMlmSave(new Uint8Array(1999)));
console.log("save.js ok");
