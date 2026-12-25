const $ = (s) => document.querySelector(s),
  all = (s) => [...document.querySelectorAll(s)];
const system = matchMedia("(prefers-color-scheme:dark)"),
  theme = $(".theme select");
const read = (k) => {
  try {
    return localStorage.getItem(k);
  } catch {
    return null;
  }
};
function save(k, v) {
  try {
    localStorage.setItem(k, v);
  } catch {}
}
theme.value = read("theme") || "system";
function update() {
  document.documentElement.dataset.theme =
    theme.value === "system"
      ? system.matches
        ? "dark"
        : "light"
      : theme.value;
}
theme.onchange = () => {
  save("theme", theme.value);
  update();
};
system.onchange = update;
update();
function menu(show) {
  document.body.classList.toggle("open", show);
  $("#menu").setAttribute("aria-expanded", String(show));
  $("main").inert = show;
  if (show) $("#side a").focus();
}
$("#menu").onclick = () => menu(!document.body.classList.contains("open"));
$("#shade").onclick = () => menu(false);
matchMedia("(max-width:850px)").addEventListener("change", () => menu(false));
for (const el of all("#side details")) {
  const key = "group-" + el.dataset.group;
  if (!el.querySelector("[aria-current]") && read(key))
    el.open = read(key) === "true";
  el.querySelector("summary").addEventListener("click", () =>
    save(key, String(!el.open)),
  );
}
const current = $("[aria-current]");
if (current && current.offsetTop > innerHeight - 120)
  $("#side").scrollTop = current.offsetTop - 150;
$("#side input").oninput = (e) => {
  for (const el of all("#side input ~ a"))
    el.hidden = !el.textContent
      .toLowerCase()
      .includes(e.target.value.toLowerCase());
};
for (const el of all("[data-copy],#copylink"))
  el.onclick = async () => {
    const html = el.innerHTML;
    try {
      await navigator.clipboard.writeText(el.dataset.copy || location.href);
      el.textContent = "Copied";
    } catch {
      prompt("Copy text", el.dataset.copy || location.href);
    }
    setTimeout(() => {
      el.innerHTML = html;
    }, 1200);
  };
for (const t of all(".tabs")) {
  const buttons = [...t.querySelectorAll(":scope > div:first-child button")];
  buttons.forEach((btn, i) => {
    btn.onclick = () =>
      buttons.forEach((b, j) => {
        b.setAttribute("aria-pressed", String(i === j));
        t.children[j + 1].hidden = j !== i;
      });
  });
  buttons[0].click();
}
function outline() {
  const a = all("#outline>a"),
    active =
      a
        .filter(
          (el) =>
            document.getElementById(el.hash.slice(1)).getBoundingClientRect()
              .top < 150,
        )
        .at(-1) || a[0];
  for (const el of a) el.classList.toggle("active", el === active);
}
addEventListener("scroll", outline, { passive: true });
outline();
const dialog = $("dialog"),
  input = $("dialog input"),
  results = $("#results");
let index,
  recents = JSON.parse(read("recent") || "[]");
