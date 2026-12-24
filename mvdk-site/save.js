// Builds a March of the Minis save that holds one downloaded level, the way the game stores it after Nintendo WFC.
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
  const view = new DataView(slot.buffer);
  let sum = 0x67d;
  for (let i = 4; i < SLOT; i += 2) sum += view.getUint16(i, true);
  view.setUint32(0, sum >>> 0, true);
  save.set(slot, DOWNLOADED);
  save.set(slot, DOWNLOADED + MIRROR * SLOT);
  return save;
}
