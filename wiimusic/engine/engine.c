// Plays back a Wii Music clip: unpacks the Yaz data, reads each part's
// recorded moves and works out the notes the game would have played for them.
//
// The moves say when a player struck and how hard, never which note. The game
// picks the notes from the song's score as it plays, with a seeded random
// generator, so the same rules are followed here.
#include <stdint.h>
#include <stdlib.h>
#include <string.h>
#include <math.h>
#ifdef __EMSCRIPTEN__
#include <emscripten.h>
#else
#define EMSCRIPTEN_KEEPALIVE
#endif

#define REC_SIZE 0xFD60
#define TRACK_AT 0x7A4
#define TRACK_SIZE 0x28C8
#define STREAM_AT 0x7C
#define STREAM_SIZE 0x2800
#define BEAT 48
#define EARLY 12 // how far ahead of a score note a strike still counts for it
#define MAX_NOTES 24000
#define MAX_EVENTS 24000

enum { A = 0x800, B = 0x400, C = 0x4000, Z = 0x2000 };

static uint32_t be32(const uint8_t *p) { return (uint32_t)p[0] << 24 | p[1] << 16 | p[2] << 8 | p[3]; }

// Unpacks Yaz0 or Yaz1 data. Returns the unpacked size, or -1 if it is damaged.
EMSCRIPTEN_KEEPALIVE int yaz_decode(const uint8_t *s, int n, uint8_t *d, int cap) {
  if (n < 16 || memcmp(s, "Yaz", 3)) return -1;
  uint32_t size = be32(s + 4);
  if (size > (uint32_t)cap) return -1;
  int i = 16, o = 0, bits = 0, code = 0;
  while (o < (int)size) {
    if (!bits) { if (i >= n) return -1; code = s[i++]; bits = 8; }
    if (code & 0x80) { if (i >= n) return -1; d[o++] = s[i++]; }
    else {
      if (i + 1 >= n) return -1;
      int b = s[i] << 8 | s[i + 1]; i += 2;
      int len = b >> 12, at = o - (b & 0xFFF) - 1;
      if (len) len += 2; else { if (i >= n) return -1; len = s[i++] + 18; }
      if (at < 0) return -1;
      while (len-- && o < (int)size) d[o++] = d[at++];
    }
    code <<= 1; bits--;
  }
  return o;
}

// Unpacks DSP-ADPCM sound into 16-bit samples.
EMSCRIPTEN_KEEPALIVE void adpcm_decode(const uint8_t *s, const int16_t *coef, int n, int16_t *out) {
  int h1 = 0, h2 = 0;
  for (int i = 0; i < n; s += 8) {
    int scale = 1 << (s[0] & 15), c1 = coef[(s[0] >> 4 & 7) * 2], c2 = coef[(s[0] >> 4 & 7) * 2 + 1];
    for (int k = 0; k < 14 && i < n; k++, i++) {
      int v = s[1 + k / 2] >> (k & 1 ? 0 : 4) & 15;
      if (v > 7) v -= 16;
      v = ((v * scale * 2048) + 1024 + c1 * h1 + c2 * h2) >> 11;
      if (v > 32767) v = 32767; if (v < -32768) v = -32768;
      h2 = h1; h1 = v; out[i] = v;
    }
  }
}

// ---- recorded moves ----

typedef struct { const uint8_t *d; int p, n; } Bits;
static uint32_t rd(Bits *b, int k) {
  uint32_t v = 0;
  while (k--) { v = v << 1 | (b->p < b->n ? b->d[b->p >> 3] >> (7 - (b->p & 7)) & 1 : 0); b->p++; }
  return v;
}

enum { EV_NOTE = 1, EV_POSE, EV_MOD, EV_OFF, EV_AGAIN, EV_RESET, EV_HEAD };
typedef struct { int t, kind, btn, vel, flags, extra; } Event;
static Event evs[MAX_EVENTS];

static int flag_list(int mode, const int **out) {
  static const int f2[] = {C, Z, A, B, 8, 4, 1, 2, 0x10000, 0x20000, 0x40000, 0x80000};
  static const int f4[] = {C, Z, A, B, 0x10000, 0x20000};
  if (mode == 2) { *out = f2; return 12; }
  *out = f4;
  return mode == 4 ? 6 : 4;
}

