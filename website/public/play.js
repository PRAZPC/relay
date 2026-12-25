import { $, lab, options, escapeText as esc, bytes } from "./common.js";
const commands = JSON.parse($("#inventory").textContent);
const examples = [
  [
    "Hello Relay",
    "Check connectivity, store a name and read it back.",
    "PING;SET name Prazwal;GET name",
    "PONG · OK · Prazwal",
  ],
  [
    "User profile",
    "Group profile fields and request only the name.",
    "HSET profile name Ada role admin;HGET profile name",
    "2 · Ada",
  ],
  [
    "Shopping cart",
    "Append two items and read the full cart.",
    "RPUSH cart tea rice;LRANGE cart 0 -1",
    "2 · tea, rice",
  ],
  [
    "Task queue",
    "Append work and claim the oldest task.",
    "RPUSH jobs build test;LPOP jobs",
    "2 · build",
  ],
  [
    "Unique visitors",
    "Count two distinct IDs across three visits.",
    "SADD seen a b a;SCARD seen",
    "2 · 2",
  ],
  [
    "Leaderboard",
    "Rank players from the lowest score.",
    "ZADD board 8 Ada 5 Bob;ZRANGE board 0 -1 WITHSCORES",
    "2 · Bob, 5, Ada, 8",
  ],
  [
    "Expiring OTP",
    "Expire a sample code after ten seconds. Inspect TTL as it counts down.",
    "SET otp demo EX 10;PTTL otp",
    "OK · up to 10000 ms",
  ],
  [
    "Rate-limiting counter",
    "Start a window and increment again without extending it.",
    "INCR hits;EXPIRE hits 60;INCR hits",
    "1 · 1 · 2",
  ],
  [
    "Transactions",
    "Queue two changes and commit both.",
    "MULTI;SET stock 5;DECR stock;EXEC",
    "OK · QUEUED · QUEUED · OK, 4",
  ],
  [
    "Optimistic concurrency",
    "Invalidate a watch with a change before starting the batch.",
    "WATCH stock;SET stock 2;MULTI;INCR stock;EXEC",
    "OK · OK · OK · QUEUED · null",
  ],
  [
    "Vector similarity search",
    "Rank two vectors against a horizontal query.",
    "VADD emb doctor 1 0;VADD emb game 0 1;VSEARCH emb 2 1 0",
    "1 · 1 · doctor, 1, game, 0",
  ],
  [
    "Semantic cache",
    "Store an answer, look up a synthetic candidate and read its response. Real reuse also needs permission and freshness checks.",
    "SET answer:1 reset EX 60;VADD prompts answer:1 1 0;VSEARCH prompts 1 1 0;GET answer:1",
    "OK · 1 · answer:1, 1 · reset",
  ],
];
const requested = commands.find(
  (c) => c.local && c.name === new URLSearchParams(location.search).get("cmd"),
);
if (requested)
  examples.unshift([
    requested.name,
    requested.summary,
    requested.example.join(";"),
    requested.expected,
  ]);
lab.innerHTML = `<div class="controls"><label>Learning scenario<select id="scenario">${options(examples.map((v) => v[0]))}</select></label><button class="primary" id="run" disabled>Run example</button><button id="reset" disabled>Reset database</button></div>
<div class="split"><div class="terminal"><div class="bar">Relay CLI · local Go</div><pre id="log" role="log">Loading WebAssembly…</pre><form><input id="cmd" autocomplete="off" aria-label="Relay command" placeholder="SET name Prazwal" maxlength="4096" disabled></form></div><div><strong>Live database</strong><div id="state"></div><div id="keys"></div></div></div>
<div class="controls"><button id="copyout">Copy output</button><button id="clear">Clear terminal</button></div><p id="hint"></p><div id="instructions"></div>
<details><summary>Native-only commands</summary>${commands
  .filter((c) => !c.local)
  .map((c) => `<a class="pill" href="/relay/${c.path}/">${c.name}</a>`)
  .join(" ")}</details>`;
const input = $("#cmd"),
  log = $("#log"),
  select = $("#scenario"),
  history = [];
let cursor = 0,
  rows = [];
