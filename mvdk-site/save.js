// Builds a game save that holds one shared level, for March of the Minis (a received level) and Mini-Land Mayhem!
// (a level of your own, which is what its list of levels shows).
// Loaded by the play page, and by tools/test_mvdk_save.mjs.
const SAVE_SIZE = 0x40000, DOWNLOADED = 0x14000, SLOT = 0x700, MIRROR = 25;
// A freshly formatted save is 0xFF except the signature and four zero bytes at the start of every block.
const BLOCKS = [[0x100, 0x500, 21], [0x6a00, 0x600, 10], [0xa600, 0x100, 3], [0xb000, 0x800, 12], [0x10f00, 0x700, 46]];
// DeSmuME's .dsv footer: save type and sizes (256 KiB).
const FOOTER = "fDwtLVNuaXAgYWJvdmUgaGVyZSB0byBjcmVhdGUgYSByYXcgc2F2IGJ5IGV4Y2x1ZGluZyB0aGlzIERlU211TUUgc2F2ZWRhdGEgZm9vdGVyOgEAAQAAAAQABQAAAAMAAAAAAAQAAAAAAHwtREVTTVVNRSBTQVZFLXw=";

/** A level file is a 60-byte header plus 4 bytes per object, with the object count at 0x34. */
function levelLength(level) {
  return level.length >= 60 ? 60 + 4 * (level[0x34] | (level[0x35] << 8)) : Infinity;
}

function buildSave(level) {
  const length = levelLength(level);
  if (length > level.length || length > SLOT - 8) throw new Error("This is not a March of the Minis level.");

  const footer = Uint8Array.from(atob(FOOTER), (c) => c.charCodeAt(0));
  const save = new Uint8Array(SAVE_SIZE + footer.length).fill(0xff, 0, SAVE_SIZE);
  save.set(footer, SAVE_SIZE);
  save.fill(0, 0, 32);
  save.set(new TextEncoder().encode("MUNCHKIN_SAVE_DATA"), 0);
  for (const [start, step, count] of BLOCKS)
    for (let i = 0; i < count; i++) save.fill(0, start + i * step, start + i * step + 4);

  // Slot: u32 checksum, u32 zero, level. The checksum is the sum of the u16 words after it, plus 0x67D.
  const slot = new Uint8Array(SLOT);
  slot.set(level.subarray(0, length), 8);
  // Byte 0x29 of the level says where it came from. An uploaded file still says 1, its author's own, and the game greys
  // out such a level among the received ones; 4 is what the game has in the levels it downloaded.
  slot[8 + 0x29] = 4;
  const view = new DataView(slot.buffer);
  let sum = 0x67d;
  for (let i = 4; i < SLOT; i += 2) sum += view.getUint16(i, true);
  view.setUint32(0, sum >>> 0, true);
  save.set(slot, DOWNLOADED);
  save.set(slot, DOWNLOADED + MIRROR * SLOT);
  return save;
}

// Mini-Land Mayhem!: 512 KiB. Records are a u32 checksum followed by data; the checksum is the sum of the data's u16
// words, plus the data's length, plus 1.
const MLM_SIZE = 0x80000;
const MLM_BLOCKS = [[0x400, 0x500, 6], [0x2200, 0x100, 9], [0x2f00, 0x500, 6], [0x4d00, 0x800, 223]];
const MLM_FOOTER = "fDwtLVNuaXAgYWJvdmUgaGVyZSB0byBjcmVhdGUgYSByYXcgc2F2IGJ5IGV4Y2x1ZGluZyB0aGlzIERlU211TUUgc2F2ZWRhdGEgZm9vdGVyOgEFBAAAAAgABgAAAAMAAAAAAAgAAAAAAHwtREVTTVVNRSBTQVZFLXw=";
// The player record: a user name ("yawfc"), and the flags that have the Construction Zone's lessons done, without which
// its levels stay locked.
const MLM_PLAYER = "000000007f7f200305000500010302642d434300000301000f0000001000200001000000100000000100000079006100770066006300";

function mlmRecord(save, offset, data) {
  const view = new DataView(data.buffer);
  let sum = data.length + 1;
  for (let i = 0; i < data.length; i += 2) sum += view.getUint16(i, true);
  new DataView(save.buffer).setUint32(offset, sum >>> 0, true);
  save.set(data, offset + 4);
}

function buildMlmSave(level) {
  if (level.length !== 2000) throw new Error("This is not a Mini-Land Mayhem! level.");

  const footer = Uint8Array.from(atob(MLM_FOOTER), (c) => c.charCodeAt(0));
  const save = new Uint8Array(MLM_SIZE + footer.length).fill(0xff, 0, MLM_SIZE);
  save.set(footer, MLM_SIZE);
  save.fill(0, 0, 32);
  save.set(new TextEncoder().encode("PROTOTYPE"), 0);
  for (const [start, step, count] of MLM_BLOCKS)
    for (let i = 0; i < count; i++) save.fill(0, start + i * step, start + i * step + 4);

  const player = new Uint8Array(80);
  player.set(MLM_PLAYER.match(/../g).map((h) => parseInt(h, 16)));
  save.fill(0, 0x2200, 0x2300);
  mlmRecord(save, 0x2200, player);

  // Level slot: checksum, then a zero word and the level, counted as 2000 bytes; the rest of the slot is zero.
  const slot = new Uint8Array(0x800 - 4);
  slot.set(level, 4);
  const view = new DataView(slot.buffer);
  let sum = 2000 + 1;
  for (let i = 0; i < 2000; i += 2) sum += view.getUint16(i, true);
  new DataView(save.buffer).setUint32(0x4d00, sum >>> 0, true);
  save.set(slot, 0x4d04);
  return save;
}