// Reads one part. Returns the event count, or -1 if the data makes no sense.
static int read_events(const uint8_t *d, uint32_t *seed, int *mode_out, int *end) {
  Bits b = {d, 0, STREAM_SIZE * 8};
  int t = 0, mode = -1, n = 0, prev = 0;
  *end = 0;
  while (b.p + 2 < b.n) {
    if (rd(&b, 1)) t += rd(&b, 3);
    else if (rd(&b, 1)) t += rd(&b, 4);
    else if (!(t = rd(&b, 15))) break;
    if (t < prev) return -1;
    prev = *end = t;
    int k = 0;
    while (!rd(&b, 1)) if (++k > 7 || b.p >= b.n) return -1;
    Event e = {t, k, 0, 0, 0, 0};
    switch (k) {
    case 0: rd(&b, mode == 3 ? 15 : 30); continue;
    case EV_NOTE: {
      e.btn = rd(&b, 2); e.vel = rd(&b, 7);
      if (mode == 0 || mode == 3) { e.extra = rd(&b, 7); rd(&b, 3); }
      const int *f; int c = flag_list(mode, &f);
      for (int i = 0; i < c; i++) if (rd(&b, 1)) e.flags |= f[i];
      break;
    }
    case EV_POSE: e.extra = rd(&b, 4); break;
    case EV_MOD: e.flags = rd(&b, 2); if (mode == 2) rd(&b, 6); break;
    case EV_OFF: e.btn = rd(&b, 2); break;
    case EV_AGAIN: e.btn = rd(&b, 2); e.extra = rd(&b, 3); break;
    case EV_RESET: break;
    case EV_HEAD: *seed = rd(&b, 32); mode = rd(&b, 4); rd(&b, 6); break;
    }
    if (n < MAX_EVENTS) evs[n++] = e;
  }
  *mode_out = mode;
  return n;
}

// ---- score ----

typedef struct { int start, from, n; uint8_t key[16]; int dur; } Chord;
typedef struct { Chord *c; int n; } Line;
static Line lines[16];
static int beats_per_bar, intro;
// What the Tutes play: strikes on tracks 0-3, percussion on 4-7, whose keys 126 and 127 are marks (see tute_drum).
static const int32_t *cues;
static int cue_n, song_end, usual[2]; // the percussion the song has in its own style

// Score file: "WMSC", beats per bar, intro ticks, note count, then for each
// note its track, tick, key and length, all little-endian 32-bit.
static int load_score(const int32_t *s, int words) {
  for (int i = 0; i < 16; i++) { free(lines[i].c); lines[i].c = 0; lines[i].n = 0; }
  if (words < 4 || memcmp(s, "WMSC", 4) || s[3] < 0 || s[3] > (words - 4) / 4) return -1;
  beats_per_bar = s[1]; intro = s[2];
  cues = 0; cue_n = 0;
  if (words >= 4 + s[3] * 4 + 5) {
    const int32_t *q = s + 4 + s[3] * 4;
    if (!memcmp(q, "WMST", 4) && q[2] >= 0 && q[2] <= (words - 9 - s[3] * 4) / 5) {
      song_end = q[1]; cue_n = q[2]; usual[0] = q[3]; usual[1] = q[4]; cues = q + 5;
    }
  }
  int n = s[3]; s += 4;
  for (int i = 0; i < 16; i++) lines[i].c = calloc(n + 1, sizeof(Chord));
  for (int i = 0; i < n; i++, s += 4) {
    int tr = s[0] & 15, t = s[1], key = s[2] & 127;
    if (!key) continue; // key 0 holds playing hints, not notes
    Line *l = &lines[tr];
    Chord *c = l->n ? &l->c[l->n - 1] : 0;
    if (!c || t - c->start >= 3) {
      int from = 0;
      if (c) from = t - c->start < 2 * EARLY ? (t + c->start) >> 1 : t - EARLY;
      else if (t > EARLY) from = t - EARLY;
      c = &l->c[l->n++];
      c->start = t; c->from = from; c->dur = s[3];
    }
    if (c->n < 16) c->key[c->n++] = key;
  }
  return 0;
}

