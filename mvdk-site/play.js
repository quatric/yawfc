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

  async function isMarchOfTheMinis(file) {
    return new TextDecoder().decode(await file.slice(12, 16).arrayBuffer()) === "AMQE";
  }

  input.addEventListener("change", async () => {
    const file = input.files[0];
    if (!file) return;
    if (!(await isMarchOfTheMinis(file))) { say("That isn't the USA version of March of the Minis. Choose its .nds file."); return; }
    rom = file;
    store("readwrite", (s) => s.put(file, "motm")).catch(() => {}); // playing still works if the browser refuses to keep it
    ready();
  });

  forget.addEventListener("click", async () => {
    await store("readwrite", (s) => s.delete("motm")).catch(() => {});
    rom = null;
    input.value = "";
    ready();
  });

  start.addEventListener("click", () => {
    let save;
    try { save = buildSave(level); } catch (e) { say(e.message); return; }
    root.querySelector("[data-setup]").hidden = true;
    root.querySelector("[data-how]").hidden = false;
    root.querySelector("[data-player]").hidden = false;
    say("Loading the emulator…");
    Object.assign(window, {
      EJS_player: "#game",
      EJS_core: "desmume2015",
      EJS_pathtodata: EMULATOR,
      EJS_gameUrl: new File([rom], "motm.nds"),
      EJS_gameName: "motm",
      EJS_startOnLoaded: true,
      EJS_defaultOptions: { desmume_pointer_type: "touch" },
      // The save has to be written after the emulator mounts its own save storage, or it is hidden by it.
      EJS_ready: () => window.EJS_emulator.on("saveDatabaseLoaded", (FS) => {
        for (const dir of ["/data", "/data/saves", SAVE_DIR]) if (!FS.analyzePath(dir).exists) FS.mkdir(dir);
        FS.writeFile(`${SAVE_DIR}/motm.dsv`, save);
      }),
      EJS_onGameStart: () => say(""),
    });
    const loader = document.createElement("script");
    loader.src = EMULATOR + "loader.js";
    loader.onerror = () => say("The emulator didn't load. Reload the page to try again.");
    document.body.append(loader);
  });

  (async () => {
    if (!/^\d+$/.test(id)) { say("Pick a level from the March of the Minis list to play it."); return; }
    say("Loading the level…");
    const saved = await store("readonly", (s) => s.get("motm")).catch(() => null);
    if (saved) rom = saved;
    try {
      const res = await fetch(`${api}/api/level/data?game=march-of-the-minis&id=${id}`);
      if (!res.ok) throw new Error(res.status === 404 ? "That level is gone." : "The level didn't load. Try again later.");
      level = new Uint8Array(await res.arrayBuffer());
    } catch (e) {
      say(e.message);
      return;
    }
    ready();
  })();
})();