function highlight(el, s, q) {
  const pos = s.toLowerCase().indexOf(q);
  if (!q || pos < 0) {
    el.textContent = s;
    return;
  }
  const mark = document.createElement("mark");
  mark.textContent = s.slice(pos, pos + q.length);
  el.append(s.slice(0, pos), mark, s.slice(pos + q.length));
}
function search() {
  if (!index) return;
  const q = input.value.trim().toLowerCase(),
    terms = q.split(/\s+/);
  results.replaceChildren();
  const matches = q
    ? index
        .map((p) => {
          const title = p.title.toLowerCase(),
            summary = p.desc.toLowerCase(),
            body = p.body.toLowerCase();
          const score =
            title === q
              ? 1000
              : terms.every((t) =>
                    (title + " " + summary + " " + body).includes(t),
                  )
                ? terms.reduce(
                    (n, t) =>
                      n +
                      (title.includes(t) ? 20 : summary.includes(t) ? 8 : 1),
                    0,
                  ) +
                  (body.includes(q) ? 4 : 0) +
                  (q === "memory" && p.path.includes("operations/settings")
                    ? 15
                    : 0) +
                  (q === "semantic cache" && p.path.includes("llm-gateway")
                    ? 80
                    : 0)
                : 0;
          return { p, score };
        })
        .filter((v) => v.score)
        .sort((a, b) => b.score - a.score)
        .map((v) => v.p)
    : recents.length
      ? recents.map((url) => index.find((p) => p.path === url)).filter(Boolean)
      : index.slice(0, 6);
  if (!matches.length)
    results.textContent = "No results. Try a command name or a shorter phrase.";
  if (!q && recents.length) results.textContent = "Recently opened";
  for (const p of matches.slice(0, 40)) {
    const a = document.createElement("a"),
      small = document.createElement("small");
    a.href = p.path;
    highlight(a, p.group + " / " + p.title, q);
    const pos = p.body.toLowerCase().indexOf(q);
    highlight(
      small,
      pos > 0 && !p.desc.toLowerCase().includes(q)
        ? "…" + p.body.slice(Math.max(0, pos - 42), pos + 92)
        : p.desc,
      q,
    );
    a.append(small);
    a.onclick = () =>
      save(
        "recent",
        JSON.stringify(
          [p.path, ...recents.filter((r) => r !== p.path)].slice(0, 6),
        ),
      );
    results.append(a);
  }
}
async function openSearch() {
  dialog.showModal();
  input.value = "";
  input.focus();
  results.textContent = "Loading…";
  try {
    index ??= await fetch("/relay/search.json").then((r) => r.json());
    search();
  } catch {
    results.textContent = "Could not load search. Close and retry.";
  }
}
$("#search").onclick = openSearch;
$("#dismiss").onclick = () => dialog.close();
input.oninput = search;
function navigate(e, items) {
  if (!items.length) return;
  const i = items.indexOf(document.activeElement);
  if (e.key === "Enter" && i === -1) {
    e.preventDefault();
    items[0].click();
  }
  if (["ArrowDown", "ArrowUp"].includes(e.key)) {
    e.preventDefault();
    items[
      i < 0
        ? e.key === "ArrowDown"
          ? 0
          : items.length - 1
        : (i + (e.key === "ArrowDown" ? 1 : -1) + items.length) % items.length
    ].focus();
  }
}
document.addEventListener("keydown", (e) => {
  if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === "k") {
    e.preventDefault();
    openSearch();
  }
  if (dialog.open) navigate(e, all("#results a"));
  else if (e.key === "Escape" && document.body.classList.contains("open")) {
    menu(false);
    $("#menu").focus();
  } else if (
    $("#filters") &&
    e.target.matches("#filters input,tr[data-filter] a")
  )
    navigate(e, all("tr[data-filter]:not([hidden]) a"));
});
if ($("#filters")) {
  const fields = all("#filters>*"),
    params = new URLSearchParams(location.search),
    names = ["q", "category", "type", "access", "role"];
  function filter() {
    const [query, ...values] = fields.map((el) => el.value);
    let count = 0;
    for (const row of all("tr[data-filter]")) {
      row.hidden =
        !row.textContent.toLowerCase().includes(query.toLowerCase()) ||
        row.dataset.filter
          .split("|")
          .some((v, i) => values[i] && !v.split(",").includes(values[i]));
      if (!row.hidden) count++;
    }
    $("#count").textContent = count
      ? count + " matching command" + (count === 1 ? "" : "s")
      : "No matches. Clear a filter or try a different term.";
    history.replaceState(
      null,
      "",
      location.pathname + (params.size ? "?" + params : ""),
    );
  }
  fields.forEach((el, i) => {
    const key = names[i];
    el.value = params.get(key) || "";
    el.oninput = () => {
      if (el.value) params.set(key, el.value);
      else params.delete(key);
      filter();
    };
  });
  filter();
}