static int at(int line, int t) {
  Line *l = &lines[line];
  int lo = 0, hi = l->n;
  while (lo < hi) { int m = (lo + hi) / 2; if (l->c[m].from <= t) lo = m + 1; else hi = m; }
  return lo ? lo - 1 : l->n ? 0 : -1;
}

// ---- choosing notes ----

// Per-instrument settings, 24 words each: strength curves (3 pairs of floats),
// highest and lowest key, key shift for the four melodic roles, most notes at
// once, drum pattern number, sustained or not.
typedef struct {
  float curve[6];
  int32_t hi, lo, shift[4], poly, pattern, sustained, spare[9];
} Inst;
static Inst insts[80];
static uint8_t patterns[0xA000];
static int patterns_len;
enum { GROOVES = 0x6BB0 }; // the second file in patterns.bin

typedef struct {
  uint32_t seed, rng;
  int tick, prev_tick, last, arp_chord, arp, hit_chord, step, step_n, lead_chord, pedal;
} Player;

typedef struct { int32_t track, tick, dur, key, vel, art, sound, strike; } Note;
static Note notes[MAX_NOTES];
static int note_n;

static int rnd(Player *p) { p->rng = p->rng * 0x10DCD + 1; return p->rng >> 16 & 0xFFFF; }

static void advance(Player *p, int t) {
  static const uint32_t start[7] = {0x10DCD, 0x19660D, 0x260BCD5, 0x2E90EDD, 0x5D588B65, 0x6C078965, 0x7D2B89DD};
  p->prev_tick = p->tick; p->tick = t;
  if (p->prev_tick / BEAT == t / BEAT) return;
  uint32_t s = p->seed;
  for (int i = 0; i <= t / BEAT % 11; i++) s = s * 0x10DCD + 1;
  p->rng = start[(s >> 16 & 0xFFFF) % 7];
}

static int mod12(int v) { return v % 12; }

static int fold(const Inst *in, int k) {
  if (k > in->hi) k -= ((k - in->hi) / 12 + 1) * 12;
  else if (k < in->lo) k += ((in->lo - k) / 12 + 1) * 12;
  return k;
}

static int from_score(Player *p, const Inst *in, int role, int t, int *out) {
  int i = at(role, t), shift = role < 4 ? in->shift[role] : 0, n = 0;
  if (i < 0) return 0;
  Chord *c = &lines[role].c[i];
  if (c->n > in->poly) {
    out[n++] = shift + c->key[0];
    for (int k = c->n - 1; n < in->poly; k--) out[n++] = shift + c->key[k];
  } else for (; n < c->n; n++) out[n] = shift + c->key[n];
  p->last = out[0];
  return n;
}

static int arpeggio(Player *p, const Inst *in, int role, int t, int *out) {
  int i = at(14, t);
  if (i < 0) return from_score(p, in, role, t, out);
  Chord *c = &lines[14].c[i];
  p->arp++;
  if (p->arp_chord != c->start) { p->arp_chord = c->start; p->arp = 0; }
  int s[40], n = 0;
  for (int k = 0; k < c->n; k++) {
    int j = n++;
    while (j > 0 && c->key[k] < s[j - 1]) { s[j] = s[j - 1]; j--; }
    s[j] = c->key[k];
  }
  if (n == 4) {
    if (beats_per_bar == 3) { s[4] = s[2]; s[5] = s[1]; n = 6; }
    else { int b = s[1]; s[4] = s[3]; s[6] = s[2]; s[3] = s[5] = s[7] = b; n = 8; }
  } else if (n > 2) for (int k = 0, m = n; k < m - 2; k++) s[n++] = s[m - k - 2];
  out[0] = p->last = s[p->arp % n] + in->shift[role];
  return 1;
}

