// Plays a song in the browser. The server sends it as notes (score.json). Where it has the game's sound archive, parts
// play the DS's own samples with the DS's envelopes (/sounds/). Otherwise the instruments are FluidR3 General MIDI
// recordings, fetched only for the pitches a song uses, and the drums are synthesised here.
const player = document.querySelector("[data-player]");
if (player) {
  const BANK = "https://gleitz.github.io/midi-js-soundfonts/FluidR3_GM/";
  const PITCH = ["C", "Db", "D", "Eb", "E", "F", "Gb", "G", "Ab", "A", "Bb", "B"];
  const button = player.querySelector("[data-play]");
  const bar = player.querySelector("[data-seek]");
  const clock = player.querySelector("[data-clock]");
  const status = player.querySelector("[data-status]");
  const list = player.querySelector("[data-parts]");
  const muted = new Set();
  let ctx, song, events, buses, noise, names, timer, frame, startedAt = 0, from = 0, next = 0, playing = false, loading = false;
  let live = [];

  const mmss = (s) => `${Math.floor(s / 60)}:${String(Math.floor(s % 60)).padStart(2, "0")}`;
  const position = () => (playing ? Math.min(song.seconds, Math.max(0, ctx.currentTime - startedAt)) : from);

  // Turns ticks (12 to a beat) into seconds, following the song's tempo changes.
  function timing(tempo) {
    return (tick) => {
      let seconds = 0, at = 0, bpm = tempo[0][1];
      for (const [when, value] of tempo) {
        if (when > tick) break;
        seconds += ((when - at) * 5) / bpm;
        at = when;
        bpm = value;
      }
      return seconds + ((tick - at) * 5) / bpm;
    };
  }

  async function sample(program, pitch) {
    const clamped = Math.min(108, Math.max(21, pitch));
    const name = `${PITCH[clamped % 12]}${Math.floor(clamped / 12) - 1}`;
    try {
      const res = await fetch(`${BANK}${names[program]}-mp3/${name}.mp3`);
      if (!res.ok) return null;
      return { buffer: await ctx.decodeAudioData(await res.arrayBuffer()), rate: 2 ** ((pitch - clamped) / 12) };
    } catch {
      return null; // the synth stands in
    }
  }

  // The DS sound driver updates envelopes every 5.2 ms, counting attenuation in 1/1280 dB down to -72.3 dB.
  const FRAME = (64 * 2728) / 33513982, SILENT = -92544;
  const amplitude = (level) => 10 ** (level / 25600);
  const SLOW_ATTACKS = [0, 1, 5, 14, 26, 38, 51, 63, 73, 84, 92, 100, 109, 116, 123, 127, 132, 137, 143];
  const attackRate = (a) => (a < 109 ? 255 - Math.max(1, a) : SLOW_ATTACKS[127 - a]);
  const fallRate = (r) => (r >= 127 ? 0xffff : r === 126 ? 15360 : r < 50 ? 2 * r + 1 : Math.floor(7680 / (126 - r)));
  // Volumes on the DS go by the square: half is -12 dB.
  const sustainLevel = (s) => (s <= 0 ? SILENT : Math.max(SILENT, Math.round(400 * Math.log10(s / 127)) * 128));

  // The bank's index and the samples the song's parts need.
  async function romSounds(parts) {
    const found = { programs: {}, waves: {} };
    if (!parts.some((part) => part.bank != null)) return found;
    try {
      const res = await fetch("/sounds/bank.json");
      if (!res.ok) return found;
      const bank = await res.json();
      const wanted = new Set();
      for (const part of parts) {
        for (const n of part.notes) {
          const r = bank.programs[part.bank]?.find((r) => n[2] >= r.lo && n[2] <= r.hi);
          if (r) wanted.add(r.wave);
        }
      }
      await Promise.all([...wanted].map(async (id) => {
        try {
          const file = await fetch(`/sounds/${id}.wav`);
          if (file.ok) found.waves[id] = { ...bank.waves[id], buffer: await ctx.decodeAudioData(await file.arrayBuffer()) };
        } catch {} // General MIDI stands in
      }));
      found.programs = bank.programs;
    } catch {}
    return found;
  }

  const romRegion = (rom, part, pitch) => {
    const region = rom.programs[part.bank]?.find((r) => pitch >= r.lo && pitch <= r.hi);
    return region && rom.waves[region.wave] ? { ...region, ...rom.waves[region.wave] } : null;
  };

  async function load() {
    status.textContent = "Loading the song…";
    const res = await fetch(player.dataset.player);
    if (!res.ok) throw new Error("score");
    const score = await res.json();
    const seconds = timing(score.tempo);
    status.textContent = "Loading instruments…";
    const rom = await romSounds(score.parts);
    const wanted = new Map();
    for (const part of score.parts) {
      if (part.drum) continue;
      for (const n of part.notes) if (!romRegion(rom, part, n[2])) wanted.set(`${part.program}:${n[2]}`, [part.program, n[2]]);
    }
    if (wanted.size) names = await fetch(`${BANK}names.json`).then((r) => r.json()).catch(() => []);
    const samples = new Map();
    await Promise.all([...wanted].map(async ([key, [program, pitch]]) => samples.set(key, await sample(program, pitch))));
    events = [];
    score.parts.forEach((part, p) => {
      for (const [tick, length, pitch, velocity] of part.notes) {
        const at = seconds(tick);
        events.push({ at, length: seconds(tick + length) - at, pitch, velocity: velocity / 127, part: p, sample: samples.get(`${part.program}:${pitch}`), rom: romRegion(rom, part, pitch) });
      }
    });
    events.sort((a, b) => a.at - b.at);
    song = { ...score, seconds: seconds(score.length) };
    drawParts();
    bar.max = song.seconds;
    bar.disabled = false;
    status.textContent = "";
  }

  // The game's instruments are quieter by design than the General MIDI ones, so parts using them are not turned down.
  const level = (part) => (part.bank != null ? (part.volume * song.master) ** 2 : part.volume * song.master * 0.6);

  function setUp() {
    const out = ctx.createDynamicsCompressor();
    out.connect(ctx.destination);
    buses = song.parts.map((part, p) => {
      const gain = ctx.createGain();
      gain.gain.value = muted.has(p) ? 0 : level(part);
      const pan = ctx.createStereoPanner();
      pan.pan.value = part.pan || 0;
      gain.connect(pan).connect(out);
      return gain;
    });
    noise = ctx.createBuffer(1, ctx.sampleRate, ctx.sampleRate);
    const data = noise.getChannelData(0);
    for (let i = 0; i < data.length; i++) data[i] = Math.random() * 2 - 1;
  }

  function envelope(out, when, peak, decay) {
    const gain = ctx.createGain();
    gain.gain.setValueAtTime(peak, when);
    gain.gain.exponentialRampToValueAtTime(0.001, when + decay);
    gain.connect(out);
    return gain;
  }

  function source(node, when, stop) {
    node.start(when);
    node.stop(stop);
    live.push(node);
    node.onended = () => (live = live.filter((n) => n !== node));
  }

  // General MIDI percussion, roughly: kicks and toms are falling sine waves, the rest filtered noise.
  function drum(e, when) {
    const out = buses[e.part], k = e.pitch;
    const tone = (start, end, decay, peak) => {
      const osc = ctx.createOscillator();
      osc.frequency.setValueAtTime(start, when);
      osc.frequency.exponentialRampToValueAtTime(end, when + decay);
      osc.connect(envelope(out, when, peak * e.velocity, decay));
      source(osc, when, when + decay);
    };
    const hiss = (type, hertz, decay, peak) => {
      const src = ctx.createBufferSource();
      src.buffer = noise;
      const filter = ctx.createBiquadFilter();
      filter.type = type;
      filter.frequency.value = hertz;
      src.connect(filter).connect(envelope(out, when, peak * e.velocity, decay));
      source(src, when, when + decay);
    };
    if (k === 35 || k === 36) tone(150, 45, 0.25, 1.2);
    else if (k === 38 || k === 40) { hiss("highpass", 1500, 0.18, 0.7); tone(220, 160, 0.1, 0.5); }
    else if ([41, 43, 45, 47, 48, 50].includes(k)) tone(80 + (k - 41) * 18, 50 + (k - 41) * 10, 0.3, 0.8);
    else if (k === 42 || k === 44) hiss("highpass", 7000, 0.05, 0.5);
    else if (k === 46) hiss("highpass", 7000, 0.3, 0.4);
    else if ([49, 51, 52, 53, 55, 57, 59].includes(k)) hiss("highpass", 5000, 0.9, 0.35);
    else if (k >= 60) tone(200 + (k - 60) * 25, 150 + (k - 60) * 20, 0.15, 0.5);
    else hiss("bandpass", 1800, 0.08, 0.8);
  }

  // A note on the game's sample: the envelope rises, falls to its sustain level and, once let go, falls to silence.
  // A note picked up part-way (after a seek) starts again from its attack.
  function romVoice(e, when, length) {
    const r = e.rom, drums = song.parts[e.part].drum;
    const node = ctx.createBufferSource();
    node.buffer = r.buffer;
    node.playbackRate.value = 2 ** ((e.pitch - r.root) / 12);
    if (r.loop) Object.assign(node, { loop: true, loopStart: r.loopStart, loopEnd: r.loopEnd });

    const peak = e.velocity ** 2;
    const gain = ctx.createGain();
    const points = []; // [seconds, level]
    let at = 0, level = SILENT;
    const rate = attackRate(r.a);
    if (rate > 0) {
      while (level < -128) {
        level = Math.trunc((level * rate) / 255);
        at += FRAME;
        points.push([at, level]);
      }
    } else points.push([0, 0]);
    level = 0;
    const sustain = sustainLevel(r.s);
    if (sustain < 0) points.push([at + (-sustain / fallRate(r.d)) * FRAME, sustain]);

    gain.gain.setValueAtTime(rate > 0 ? peak * amplitude(SILENT) : peak, when);
    let last = [0, SILENT], stopped = false;
    // Drum hits ring out whatever the note's length.
    const off = drums ? r.buffer.duration / node.playbackRate.value : length;
    for (const [t, l] of points) {
      if (t > off) {
        level = last[1] + ((l - last[1]) * (off - last[0])) / (t - last[0]);
        stopped = true;
        break;
      }
      gain.gain.exponentialRampToValueAtTime(peak * amplitude(l), when + t);
      last = [t, l];
    }
    if (!stopped) level = last[1];
    const end = when + off;
    const release = Math.max(0.005, ((level - SILENT) / fallRate(r.r)) * FRAME);
    gain.gain.exponentialRampToValueAtTime(Math.max(peak * amplitude(level), 1e-6), end);
    gain.gain.exponentialRampToValueAtTime(Math.max(peak * amplitude(SILENT), 1e-7), end + release);
    node.connect(gain).connect(buses[e.part]);
    source(node, when, end + release);
  }

  function voice(e, when, length) {
    if (e.rom && e.velocity > 0) return romVoice(e, when, length);
    if (song.parts[e.part].drum) return drum(e, when);
    const gain = ctx.createGain();
    const end = when + length;
    gain.gain.setValueAtTime(e.velocity * (e.sample ? 1 : 0.25), when);
    gain.gain.setValueAtTime(e.velocity * (e.sample ? 1 : 0.25), end);
    gain.gain.linearRampToValueAtTime(0, end + 0.08);
    gain.connect(buses[e.part]);
    let node;
    if (e.sample) {
      node = ctx.createBufferSource();
      node.buffer = e.sample.buffer;
      node.playbackRate.value = e.sample.rate;
    } else {
      node = ctx.createOscillator();
      node.type = "triangle";
      node.frequency.value = 440 * 2 ** ((e.pitch - 69) / 12);
    }
    node.connect(gain);
    source(node, when, end + 0.1);
  }

  // Queues the notes of the next half second.
  function schedule() {
    const now = ctx.currentTime;
    for (; next < events.length && startedAt + events[next].at < now + 0.5; next++) {
      const e = events[next];
      const when = startedAt + e.at;
      if (when + e.length > now) voice(e, Math.max(when, now), Math.min(e.length, when + e.length - now));
    }
    if (now - startedAt >= song.seconds) stop(0);
  }

  function draw() {
    const at = position();
    bar.value = at;
    clock.textContent = `${mmss(at)} / ${mmss(song.seconds)}`;
    if (playing) frame = requestAnimationFrame(draw);
  }

  function start() {
    setUp();
    playing = true;
    startedAt = ctx.currentTime + 0.05 - from;
    next = events.findIndex((e) => e.at + e.length > from);
    if (next < 0) next = events.length;
    schedule();
    timer = setInterval(schedule, 100);
    button.textContent = "Pause";
    draw();
  }

  function stop(at = position()) {
    clearInterval(timer);
    cancelAnimationFrame(frame);
    playing = false;
    from = at;
    for (const node of live) node.stop();
    live = [];
    buses.forEach((b) => b.disconnect());
    button.textContent = "Play";
    draw();
  }

  function drawParts() {
    list.replaceChildren(...song.parts.map((part, p) => {
      const chip = document.createElement("button");
      chip.type = "button";
      chip.className = "chip";
      chip.textContent = part.name;
      chip.setAttribute("aria-pressed", "true");
      chip.addEventListener("click", () => {
        muted.has(p) ? muted.delete(p) : muted.add(p);
        chip.setAttribute("aria-pressed", String(!muted.has(p)));
        if (playing) buses[p].gain.value = muted.has(p) ? 0 : level(part);
      });
      return chip;
    }));
  }

  button.addEventListener("click", async () => {
    if (loading) return;
    if (playing) return stop();
    try {
      ctx ||= new AudioContext();
      await ctx.resume(); // must happen inside the click on iOS
      if (!song) {
        loading = button.disabled = true;
        await load();
      }
      start();
    } catch {
      status.textContent = "This song couldn't be played. Try again.";
    }
    loading = button.disabled = false;
  });
  bar.addEventListener("input", () => {
    const at = +bar.value;
    if (playing) { stop(at); start(); } else { from = at; draw(); }
  });
  player.hidden = false;
}
