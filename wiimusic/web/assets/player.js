'use strict';
// Plays a clip: the WebAssembly engine turns the recorded moves into notes, and Web Audio plays them with the game's
// own instruments.
(async () => {
  const $ = id => document.getElementById(id), box = $('player');
  if (!box) return;
  const song = JSON.parse($('song-data').textContent), status = $('status');
  const fail = text => { status.textContent = text; };
  const get = async url => {
    const r = await fetch(url);
    if (!r.ok) throw new Error(url + ': ' + r.status);
    return new Uint8Array(await r.arrayBuffer());
  };

  let notes, instruments;
  const api = {};
  try {
    const [wasm, catalog, clip, score, patterns] = await Promise.all([get(song.engine), fetch('/data/catalog.json?v=' + song.version).then(r => r.json()),
      get(box.dataset.base + 'clip.yaz'), get(`/data/songs/${song.song}.bin?v=${song.version}`), get('/data/patterns.bin?v=' + song.version)]);
    const { instance } = await WebAssembly.instantiate(wasm, { env: { emscripten_notify_memory_growth() {} } });
    const x = instance.exports;
    x._initialize();
    Object.assign(api, x);
    const put = b => { const p = x.malloc(b.length); new Uint8Array(x.memory.buffer).set(b, p); return p; };
    api.put = put;
    const table = x.inst_table() / 4;
    for (const i of catalog.instruments) {
      new Float32Array(x.memory.buffer).set(i.curve, table + i.id * 24);
      new Int32Array(x.memory.buffer).set([i.hi, i.lo, ...i.shift, i.poly, i.pattern, i.sustained], table + i.id * 24 + 6);
    }
    x.set_patterns(put(patterns), patterns.length);
    const room = 0x10000, file = x.malloc(room), size = x.yaz_decode(put(clip), clip.length, file, room);
    const count = x.play_clip(file, size, put(score), score.length >> 2, put(Uint8Array.from(song.tutes)));
    if (count < 0) throw new Error('unreadable clip');
    const a = new Int32Array(x.memory.buffer, x.note_table(), count * 8);
    notes = Array.from({ length: count }, (_, i) => {
      const [role, tick, dur, key, vel, art, sound, hand] = a.subarray(i * 8, i * 8 + 8);
      return { role, tick, dur, key, vel, art, sound, hand };
    });
    instruments = Object.fromEntries(await Promise.all([...new Set(song.parts.map(p => p.instrument))].map(async id => [id, await loadInstrument(id)])));
  } catch (e) {
    console.error(e);
    return fail("This song couldn't be loaded. Reload the page to try again.");
  }

  async function loadInstrument(id) {
    const b = await get(`/data/instruments/${id}.bin`), head = new DataView(b.buffer).getUint32(0, true);
    const info = JSON.parse(new TextDecoder().decode(b.subarray(4, 4 + head)));
    for (const w of info.waves) {
      const src = api.put(b.subarray(4 + head + w.at, 4 + head + w.at + w.size)), out = api.malloc(w.count * 2);
      const coef = api.put(new Uint8Array(Int16Array.from(w.coef).buffer));
      api.adpcm_decode(src, coef, w.count, out);
      w.pcm = Float32Array.from(new Int16Array(api.memory.buffer, out, w.count), v => v / 32768);
      for (const p of [src, out, coef]) api.free(p);
    }
    return info;
  }

  const parts = new Map(song.parts.map(p => [p.role, { ...p, mute: false, solo: false, notes: notes.filter(n => n.role === p.role) }]));
  const perTick = 60 / song.bpm / 48, total = Math.max(song.length, ...notes.map(n => n.tick + n.dur)) * perTick + 1.5;
  const audible = p => !p.mute && (p.solo || ![...parts.values()].some(q => q.solo));

  // ---- sound ----
  let ctx, master, playing = false, startedAt = 0, position = 0, next = 0, timer = 0;
  const live = new Set(), held = new Map();

  function openAudio() {
    if (ctx) return;
    ctx = new (window.AudioContext || window.webkitAudioContext)();
    master = ctx.createGain();
    const limit = ctx.createDynamicsCompressor();
    limit.threshold.value = -8; limit.ratio.value = 6; limit.attack.value = .004; limit.release.value = .18;
    master.connect(limit).connect(ctx.destination);
    setVolume();
    for (const p of parts.values()) {
      p.out = ctx.createGain();
      p.out.gain.value = audible(p) ? 1 : 0;
      p.out.connect(master);
    }
    for (const i of Object.values(instruments)) for (const w of i.waves) {
      w.buffer = ctx.createBuffer(1, w.count, w.rate);
      w.buffer.copyToChannel(w.pcm, 0);
    }
  }
  const setVolume = () => { if (master) master.gain.value = ($('volume').value / 100) ** 2 * 1.5; };

  // The console's envelopes work in tenths of a decibel each millisecond.
  const quick = [143, 137, 132, 127, 123, 120, 109, 100, 92, 84, 73, 63, 51, 38, 26, 14, 5, 1, 0];
  const attackSeconds = a => { const f = ((a < 109 ? 255 - a : quick[a - 109]) / 256) ** .2; return f <= 0 ? 0 : Math.log(1 / 90) / Math.log(f) / 1000; };
  const fallRate = r => r === 127 ? 65535 : r === 126 ? 24 : r < 50 ? (2 * r + 1) / 640 : 12 / (126 - r);
  const level = db => Math.max(1e-4, 10 ** (db / 20));

  function strike(n, when) {
    const p = parts.get(n.role), inst = instruments[p.instrument], drum = n.sound >= 0;
    const vowels = Math.max(...inst.regions.map(r => r.sound)) + 1, sound = drum ? n.sound : vowels > 1 ? n.art % vowels : 0;
    const regions = drum ? inst.regions.filter(r => r.sound === sound) :
      inst.regions.filter(r => r.sound === sound && n.key >= r.lo && n.key <= r.hi && n.vel >= r.vlo && n.vel <= r.vhi).slice(0, 1);
    // A string rings until the same hand plays it again, and so does any note struck twice.
    if (!drum) {
      const strings = p.instrument >= 13 && p.instrument <= 24;
      for (const [k, v] of held) if (v.role === n.role && v.end > when && (v.key === n.key || strings && v.tick !== n.tick && v.hand === n.hand)) { v.stop(when); held.delete(k); }
    }
    for (const r of regions) {
      const w = inst.waves[r.wave], src = ctx.createBufferSource(), env = ctx.createGain(), pan = ctx.createStereoPanner?.();
      const at = when + (r.delay || 0) * perTick;
      src.buffer = w.buffer;
      if (w.loop) { src.loop = true; src.loopStart = w.start / w.rate; src.loopEnd = w.count / w.rate; }
      const key = drum ? r.play : n.key;
      src.playbackRate.value = 2 ** ((key - r.key) / 12) * r.tune;
      if (inst.vibrato && n.dur * perTick > inst.vibrato[2]) {
        const [depth, hz, wait, type] = inst.vibrato, lfo = ctx.createOscillator(), amount = ctx.createGain();
        lfo.frequency.value = hz; amount.gain.value = type ? depth * .25 : depth * 100;
        lfo.connect(amount).connect(type ? env.gain : src.detune);
        lfo.start(at + wait); src.addEventListener('ended', () => lfo.stop());
      }
      const peak = (n.vel / 127) ** 2 * (r.vol / 127) ** 2 * .7, [a, d, s, rel] = r.adsr;
      const attack = Math.min(attackSeconds(a), 1.5), sustainDb = s ? Math.max(-90, 40 * Math.log10(s / 127)) : -90;
      const decay = -sustainDb / (fallRate(d) * 100), g = env.gain;
      g.setValueAtTime(attack > .002 ? 1e-4 : peak, at);
      if (attack > .002) g.linearRampToValueAtTime(peak, at + attack);
      if (sustainDb < 0) g.exponentialRampToValueAtTime(Math.max(1e-5, peak * level(sustainDb)), at + attack + Math.max(decay, .005));
      const natural = w.loop ? Math.min(attack + (sustainDb <= -60 ? decay : 12), 12) : w.count / w.rate / src.playbackRate.value;
      const length = n.dur ? n.dur * perTick : natural, fade = Math.min(Math.max(90 / (fallRate(rel) * 100), .02), 2.5);
      if (pan) { pan.pan.value = Math.max(-1, Math.min(1, (r.pan - 64) / 64 + [0, -.25, .25, 0, 0, .3][n.role])); src.connect(env).connect(pan).connect(p.out); } else src.connect(env).connect(p.out);
      src.start(at);
      const note = { role: n.role, key: n.key, tick: n.tick, hand: n.hand, end: at + length, src,
        stop(t) {
          if (g.cancelAndHoldAtTime) g.cancelAndHoldAtTime(t); else g.cancelScheduledValues(t);
          g.setTargetAtTime(0, t, fade / 5);
          try { src.stop(t + fade); } catch { /* already over */ }
        } };
      if (n.dur) note.stop(at + length); else src.stop(at + natural);
      live.add(src); src.addEventListener('ended', () => live.delete(src));
      if (!drum) held.set(src, note);
    }
  }

  const now = () => playing ? Math.min(total, ctx.currentTime - startedAt) : position;
  function schedule() {
    const until = ctx.currentTime - startedAt + .35;
    while (next < notes.length && notes[next].tick * perTick < until) strike(notes[next], Math.max(ctx.currentTime, startedAt + notes[next++].tick * perTick));
    for (const [k, v] of held) if (v.end < ctx.currentTime) held.delete(k);
    if (now() >= total) { pause(); position = 0; draw(); }
  }
  async function play() {
    openAudio();
    await ctx.resume();
    if (position >= total) position = 0;
    startedAt = ctx.currentTime + .06 - position;
    next = notes.findIndex(n => n.tick * perTick >= position);
    if (next < 0) next = notes.length;
    playing = true;
    schedule();
    timer = setInterval(schedule, 90);
    face();
    requestAnimationFrame(frame);
  }
  function pause() {
    position = now(); playing = false;
    clearInterval(timer);
    for (const s of live) try { s.stop(); } catch { /* not started */ }
    live.clear(); held.clear();
    face();
  }
  function seek(t) {
    const was = playing;
    if (was) pause();
    position = Math.max(0, Math.min(total, t));
    if (was) play(); else draw();
  }

  // ---- screen ----
  const button = $('play'), slider = $('seek'), clock = $('clock');
  const time = s => `${Math.floor(s / 60)}:${String(Math.floor(s % 60)).padStart(2, '0')}`;
  function face() { button.classList.toggle('on', playing); button.setAttribute('aria-label', playing ? 'Pause' : 'Play'); }
  const rows = [...box.querySelectorAll('.part')].map(el => ({ el, part: parts.get(+el.dataset.role), canvas: el.querySelector('canvas') }));

  let ink = '';
  // Each part's notes, drawn once; the playhead moves over the picture.
  function paint(row) {
    const { canvas, part } = row, dpr = devicePixelRatio || 1, w = canvas.clientWidth, h = canvas.clientHeight;
    if (!w) return;
    ink = getComputedStyle(row.el).color;
    const color = getComputedStyle(row.el).getPropertyValue('--c').trim();
    const pic = row.pic = document.createElement('canvas');
    pic.width = canvas.width = w * dpr; pic.height = canvas.height = h * dpr;
    const g = pic.getContext('2d');
    g.scale(dpr, dpr); g.fillStyle = color;
    const y = n => n.sound >= 0 ? n.sound : n.key, ys = part.notes.map(y), lo = Math.min(...ys), hi = Math.max(...ys, lo + 6);
    for (const n of part.notes) {
      const x = n.tick * perTick / total * w, len = n.dur ? Math.max(2, n.dur * perTick / total * w - .5) : n.sound >= 0 ? 2.5 : 5;
      g.globalAlpha = .45 + .55 * n.vel / 127;
      g.beginPath();
      g.roundRect(x, 4 + (h - 12) * (1 - (y(n) - lo) / (hi - lo)), len, 4, 2);
      g.fill();
    }
  }
  function draw() {
    const t = now();
    slider.value = t / total * 1000;
    slider.setAttribute('aria-valuetext', time(t));
    clock.textContent = time(t) + ' / ' + time(total);
    for (const { canvas, pic } of rows) {
      if (!pic) continue;
      const g = canvas.getContext('2d'), x = t / total * canvas.width;
      g.clearRect(0, 0, canvas.width, canvas.height);
      g.globalAlpha = .6; g.drawImage(pic, 0, 0);
      g.globalAlpha = 1;
      if (x >= 1) g.drawImage(pic, 0, 0, x, pic.height, 0, 0, x, pic.height);
      g.fillStyle = ink;
      g.fillRect(x, 0, 2 * (devicePixelRatio || 1), canvas.height);
    }
  }
  function frame() { draw(); if (playing) requestAnimationFrame(frame); }
  const mix = () => {
    for (const { el, part } of rows) {
      const on = audible(part);
      el.classList.toggle('off', !on);
      el.querySelector('[data-mute]').setAttribute('aria-pressed', part.mute);
      el.querySelector('[data-solo]').setAttribute('aria-pressed', part.solo);
      if (part.out) part.out.gain.setTargetAtTime(on ? 1 : 0, ctx.currentTime, .015);
    }
    $('midi').disabled = !rows.some(r => audible(r.part));
  };
  for (const { el, part, canvas } of rows) {
    el.querySelector('[data-mute]').addEventListener('click', () => { part.mute = !part.mute; mix(); });
    el.querySelector('[data-solo]').addEventListener('click', () => { part.solo = !part.solo; if (part.solo) part.mute = false; mix(); });
    canvas.addEventListener('click', e => seek(e.offsetX / canvas.clientWidth * total));
  }
  button.addEventListener('click', () => playing ? pause() : play());
  slider.addEventListener('input', () => seek(slider.value / 1000 * total));
  $('volume').addEventListener('input', setVolume);
  addEventListener('keydown', e => {
    if (e.code !== 'Space' || e.target.closest('input, button, a, summary, select')) return;
    e.preventDefault(); playing ? pause() : play();
  });
  const repaint = () => { rows.forEach(paint); draw(); };
  new ResizeObserver(repaint).observe(box);
  addEventListener('themechange', repaint);

  // ---- MIDI ----
  const gm = [0, 12, 11, 114, 15, 14, 6, 47, 81, 10, 123, 123, 85, 25, 27, 33, 32, 24, 105, 104, 106, 46, 84, 38, 16, 40, 42, 56, 65, 73, 71, 58, 21, 22, 109, 74, 80, 80, 53, 52];
  const kit = [36, 38, 42, 46, 45, 48, 50, 49, 51, 55];
  const hand = { 45: 63, 46: 70, 47: 54, 48: 78, 49: 56, 50: 39, 51: 53, 52: 85, 53: 73, 54: 65, 55: 64, 56: 41, 58: 38, 59: 36, 61: 63, 65: 71 };
  const drumKey = (inst, sound) => hand[inst] ?? kit[sound] ?? 38;
  function midi() {
    const varlen = n => { const o = [n & 127]; while (n >>= 7) o.unshift(n & 127 | 128); return o; };
    const u32 = n => [n >>> 24, n >> 16 & 255, n >> 8 & 255, n & 255], text = (type, s) => { const b = [...new TextEncoder().encode(s)]; return [255, type, ...varlen(b.length), ...b]; };
    const chunk = events => {
      events.sort((a, b) => a[0] - b[0] || a[1] - b[1]);
      const out = []; let last = 0;
      for (const [t, , bytes] of events) { out.push(...varlen(t - last), ...bytes); last = t; }
      out.push(0, 255, 47, 0);
      return [77, 84, 114, 107, ...u32(out.length), ...out];
    };
    const us = Math.round(6e7 / song.bpm);
    const tracks = [chunk([[0, 0, text(3, `${song.title} by ${song.band}`)], [0, 0, [255, 81, 3, us >> 16 & 255, us >> 8 & 255, us & 255]], [0, 0, [255, 88, 4, song.beatsPerBar, 2, 24, 8]]])];
    for (const p of parts.values()) {
      if (!audible(p)) continue;
      const drum = p.instrument >= 40, ch = drum ? 9 : p.role, ev = [[0, 0, text(3, `${p.player}: ${p.name}`)]];
      if (!drum) ev.push([0, 0, [192 | ch, gm[p.instrument]]]);
      const open = new Map();
      for (const n of p.notes) {
        const key = drum ? drumKey(p.instrument, n.sound) : n.key;
        if (open.has(key) && open.get(key)[0] > n.tick) open.get(key)[0] = n.tick;
        const off = [n.tick + (n.dur || (drum ? 12 : 36)), 1, [128 | ch, key, 0]];
        open.set(key, off);
        if (n.vel) ev.push([n.tick, 2, [144 | ch, key, n.vel]], off);
      }
      tracks.push(chunk(ev));
    }
    return new Uint8Array([77, 84, 104, 100, 0, 0, 0, 6, 0, 1, 0, tracks.length, 0, 48, ...tracks.flat()]);
  }
  $('midi').addEventListener('click', () => {
    const a = document.createElement('a');
    a.href = URL.createObjectURL(new Blob([midi()], { type: 'audio/midi' }));
    a.download = `${song.title} - ${song.band}.mid`.replace(/[\\/:*?"<>|]/g, '');
    a.click();
    setTimeout(() => URL.revokeObjectURL(a.href), 5000);
  });

  button.disabled = slider.disabled = $('midi').disabled = false;
  status.textContent = '';
  rows.forEach(paint);
  draw();
  window.wiimusic = { midi, notes, strike, parts, openAudio, seek }; // for the tests
})();