static int improvise(Player *p, const Inst *in, int role, int t, int bass, int *out) {
  int mi = at(role, t), ci = at(14, t), si = at(15, t);
  if (mi < 0 || ci < 0 || si < 0) return from_score(p, in, role, t, out);
  Chord *m = &lines[role].c[mi], *c = &lines[14].c[ci], *s = &lines[15].c[si];

  // Aim between this melody note and the next, in a window that narrows.
  float wide = bass ? 5 : 9, tight = 3, hold = 0.1f, into = t - m->start, len = 384, next = m->key[0];
  if (mi + 1 < lines[role].n) { len = m[1].start - m->start; next = m[1].key[0]; }
  int centre = (int)(0.5f + m->key[0] + into * (next - m->key[0]) / len), width = wide;
  if (into < 0) centre = next;
  else if (into >= len * hold)
    width = len < into ? tight : (int)(0.5f + wide + (tight - wide) / (len - len * hold) * (into - len * hold));
  int lo = centre - width, hi = centre + width;

  int chord[20], cn = 0;
  for (int i = 0; i < c->n; i++) for (int j = 0; j < s->n; j++) if (mod12(s->key[j]) == mod12(c->key[i])) {
    for (int k = mod12(c->key[i]); k < 128; k += 12) if (k >= lo && k <= hi) { chord[cn] = k; cn = (cn + 1) % 20; }
    break;
  }

  int k = 0, near = 0, first = 0;
  if (!bass) {
    int up = 1000, down = -1000, step[2], sn = 0;
    for (int i = 0; i < s->n; i++) {
      int d = mod12(s->key[i]) - mod12(p->last);
      if (d < -6) d += 12; else if (d > 6) d -= 12;
      if (d > 0 && d < up) up = d;
      if (d < 0 && d > down) down = d;
    }
    int try[2] = {up, down}, tn = 2;
    if (up != -down) { tn = 1; if (-down < up) try[0] = down; }
    for (int i = 0; i < tn; i++) if (p->last + try[i] >= lo && p->last + try[i] <= hi) step[sn++] = p->last + try[i];

    // Both hands at once: the second takes a chord note below the first.
    if (t - p->prev_tick <= 3) {
      int best = 0xFFFF;
      for (int i = 0; i < c->n; i++) {
        int d = mod12(c->key[i]) - mod12(p->last);
        if (d > 0) d -= 12;
        if (-d < best && -d > 2) { best = -d; k = p->last + d; }
      }
      if (k < lo - 6) k += ((rnd(p) & 1) + 1) * 12;
      if (k > hi + 3) k -= 12;
    }
    if (!k) {
      if (p->lead_chord == m->start) first = !(rnd(p) & 1) ? 0 : 1;
      else { p->lead_chord = m->start; first = 1; }
      int steps = first ? !cn : 1;
      if (steps && sn) k = sn == 1 ? step[0] : step[rnd(p) % sn];
      else if (cn) k = chord[rnd(p) % cn];
      else near = 1;
    }
  } else if (cn) k = chord[rnd(p) % cn];
  else near = 1;

  if (near) { // nothing in reach: the closest chord note
    int best = 0xFFFF, d2[2] = {0, 0}, dn = 0;
    for (int i = 0; i < c->n; i++) {
      int d = mod12(c->key[i]) - mod12(centre);
      if (d < -6) d += 12;
      if (d > 6) d -= 12;
      if (abs(d) == best) { d2[1] = d; dn = 2; }
      else if (abs(d) < best) { d2[0] = d; dn = 1; best = abs(d); }
    }
    k = centre + (dn == 1 ? d2[0] : d2[rnd(p) & 1]);
  }
  out[0] = p->last = fold(in, k + in->shift[role]);
  return 1;
}

static int hand_drum(Player *p, const Inst *in, int art, int t) {
  if (art == 1 || art == 2) return 5;
  if (art == 3) return 4;
  int base = in->pattern * 0x3D8, four = beats_per_bar == 4;
  if (in->pattern < 0 || base + 0x3D8 > patterns_len) return 0;
  const uint8_t *q = patterns + base;
  int len = (four + 3) * (be32(q + (four ? 0x3C4 : 0x3C0)) ? 2 : 1) * BEAT, x = ((t % len) + len) % len, j;
  q += four ? 0x1D0 : 0x10;
  for (j = 0; j < 16; j++) {
    int pos = be32(q + j * 28 + 24), last = j == 15 || (int)be32(q + j * 28 + 52) >= len;
    int next = last ? len : (int)be32(q + j * 28 + 52), tol = (next - pos) / 2 < 8 ? (next - pos) / 2 : 8;
    if (x >= pos - 8 && x < next - tol) break;
    if (last) { j = 0; break; }
  }
  q += (j & 15) * 28;
  int step = t - x + be32(q + 24) + (x >= len - 8 ? len : 0);
  if (step != p->step) { p->step = step; return be32(q + 20) & 0xFF; }
  int w[5], sum = 0, r;
  for (int i = 0; i < 5; i++) sum += w[i] = be32(q + i * 4);
  r = rnd(p) % (sum < 1 ? 1 : sum);
  for (int i = 0; i < 4; i++) if ((r -= w[i]) < 0) return i;
  return 4;
}