const types = ["string", "list", "set", "hash", "zset", "vector"];
function inspect() {
  let total = 0;
  const html = rows
    .filter((r) => !r.ExpiresAt || r.ExpiresAt / 1e6 > Date.now())
    .sort((a, b) => a.Key.localeCompare(b.Key))
    .map((r) => {
      const value =
        r.List ||
        (r.Set && Object.keys(r.Set)) ||
        r.Hash ||
        r.Scores ||
        r.Vectors ||
        r.Text;
      let size = 64 + bytes(r.Key);
      if (!r.Type) size += bytes(value);
      else if (r.Type <= 2)
        for (const v of value) size += bytes(v) + (r.Type === 1 ? 16 : 32);
      else
        for (const [k, v] of Object.entries(value))
          size +=
            bytes(k) +
            (r.Hash ? 48 + bytes(v) : r.Scores ? 40 : 56 + 8 * v.length);
      total += size;
      return `<div class="result"><strong>${esc(r.Key)}</strong> · ${types[r.Type]}<small>${size} B · ${r.ExpiresAt ? ((r.ExpiresAt / 1e6 - Date.now()) / 1000).toFixed(1) + "s left" : "no deadline"}</small>${esc(JSON.stringify(value))}</div>`;
    })
    .join("");
  $("#keys").innerHTML =
    `<small>${total} B estimated</small>${html || "No live keys"}`;
}
function run(line) {
  const name = line.split(/\s/)[0].toUpperCase();
  const command = commands.find((c) => c.name === name);
  if (line && (!command?.local || line.split(/\s+/).length > 1024)) {
    log.textContent +=
      "\n" +
      (command ? "Native only or too many arguments" : "Unknown command");
    log.scrollTop = log.scrollHeight;
    return;
  }
  const s = JSON.parse(globalThis.relayRun(line));
  rows = s.rows || [];
  const type = {
    "+": "status",
    "-": "error",
    "*": "array",
    $: "bulk",
    ":": "integer",
  }[s.type];
  if (line) {
    history.push(line);
    cursor = history.length;
    log.insertAdjacentHTML(
      "beforeend",
      `\n<b>›</b> <span class="keyword">${name}</span>${esc(line.slice(name.length))}\n${esc(Array.isArray(s.result) ? JSON.stringify(s.result) : (s.result ?? "(nil)"))}\n`,
    );
    log.scrollTop = log.scrollHeight;
  } else log.textContent = "Ready · in-memory only\n";
  $("#state").textContent =
    (s.active ? "MULTI · " + s.queued + " queued" : "Idle") +
    " · " +
    s.watches +
    " watched" +
    (line ? " · " + name + " → " + type : "");
  inspect();
}
const scenario = () => examples[select.selectedIndex];
select.onchange = () => {
  const [title, desc, steps, expected] = scenario();
  $("#instructions").innerHTML = `<h3>${title}</h3>${desc}<ol>${steps
    .split(";")
    .map((line) => {
      const c = commands.find((v) => v.name === line.split(" ")[0]);
      return `<li><a href="/relay/${c.path}/">${line}</a> · ${c.summary}</li>`;
    })
    .join(
      "",
    )}</ol><strong>Expected</strong> · ${expected}<small>Run example resets the local database first.</small>`;
};
select.onchange();
$("#clear").onclick = () => {
  log.textContent = "";
};
$("#copyout").onclick = async (e) => {
  try {
    await navigator.clipboard.writeText(log.textContent);
    e.target.textContent = "Copied";
    setTimeout(() => {
      e.target.textContent = "Copy output";
    }, 1200);
  } catch {
    prompt("Copy output", log.textContent);
  }
};
$("#reset").onclick = () => run("");
$("#run").onclick = () => {
  run("");
  scenario()[2].split(";").forEach(run);
};
$("form").onsubmit = (e) => {
  e.preventDefault();
  if (input.value.trim()) run(input.value.trim());
  input.value = "";
  input.oninput();
};
function suggestions() {
  return commands.filter(
    (c) =>
      c.local && c.name.startsWith(input.value.split(" ")[0].toUpperCase()),
  );
}
input.oninput = () => {
  const found = suggestions(),
    c = found.find((v) => v.name === input.value.split(" ")[0].toUpperCase());
  $("#hint").innerHTML = c
    ? `<code>${c.syntax}</code> · ${c.summary}`
    : found
        .slice(0, 6)
        .map((v) => `<button>${v.name}</button>`)
        .join(" ");
};
$("#hint").onclick = (e) => {
  if (e.target.matches("button")) {
    input.value = e.target.textContent + " ";
    input.focus();
    input.oninput();
  }
};
input.onkeydown = (e) => {
  if (
    e.key === "Tab" &&
    !e.shiftKey &&
    input.value &&
    !input.value.includes(" ") &&
    suggestions().length
  )
    input.value = suggestions()[0].name + " ";
  else if (e.key === "ArrowUp" || e.key === "ArrowDown") {
    cursor = Math.max(
      0,
      Math.min(history.length, cursor + (e.key === "ArrowUp" ? -1 : 1)),
    );
    input.value = history[cursor] || "";
  } else return;
  e.preventDefault();
  input.oninput();
};
try {
  if (!globalThis.Go)
    await new Promise((resolve) =>
      addEventListener("load", resolve, { once: true }),
    );
  const go = new globalThis.Go();
  const wasm = await WebAssembly.instantiate(
    await (await fetch("/relay/relay.wasm")).arrayBuffer(),
    go.importObject,
  );
  go.run(wasm.instance);
  run("");
  setInterval(() => {
    if (rows.some((r) => r.ExpiresAt)) inspect();
  }, 500);
  input.disabled = $("#run").disabled = $("#reset").disabled = false;
  input.value = requested?.example.at(-1) || "";
  input.oninput();
} catch (err) {
  log.textContent =
    "Unable to load the local engine. Reload or use the native CLI. " + err;
}
