// Level browser (home and game pages) and reports panel (/admin/). No dependencies; all text goes in with textContent.
const API = document.documentElement.dataset.api || "";
const GAME_NAMES = {
  "march-of-the-minis": "March of the Minis",
  "mini-land-mayhem": "Mini-Land Mayhem!",
  "minis-march-again": "Minis March Again!",
};
const toast = (html) => new M.Toast({ text: html });
const GAME_NAMES_BY_ID = { mmvdkds: "March of the Minis", playgroundds: "Mini-Land Mayhem!", mvsdk25ds: "Minis March Again!" };
const day = new Intl.DateTimeFormat("en", { dateStyle: "medium" });

function el(tag, attrs = {}, ...kids) {
  const n = document.createElement(tag);
  for (const [k, v] of Object.entries(attrs)) k === "class" ? (n.className = v) : n.setAttribute(k, v);
  n.append(...kids);
  return n;
}
const say = (box, text) => box.replaceChildren(el(box.tagName === "UL" ? "li" : "div", { class: "state col s12" }, text));

async function call(path, body) {
  const res = await fetch(API + path, body
    ? { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(body) }
    : undefined);
  if (!res.ok) throw Object.assign(new Error(res.statusText), { status: res.status });
  return res.status === 204 ? null : res.json();
}

/* A level preview is 32 characters per row from the API (24 rows, or 48 for the two DS games with tall levels): '0' empty, '1' a plain tile, '2'+ other tile kinds. */
function drawPreview(canvas, preview, host) {
  const css = getComputedStyle(host);
  const colors = { 1: css.getPropertyValue("--ink"), 2: css.getPropertyValue("--deep"), 3: css.getPropertyValue("--ink-soft") };
  const ctx = canvas.getContext("2d");
  for (let i = 0; i < preview.length; i++) {
    const kind = +preview[i];
    if (!kind) continue;
    ctx.fillStyle = colors[kind] || colors[3];
    ctx.fillRect((i % 32) * 2, Math.floor(i / 32) * 2, 2, 2);
  }
}

/* ---- levels: every [data-levels] section lists one game ---- */
document.querySelectorAll("[data-levels]").forEach((levels) => {
  const list = levels.querySelector("[data-list]");
  const more = levels.querySelector("button[data-more]");
  const sorts = levels.querySelectorAll("[data-sort]");
  const game = levels.dataset.game, PAGE = +levels.dataset.limit;
  let sort = "newest", offset = 0, ticket = 0;

  const tile = (l) => {
    const card = el("div", { class: "card" });
    if (l.preview) {
      const c = el("canvas", { width: 64, height: l.preview.length / 16, role: "img", "aria-label": `Terrain preview of ${l.name || "this level"}` });
      card.append(el("div", { class: "card-image" }, c));
      drawPreview(c, l.preview, levels);
    }
    card.append(el("div", { class: "card-content" },
      el("h3", {}, l.name || "Untitled level"),
      l.official ? el("p", {}, el("span", { class: "badge-official" }, "Nintendo course")) : el("p", {}, l.author ? "by " + l.author : "Author unknown"),
      el("p", { class: "stars" }, l.ratings ? `${l.average.toFixed(1)} from ${l.ratings} rating${l.ratings === 1 ? "" : "s"}` : "No ratings yet"),
      el("p", {}, day.format(new Date(l.created)))));
    if (game === "march-of-the-minis" || game === "mini-land-mayhem")
      card.append(el("div", { class: "card-action" }, el("a", { href: `/play/?game=${game}&id=${l.id}`, "aria-label": `Play ${l.name || "this level"}` }, "Play")));
    return el("div", { class: "col s6 m4 l3 lv" }, card);
  };

  async function load(reset) {
    const mine = ++ticket; // a slower answer for an earlier sort must not overwrite the current one
    if (reset) { offset = 0; say(list, "Loading levels..."); }
    if (more) more.hidden = true;
    try {
      const { levels: got } = await call(`/api/levels?game=${game}&sort=${sort}&limit=${PAGE}&offset=${offset}`);
      if (mine !== ticket) return;
      if (reset) list.replaceChildren();
      got.forEach((l) => list.append(tile(l)));
      offset += got.length;
      if (more) more.hidden = got.length < PAGE;
      if (!list.children.length) say(list, sort === "top" ? "No level has a rating yet." : "No levels have been shared yet.");
    } catch {
      if (mine === ticket) say(list, "The levels couldn't be loaded. Check your connection and reload the page.");
    }
  }

  sorts.forEach((b) => b.addEventListener("click", () => {
    sort = b.dataset.sort;
    sorts.forEach((o) => o.setAttribute("aria-pressed", String(o === b)));
    load(true);
  }));
  if (more) more.addEventListener("click", () => load(false));
  load(true);
});