static int kit_drum(Player *p, int mode, int btn, int f) {
  if (btn == 2) return 0;
  int crash = mode == 2 ? 1 : 0x40000, side = mode == 2 ? 2 : 0x80000, tom = mode == 2 ? 0xC : 0x30000;
  if (f & crash) return 7;
  if (f & tom) return 8;
  if (f & side) return 9;
  if (btn == 0) return f & A ? 6 : f & B ? 1 : p->pedal ? 2 : 3;
  return f & C ? 5 : f & Z ? 1 : p->pedal ? 2 : 3;
}

static int velocity(const Inst *in, int btn, int v) {
  const float *c = in->curve + (btn < 3 ? btn * 2 : 0);
  if (c[0] <= 0 || in->curve[0] > 10) c = in->curve;
  if (c[0] > 10) { // singers and the like give their levels directly
    int r = c[1] + (c[0] - c[1]) * v / 64.0f;
    return r > 127 ? 127 : r;
  }
  float x = c[1] + 4.5f * v / 64 * (c[0] - c[1]) / 9;
  int r = x > 0 ? 0.5f + sqrtf(x) * 127 : 0;
  return r > 127 ? 127 : r;
}

static void emit(int track, int tick, int dur, int key, int vel, int art, int sound, int strike) {
  if (note_n < MAX_NOTES) notes[note_n++] = (Note){track, tick, dur, key, vel, art, sound, strike};
}

static void play_note(Player *p, int role, int inst, int mode, int t, int dur, int btn, int vel, int flags) {
  const Inst *in = &insts[inst];
  int ac = (flags & (A | C)) != 0, bz = (flags & (B | Z)) != 0, art = ac && bz ? 1 : ac ? 2 : bz ? 3 : 0;
  int st = t - intro, v = velocity(in, btn, vel);
  if (st < 0 && st >= -EARLY) st = 0;
  advance(p, st < 0 ? 0 : st);
  if (inst >= 67) { emit(role, t, 0, 0, v, art, kit_drum(p, mode, btn, flags), btn); return; }
  if (inst >= 40) { emit(role, t, 0, 0, v, art, hand_drum(p, in, art, st), btn); return; }
  int out[16], n, line = role > 3 ? 0 : role;
  if (st < 0) { // before the song starts there is no score to follow
    n = 1; out[0] = p->last ? p->last : fold(in, 60 + in->shift[line]);
  } else {
    int hit = at(line, st), again = hit >= 0 && hit == p->hit_chord;
    p->hit_chord = hit;
    if (line == 2) n = art == 1 || art == 2 ? arpeggio(p, in, line, st, out) : from_score(p, in, line, st, out);
    else if (art == 1 || art == 2 || !again) n = from_score(p, in, line, st, out);
    else n = improvise(p, in, line, st, line == 3, out);
  }
  for (int i = 0; i < n; i++) emit(role, t, dur, out[i], v, art, -1, btn);
}

// A Tute's strike. Their scores say how loud, so the instrument's own curve isn't used.
static void tute_note(Player *p, int role, int inst, int t, int dur, int vel) {
  int from = note_n;
  play_note(p, role, inst, 2, t + intro, dur, 0, 58, 0);
  for (; from < note_n; from++) notes[from].vel = vel;
}

