// The play page: the visitor's own game file, a save built around the chosen level (save.js), and EmulatorJS.
(() => {
  const EMULATOR = "https://cdn.emulatorjs.org/4.2.3/data/";
  const SAVE_DIR = "/data/saves/DeSmuME 2015";
  const root = document.querySelector("#play");
  const status = root.querySelector("[data-status]");
  const input = root.querySelector("#rom");
  const start = root.querySelector("[data-start]");
  const forget = root.querySelector("[data-forget]");
  const id = new URLSearchParams(location.search).get("id") || "";
  const api = document.documentElement.dataset.api || "";
  const say = (text) => { status.textContent = text; };
  let rom = null, level = null;

  // Each game: how to know its ROM, how to build its save, and the touches that take a freshly booted game to the
  // level. A touch is where on the screens (as fractions of both stacked), then how many frames the game takes to
  // answer. Counted in frames, so a slow device still lines up.
  const GAMES = {
    "march-of-the-minis": {
      title: "March of the Minis", full: "Mario vs. Donkey Kong 2: March of the Minis (USA)", code: "AMQE", rom: "motm",
      build: (level) => buildSave(level),
      boot: 600,
      menu: [
        [0.5, 0.75, 420], // skip the intro
        [0.49, 0.73, 90], [0.49, 0.73, 240], // Construction Zone, tapped to select and again to open
        [0.31, 0.665, 240], // Play Level
        [0.5, 0.8, 240], // Received Levels
        [0.3, 0.645, 90], [0.3, 0.645, 300], // the level, tapped to select and again to play
      ],
      how: "Construction Zone, Play Level, Received Levels, then the level",
    },
    "mini-land-mayhem": {
      title: "Mini-Land Mayhem!", full: "Mario vs. Donkey Kong: Mini-Land Mayhem! (USA)", code: "V2GE", rom: "mlm",
      build: (level) => buildMlmSave(level),
      boot: 900,
      menu: [
        [0.5, 0.767, 420], // Construction Zone
        [0.5, 0.74, 120], [0.5, 0.74, 420], // Play & Edit
        [0.45, 0.64, 120], [0.45, 0.613, 360], // the level
        [0.415, 0.87, 420], // Play
      ],
      how: "Construction Zone, Play & Edit, the level, then Play",
    },
  };
  const slug = new URLSearchParams(location.search).get("game") || "march-of-the-minis";
  const config = GAMES[slug];

  async function openLevel(emulator, cover) {
    const game = emulator.gameManager;
    const frames = async (count) => {
      const until = game.getFrameNum() + count;
      while (game.getFrameNum() < until) await new Promise(requestAnimationFrame);
    };
    const touch = async (u, v) => {
      const canvas = document.querySelector("#game canvas");
      const box = canvas.getBoundingClientRect();
      const scale = Math.min(box.width / 256, box.height / 384);
      const at = {
        clientX: box.x + (box.width - 256 * scale) / 2 + u * 256 * scale,
        clientY: box.y + (box.height - 384 * scale) / 2 + v * 384 * scale,
        bubbles: true, button: 0, buttons: 1,
      };
      canvas.dispatchEvent(new MouseEvent("mousemove", at));
      await frames(4);
      canvas.dispatchEvent(new MouseEvent("mousedown", at));
      await frames(10);
      canvas.dispatchEvent(new MouseEvent("mouseup", { ...at, buttons: 0 }));
    };

    const volume = emulator.muted ? 0 : emulator.volume;
    emulator.setVolume(0);
    game.setFastForwardRatio(0); // as fast as the device can
    game.toggleFastForward(1);
    try {
      await frames(config.boot);
      for (const [u, v, wait] of config.menu) { await touch(u, v); await frames(wait); }
    } finally {
      game.toggleFastForward(0);
      // Twice: EmulatorJS saves its settings before it notes the new mute state, and would remember it as muted.
      emulator.setVolume(volume);
      emulator.setVolume(volume);
      cover.hidden = true;
    }
  }

  // The game file is kept in IndexedDB so it only has to be chosen once.
  const store = (mode, run) => new Promise((done, fail) => {
    const open = indexedDB.open("mvdk-play", 1);
    open.onupgradeneeded = () => open.result.createObjectStore("rom");
    open.onerror = () => fail(open.error);
    open.onsuccess = () => {
      const tx = open.result.transaction("rom", mode);
      const req = run(tx.objectStore("rom"));
      tx.oncomplete = () => { open.result.close(); done(req.result); };
      tx.onerror = () => fail(tx.error);
    };
  });

  const ready = () => {
    start.disabled = !(rom && level);
    forget.hidden = !rom;
    root.querySelector("[data-rom-row]").hidden = !!rom;
    if (level) say(rom ? "Ready." : "Choose your game file to play.");
  };

  async function isTheGame(file) {
    return new TextDecoder().decode(await file.slice(12, 16).arrayBuffer()) === config.code;
  }

  input.addEventListener("change", async () => {
    const file = input.files[0];
    if (!file) return;
    if (!(await isTheGame(file))) { say(`That isn't the USA version of ${config.title}. Choose its .nds file.`); return; }
    rom = file;
    store("readwrite", (s) => s.put(file, config.rom)).catch(() => {}); // playing still works if the browser refuses to keep it
    ready();
  });

  forget.addEventListener("click", async () => {
    await store("readwrite", (s) => s.delete(config.rom)).catch(() => {});
    rom = null;
    input.value = "";
    ready();
  });

  start.addEventListener("click", () => {
    let save;
    try { save = config.build(level); } catch (e) { say(e.message); return; }
    root.querySelector("[data-setup]").hidden = true;
    root.querySelector("[data-how]").hidden = false;
    root.querySelector("[data-player]").hidden = false;
    say("Loading the emulator…");
    Object.assign(window, {
      EJS_player: "#game",
      EJS_core: "desmume2015",
      EJS_pathtodata: EMULATOR,
      EJS_gameUrl: new File([rom], `${config.rom}.nds`),
      EJS_gameName: config.rom,
      EJS_startOnLoaded: true,
      EJS_defaultOptions: { desmume_pointer_type: "touch" },
      // The save has to be written after the emulator mounts its own save storage, or it is hidden by it.
      EJS_ready: () => window.EJS_emulator.on("saveDatabaseLoaded", (FS) => {
        for (const dir of ["/data", "/data/saves", SAVE_DIR]) if (!FS.analyzePath(dir).exists) FS.mkdir(dir);
        FS.writeFile(`${SAVE_DIR}/${config.rom}.dsv`, save);
      }),
      EJS_onGameStart: () => {
        say("");
        openLevel(window.EJS_emulator, root.querySelector("[data-cover]"));
      },
    });
    const loader = document.createElement("script");
    loader.src = EMULATOR + "loader.js";
    loader.onerror = () => say("The emulator didn't load. Reload the page to try again.");
    document.body.append(loader);
  });

  (async () => {
    if (!config || !/^\d+$/.test(id)) { say("Pick a level from a game's list to play it."); return; }
    root.querySelector("[data-game-name]").textContent = config.full;
    root.querySelector("[data-menus]").textContent = config.how;
    document.querySelector("[data-lead]").textContent = `${config.title}, running in your browser.`;
    say("Loading the level…");
    const saved = await store("readonly", (s) => s.get(config.rom)).catch(() => null);
    if (saved) rom = saved;
    try {
      const res = await fetch(`${api}/api/level/data?game=${slug}&id=${id}`);
      if (!res.ok) throw new Error(res.status === 404 ? "That level is gone." : "The level didn't load. Try again later.");
      level = new Uint8Array(await res.arrayBuffer());
    } catch (e) {
      say(e.message);
      return;
    }
    ready();
  })();
})();