/* ---- admin: reports ---- */
const admin = document.getElementById("admin");
if (admin) {
  const form = admin.querySelector("form");
  const out = admin.querySelector("[data-reports]");
  const dialog = admin.querySelector("dialog");
  const box = dialog;
  const status = admin.querySelector("[data-status]");
  const signOut = admin.querySelector("[data-signout]");
  let secret = sessionStorage.getItem("secret") || "";

  async function show() {
    status.textContent = "";
    try {
      const { reports } = await call("/api/reports", { secret });
      sessionStorage.setItem("secret", secret);
      form.hidden = true; signOut.hidden = false;
      if (!reports.length) return say(out, "No levels have been reported.");
      out.replaceChildren(...reports.map(item));
    } catch (e) {
      sessionStorage.removeItem("secret");
      form.hidden = false; signOut.hidden = true; out.replaceChildren();
      status.textContent = e.status === 401
        ? "That secret wasn't accepted. Check the apiSecret in config.xml."
        : "The server couldn't be reached. Check the API address and try again.";
    }
  }

  const item = (r) => {
    const gone = !r.exists;
    const btn = el("button", { class: "btn", type: "button" }, gone ? "Clear reports" : "Remove level");
    btn.addEventListener("click", () => confirmRemove(r));
    return el("li", { class: "rp collection-item" },
      el("h3", {}, gone ? "Level already removed" : r.name || "Untitled level"),
      el("p", {}, GAME_NAMES[r.game] + (r.author ? ", by " + r.author : "")),
      el("p", {}, `${r.reports} report${r.reports === 1 ? "" : "s"} from ${r.reporters} player${r.reporters === 1 ? "" : "s"}, last ${day.format(new Date(r.last))}`),
      btn);
  };

  function confirmRemove(r) {
    const gone = !r.exists;
    const plural = r.reports === 1 ? "" : "s";
    box.querySelector("[data-title]").textContent = gone ? "Clear these reports?" : `Remove “${r.name || "Untitled level"}”?`;
    box.querySelector("[data-body]").textContent = gone
      ? `The level is already gone. This deletes its ${r.reports} leftover report${plural}.`
      : `This deletes the level from ${GAME_NAMES[r.game]}, along with its ratings and ${r.reports} report${plural}. The author's other levels stay. This can't be undone.`;
    const ok = box.querySelector("[data-ok]");
    ok.textContent = gone ? "Clear reports" : "Remove level";
    ok.onclick = async () => {
      ok.disabled = true;
      try {
        await call("/api/level/remove", { secret, game: r.game, level: r.level_id });
        dialog.close();
        toast("Level removed.");
        show();
      } catch {
        box.querySelector("[data-body]").textContent = "The level wasn't removed because the request failed. Try again.";
      }
      ok.disabled = false;
    };
    dialog.showModal();
  }

    dialog.querySelector("[data-cancel]").addEventListener("click", () => dialog.close());
  form.addEventListener("submit", (ev) => { ev.preventDefault(); secret = form.elements.secret.value; form.reset(); show(); });
  signOut.addEventListener("click", () => { sessionStorage.removeItem("secret"); secret = ""; location.reload(); });
  if (secret) show();
}

/* ---- act: the signed link from a report message removes the level or dismisses its reports ---- */
const act = document.getElementById("act");
if (act) {
  const q = new URLSearchParams(location.hash.slice(1));
  const [action, game, level, name, token] = ["a", "g", "l", "n", "t"].map((k) => q.get(k) || "");
  const go = act.querySelector("[data-go]");
  const status = act.querySelector("[data-status]");
  const remove = action === "remove";
  if (["remove", "dismiss"].includes(action) && game && /^\d+$/.test(level) && token) {
    const label = name || "this level";
    document.querySelector("[data-title]").textContent = remove ? `Remove “${label}”?` : `Dismiss the report on “${label}”?`;
    document.querySelector("[data-lead]").textContent = GAME_NAMES_BY_ID[game] || "";
    act.querySelector("[data-body]").textContent = remove
      ? "This deletes the level, its ratings and its reports. It can't be undone."
      : "This clears the reports on the level and keeps the level.";
    go.textContent = remove ? "Remove level" : "Dismiss report";
    go.hidden = false;
    go.addEventListener("click", async () => {
      go.disabled = true;
      try {
        await call("/api/level/act", { action, game, level: +level, token });
        go.hidden = true;
        status.textContent = remove ? "The level was removed." : "The reports were dismissed.";
      } catch (e) {
        status.textContent = e.status === 401 ? "This link isn't valid." : "That didn't work. Try again.";
        go.disabled = false;
      }
    });
  }
}
