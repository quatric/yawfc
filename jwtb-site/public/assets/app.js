// Song list filter (/songs/) and the moderation link page (/act/). The lists are already in the HTML; this only
// filters and re-orders them. All text goes in with textContent.
const API = document.documentElement.dataset.api || "";

const box = document.querySelector("[data-songs]");
if (box) {
  const rows = [...box.children];
  const q = document.querySelector("[data-search]");
  const empty = document.querySelector("[data-empty]");
  let sort = "az", who = "all";
  const num = (r, k) => +r.dataset[k] || 0;
  const order = {
    az: (a, b) => a.dataset.name.localeCompare(b.dataset.name),
    newest: (a, b) => num(b, "created") - num(a, "created") || num(b, "id") - num(a, "id"),
    top: (a, b) => num(b, "rating") - num(a, "rating") || num(b, "votes") - num(a, "votes"),
  };
  const draw = () => {
    const t = q.value.trim().toLowerCase();
    let shown = 0;
    rows.sort(order[sort]).forEach((r) => {
      const ok = (who === "all" || r.dataset.who === who) && (!t || (r.dataset.name + " " + r.dataset.creator).toLowerCase().includes(t));
      r.hidden = !ok;
      shown += ok;
    });
    box.replaceChildren(...rows);
    empty.hidden = shown > 0;
  };
  q.addEventListener("input", draw);
  for (const [attr, set] of [["data-sort", (v) => (sort = v)], ["data-who", (v) => (who = v)]]) {
    const chips = document.querySelectorAll(`[${attr}]`);
    chips.forEach((c) => c.addEventListener("click", () => {
      chips.forEach((o) => o.setAttribute("aria-pressed", String(o === c)));
      set(c.getAttribute(attr));
      draw();
    }));
  }
  draw();
}

/* act: the signed link from the Discord message removes an uploaded song */
const act = document.getElementById("act");
if (act) {
  const p = new URLSearchParams(location.hash.slice(1));
  const [action, game, song, name, token] = ["a", "g", "l", "n", "t"].map((k) => p.get(k) || "");
  const go = act.querySelector("[data-go]");
  const status = act.querySelector("[data-status]");
  if (action === "remove" && game && /^\d+$/.test(song) && token) {
    document.querySelector("[data-title]").textContent = `Remove “${name || "this song"}”?`;
    act.querySelector("[data-body]").textContent = "This deletes the song and its ratings from the server. It can't be undone.";
    go.hidden = false;
    go.addEventListener("click", async () => {
      go.disabled = true;
      try {
        const res = await fetch(API + "/api/level/act", {
          method: "POST", headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ action, game, level: +song, token }),
        });
        if (!res.ok) throw Object.assign(new Error(res.statusText), { status: res.status });
        go.hidden = true;
        status.textContent = "The song was removed.";
      } catch (e) {
        status.textContent = e.status === 401 ? "This link isn't valid." : "That didn't work. Try again.";
        go.disabled = false;
      }
    });
  }
}