// Percussion Tutes loop a two-bar groove of their instrument's, with a velocity for each twelfth of a beat. Key 127 starts
// it over, its velocity picking the variation, and between two 126s they play what is written instead.
static void tute_drum(Player *p, int role, int inst, int track) {
  int written = 0, kind = 0, from = 0, i = 0, four = beats_per_bar == 4, steps = four ? 96 : 72;
  for (int t = 0; t < song_end; t++) {
    for (; i < cue_n && cues[i * 5 + 1] <= t; i++) {
      const int32_t *c = cues + i * 5;
      if (c[0] != track) continue;
      if (c[2] == 126) written = c[3] == 1 ? 1 : c[3] == 127 ? 0 : written;
      else if (c[2] == 127) { kind = c[3] == 1 ? 0 : c[3] == 32 ? 1 : kind; from = t; }
      else if (written && c[2]) tute_note(p, role, inst, t, 0, c[3]);
    }
    if (written || t % 4) continue;
    int at = GROOVES + (four ? 0xFD0 : 0x10) + (kind * 28 + inst - 40) * steps + (t - from) / 4 % steps;
    if (at < patterns_len && patterns[at]) tute_note(p, role, inst, t, 0, patterns[at]);
  }
}

static int cmp(const void *a, const void *b) {
  const Note *x = a, *y = b;
  return x->tick != y->tick ? x->tick - y->tick : x->track - y->track;
}

EMSCRIPTEN_KEEPALIVE void *inst_table(void) { return insts; }
EMSCRIPTEN_KEEPALIVE void *note_table(void) { return notes; }
EMSCRIPTEN_KEEPALIVE void set_patterns(const uint8_t *d, int n) {
  patterns_len = n > (int)sizeof patterns ? (int)sizeof patterns : n;
  memcpy(patterns, d, patterns_len);
}

// Works out every note of a clip. rec is the unpacked file, tute_inst the
// instrument each Tute plays (6 bytes). Returns the note count or -1.
EMSCRIPTEN_KEEPALIVE int play_clip(const uint8_t *file, int n, const int32_t *score, int words, const uint8_t *tute_inst) {
  if (n < REC_SIZE + 8 || memcmp(file, "MCL.", 4) || load_score(score, words)) return -1;
  const uint8_t *rec = file + 8;
  note_n = 0;
  for (int role = 0; role < 6; role++) {
    const uint8_t *tr = rec + TRACK_AT + role * TRACK_SIZE;
    int tute = be32(tr + 0x287C) != 0, empty = be32(tr + 0x2880) != 0, inst = tr[0x74], mode = 0, end = 0;
    Player p = {.seed = 1, .rng = 1, .prev_tick = -100, .tick = -100, .arp_chord = -1, .hit_chord = -1, .step = -1 << 30, .lead_chord = -1};
    if (tute) {
      int last = -3;
      inst = tute_inst[role];
      if (inst > 70) continue;
      if (role > 3 && inst >= 40 && inst < 68) {
        tute_drum(&p, role, inst, inst == 54 ? 7 : inst == usual[role - 4] ? role : 6);
        continue;
      }
      for (int i = 0; i < cue_n; i++) {
        const int32_t *c = cues + i * 5;
        if (c[0] != role || !c[2] || c[2] > 125 || c[1] - last < 3) continue;
        last = c[1];
        tute_note(&p, role, inst, last, insts[inst].sustained ? c[4] : 0, c[3]);
      }
      continue;
    }
    if (empty || inst > 70) continue;
    int ec = read_events(tr + STREAM_AT, &p.seed, &mode, &end);
    if (ec < 0) return -1;
    p.rng = p.seed;
    for (int i = 0; i < ec; i++) {
      Event *e = &evs[i];
      if (e->kind == EV_MOD && mode == 2) p.pedal = e->flags & 1;
      if (e->kind != EV_NOTE) continue;
      int dur = 0;
      if (insts[inst].sustained) {
        int j = i + 1;
        while (j < ec && !((evs[j].kind == EV_NOTE || evs[j].kind == EV_OFF) && evs[j].btn == e->btn)) j++;
        dur = (j < ec ? evs[j].t : end) - e->t;
        if (dur < 4) dur = 4;
      }
      play_note(&p, role, inst, mode, e->t, dur, e->btn, e->vel, e->flags);
    }
  }
  qsort(notes, note_n, sizeof(Note), cmp);
  return note_n;
}
