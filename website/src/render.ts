import { commands, type Command } from "./commands.ts";
import info from "./generated.json" with { type: "json" };
import { marked } from "marked";
import { createHighlighter } from "shiki";
import { readFileSync } from "node:fs";
import { icons } from "lucide";
export const repo = "https://github.com/PRAZPC/relay";
export const source = (file: string) =>
  repo + "/blob/" + info.commit + "/" + file;
export const esc = (s: string) =>
  s
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;");
export function icon(name: string, size = 17) {
  const paths = icons[name as keyof typeof icons];
  if (!paths) throw Error(name);
  return `<svg aria-hidden="true" width="${size}" height="${size}" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">${paths
    .map(
      ([tag, props]) =>
        "<" +
        tag +
        " " +
        Object.entries(props)
          .map(([k, v]) => k + '="' + v + '"')
          .join(" ") +
        "/>",
    )
    .join("")}</svg>`;
}
export const href = (p: string) => "/relay/" + (p ? p + "/" : "");
export const link = (p: string, t: string, cl = "") =>
  `<a class="${cl}" href="${href(p)}">${t}</a>`;
const hi = await createHighlighter({
  themes: ["github-dark", "github-light"],
  langs: [
    "bash",
    "go",
    "http",
    "json",
    "yaml",
    "typescript",
    "python",
    "dockerfile",
  ],
});
const copy = (s: string) =>
  `<button data-copy="${esc(s)}" aria-label="Copy command" title="Copy command">${icon("Copy", 15)}</button>`;
const highlight = (s: string) =>
  s
    .split("\n")
    .map((line) =>
      line
        .split(" ")
        .map(
          (w, i) =>
            `<span class="${!i ? "keyword" : /[\[\]]|NX|XX|EX|PX/.test(w) ? "optional" : Number.isFinite(+w) ? "number" : ""}">${esc(w)}</span>`,
        )
        .join(" "),
    )
    .join("\n");
export function code(s: string, lang = "relay", toCopy = s) {
  const html = ["relay", "frame"].includes(lang)
    ? "<pre><code>" + highlight(s) + "</code></pre>"
    : hi.codeToHtml(s, {
        lang,
        themes: { light: "github-light", dark: "github-dark" },
      });
  return `<div class="code"><div class="bar">${lang}${copy(toCopy)}</div>${html}</div>`;
}
const cli = "go run ./cmd/relay-cli ",
  addr = "127.0.0.1:7000";
const demo = `<div class="terminal"><div class="bar">${icon("SquareTerminal")} Terminal ${link("playground", "Open Playground " + icon("ArrowUpRight", 15))}</div>${[
  "go run ./cmd/relay-server",
  cli + "-i " + addr,
  "PING\nSET name Prazwal\nGET name\nSET session active EX 60",
]
  .map(
    (s, i) =>
      `<div class="session">${copy(s)}<small>${["Shell 1 · server", "Shell 2 · client", "Interactive CLI"][i]}</small><pre>${s
        .split("\n")
        .map(
          (v, j) =>
            "<b>" +
            (i === 2 ? "›" : "$") +
            "</b> " +
            (i === 2
              ? highlight(v) +
                "\n<em>" +
                ["PONG", "OK", "Prazwal", "OK"][j] +
                "</em>"
              : v),
        )
        .join("\n")}</pre></div>`,
  )
  .join("")}</div>`;
const paths = [
  ["quick-start", "Rocket", "Run Relay"],
  ["commands", "Terminal", "Explore commands"],
  ["architecture", "Workflow", "Understand internals"],
  ["clients/go", "CodeXml", "Integrate with Go"],
  ["vectors", "Orbit", "Try vector search"],
  ["development", "GitPullRequest", "Contribute"],
];
const cards = (items: string[][]) =>
  '<div class="cards">' +
  items
    .map(([p, i, t]) => link(p, icon(i, 20) + t + icon("ChevronRight", 15)))
    .join("") +
  "</div>";
export const flow = (items: string[]) =>
  '<div class="flow">' +
  items.map((i) => "<span>" + i + "</span>").join(icon("ArrowRight", 15)) +
  "</div>";
const purposes: Record<string, string> = {
  "relay-server": "Load configuration, set logging and handle signals",
  "relay-cli": "Read text and print replies",
  "relay-bench": "Usage stub",
  "relay-migrate": "Move offline slots",
  relayclient: "Serialize client calls and verify TLS",
  server: "Route connection state and network I/O",
  engine: "Lock, stage, log and execute commands",
  protocol: "Parse and encode bounded frames",
  storage: "Maintain values, deadlines, watches and charges",
  persistence: "Lock, append, recover and rewrite logs",
  eviction: "Define eligibility and ordering",
  transaction: "Bound a connection queue",
  cluster: "Compute slots and model ownership",
  config: "Merge settings and validate topology",
  pubsub: "Match subscriptions and bound delivery",
  admin: "HTTP scaffolding, unwired",
  command: "Registry outside live dispatch",
  expiry: "Separate expiry helpers, outside engine cleanup",
  replication:
    "Separate replication scaffolding, see server/replica.go for live path",
  observability: "Metrics scaffolding",
};
function sourceMap() {
  return Object.entries(info.files)
    .map(
      ([f, funcs]) =>
        `<details><summary>${f}</summary><p>${purposes[f.split("/")[1]]} · <a href="${source(f)}">View file</a></p>${funcs.map((fn) => `<a class="pill" href="${source(f)}#L${fn.line}">${fn.name}</a>`).join(" ")}</details>`,
    )
    .join("");
}
export type Page = {
  path: string;
  title: string;
  desc: string;
  group: string;
  file: string;
  edit: string;
  html: string;
  lab?: string;
};
function guides(name: string): Page[] {
  const edit = "src/guides/" + name + ".md";
  const [header, ...parts] = readFileSync(edit, "utf8")
    .replaceAll("\r", "")
    .split(/^@ /m);
  let group = header.slice(2).trim();
  return parts.map((part) => {
    const [meta, desc, ...lines] = part.trim().split("\n");
    let [path, title, file, lab, section] = meta.split(" | ");
    if (section) group = section;
    if (path === "introduction") path = "";
    const renderer = new marked.Renderer();
    renderer.code = ({ text, lang }) => code(text, lang);
    const html = marked
      .parse(lines.join("\n"), { async: false, renderer })
      .replace("<terminal-demo></terminal-demo>", () => demo)
      .replace("<paths-grid></paths-grid>", () => cards(paths))
      .replace("<architecture-map></architecture-map>", () =>
        flow(["CLI / SDK", "TCP parser", "Engine", "AOF sync", "Storage"]),
      )
      .replace("<source-map></source-map>", sourceMap)
      .replace(/<operations-list>(.*?)<\/operations-list>/g, (_, cat) =>
        commands
          .filter((c) => c.category === cat)
          .map((c) => link(c.path, c.name, "pill"))
          .join(" "),
      );
    return { path, title, desc, group, file, lab, edit, html };
  });
}
export const frame = (s: string) => {
  const a = s.split(" ");
  return (
    "*" +
    a.length +
    "\r\n" +
    a.map((v) => "$" + Buffer.byteLength(v) + "\r\n" + v + "\r\n").join("")
  );
};
const terms: Record<string, string> = {
  key: "Case-sensitive database key",
  value: "String bytes",
  member: "Member identifier",
  message: "String to echo",
  field: "Hash field name",
  start: "First inclusive index",
  stop: "Last inclusive index",
  channel: "Exact topic name",
  payload: "Message bytes",
  pattern: "Glob expression",
  coordinate: "Finite number",
  k: "Number of matches, 1–100",
  score: "Finite ranking number",
  count: "Nonnegative number of items",
  generation: "AOF identity or -",
  offset: "Byte boundary",
  password: "Server shared secret",
  seconds: "Whole seconds",
  milliseconds: "Whole milliseconds",
  WITHSCORES: "Include scores",
  FENCED: "Operator confirms old primary is isolated",
  SLOTS: "List ownership ranges",
  KEYSLOT: "Compute one slot",
  "NX|XX": "Only if absent or only if present",
  EX: "Set deadline in seconds",
  PX: "Set deadline in milliseconds",
};
function reference(c: Command): Page {
  const { name, category, example, syntax, expected, local, access } = c;
  const sample = example[example.length - 1];
  const tabs: Record<string, string> = {
    [name.startsWith("REPLSYNC") || category === "Pub/Sub"
      ? "Stream request"
      : "Interactive CLI"]: code(example.join("\n")),
  };
  if (c.queued || ["QUIT", "COMPACT", "REPLSTATUS"].includes(name)) {
    tabs["One-shot CLI"] = code(
      example.map((s) => cli + addr + " " + s).join("\n"),
      "bash",
    );
    tabs["Go SDK"] = code(
      example
        .map(
          (s, i) => `reply${i + 1}, err := client.Do(ctx, ${s
            .split(" ")
            .map((v) => JSON.stringify(v))
            .join(", ")})
if err != nil { return err }
fmt.Println(reply${i + 1})`,
        )
        .join("\n"),
      "go",
    );
  }
  tabs["Raw protocol"] = code(
    example.map((s) => JSON.stringify(frame(s)).slice(1, -1)).join("\n"),
    "frame",
    example
      .map((s) => `printf '%b' '${JSON.stringify(frame(s)).slice(1, -1)}'`)
      .join("\n"),
  );
  const related = commands.filter(
    (v) =>
      v !== c &&
      (v.category === category ||
        (category === "Persistence" && ["SET", "DEL"].includes(v.name)) ||
        (category === "Cluster" && ["MGET", "MSET"].includes(v.name))),
  );
  const args = [
    ...new Set(
      syntax
        .replace("seconds|PX", "seconds PX")
        .replace(/[\[\]]/g, "")
        .split(" ")
        .slice(1)
        .filter((v) => terms[v]),
    ),
  ];
  const html = `<div>${[category, access, local ? "Browser + native" : "Native only", c.queued ? "Queueable" : "Outside data queue"].map((v) => '<span class="pill">' + v + "</span>").join(" ")}</div>
 <h2>Syntax</h2>${code(syntax, "relay", sample)}
 <p>Available on ${c.roles.join(", ")}. ${c.queued ? "Transactions require a writable node outside static clustering." : ""}</p>
 <h2>Arguments and options</h2>${args.length ? "<table><thead><tr><th>Token</th><th>Meaning</th></tr></thead><tbody>" + args.map((a) => "<tr><td><code>" + a + "</code></td><td>" + terms[a] + "</td></tr>").join("") + "</tbody></table><p>Brackets mark optional input. An ellipsis repeats the preceding unit.</p>" : "Send just the command name."}
 <h2>Return values</h2><p>${c.returns}.</p>
 ${name === "REPLPREPARE" ? '<blockquote><strong>Fence the original primary first.</strong> This writes a new AOF. Only run during an intentional promotion. <a href="/relay/distributed/failover/">Read the procedure</a>.</blockquote>' : ""}
 <h2>Example</h2><p>${local ? "Start with an empty dataset." : "Use a dedicated native " + c.roles[0].toLowerCase() + " connection. " + (category === "Pub/Sub" ? "Read all acknowledgements and pushes with a streaming parser." : "")} The raw protocol tab shows escaped CRLF and copies Bash printf commands.</p>
 <div class="tabs"><div>${Object.keys(tabs)
   .map((n, i) => `<button aria-pressed="${!i}">${n}</button>`)
   .join("")}</div>${Object.values(tabs).join("")}</div>
 <p>${expected.startsWith("[") ? "Arrays use display strings for scalar elements. " : ""}Final reply · <code>${esc(expected)}</code></p>
 ${local ? link("playground", "Try it in Playground →", "try").replace("playground/", "playground/?cmd=" + name) : "<blockquote>Native only. The playground omits transport and disk operations. " + link("playground", "Open Playground") + "</blockquote>"}
 ${name === "SET" ? `<h2>Conditional writes</h2>${code("SET user:1 active NX\nSET user:1 updated XX\nSET user:1 again NX\nSET session active EX 60\nSET temporary value PX 5000\nSET score 100")}<p>On fresh keys only the third reply is null. Combine one condition with one duration in either order. Failed conditions skip logging and leave watches intact. A successful replacement invalidates watches. Plain SET uses setString and a framed record unless it evicts. <a href="${source("internal/engine/strings.go")}">setWithOptions</a> commits final bytes and an absolute deadline so replay never tests NX again.</p>${link("architecture/request-lifecycle", "Trace the SET lifecycle →")}` : ""}
 ${c.followUp ? `<h3>Try a second request</h3>${code(c.followUp[0])}<p>On the same connection expect <code>${esc(c.followUp[1])}</code>. ${c.followUp[2]}</p>` : ""}
 <h2>Errors</h2><p>${c.error || "Incorrect arity returns ERR wrong number of arguments for '" + name + "' command."} ${c.collection || ["APPEND", "STRLEN", "INCR", "DECR"].includes(name) ? "A mismatched key type returns ERR wrong type." : ""} ${access === "Write" ? "Growth beyond the available budget can fail with ERR memory limit exceeded." : ""}</p>
 <h2>Complexity and memory</h2><p>${c.cost.includes(" ") && !/[+×]|log/.test(c.cost) ? "Work depends on " + c.cost : "O(" + c.cost + ")"} for the main operation. Assume average map access and fixed-size tokens. n counts members, m input items, d dimensions, k requested results and t timed keys. Excludes reply bytes, lock waits, disk, deadline maintenance and eviction scans.</p>
 <p>${c.ttl} ${c.collection && access === "Write" ? "Writes stage a private collection copy." : ""}</p>
 <h2>Execution and persistence</h2><p>${access === "Write" || name === "EXEC" ? "The engine serializes changes. With AOF enabled, it syncs recorded mutations before exposing them. A failed append blocks further persistent writes until restart." : access === "Read" ? "This read adds no mutation record. Normal engine reads use a shared lock. Metadata such as access counts may still change." : category === "Transactions" ? "Queue and watch state is connection-local. Only successful EXEC mutations reach the log." : category === "Persistence" || name === "REPLPREPARE" ? "Checkpoint creation writes a live image to disk. Allow space for a full copy." : "The server handles this on the connection without appending a dataset mutation."}</p>
 <a href="${source(c.file)}">View implementation on GitHub ↗</a> · <code>${c.file}</code>
 <h2>Related commands</h2>${related.map((r) => link(r.path, r.name, "pill")).join(" ")}`;
  return {
    path: c.path,
    title: name,
    desc: c.summary,
    file: c.file,
    edit: "src/commands.ts",
    group: "Commands",
    html,
  };
}
const explorer = `<div id="filters" class="controls"><input type="search" placeholder="Find a command…" aria-label="Find a command">${[
  "Category",
  "Data type",
  "Access",
  "Node role",
]
  .map(
    (t, i) =>
      `<select aria-label="${t}"><option value="">${t}</option>${[
        ...new Set(
          commands.flatMap(
            (c) =>
              [
                c.category,
                c.collection || c.category === "String"
                  ? c.category
                  : "Any key / server",
                c.access,
                c.roles,
              ][i],
          ),
        ),
      ]
        .sort()
        .map((v) => "<option>" + v + "</option>")
        .join("")}</select>`,
  )
  .join(
    "",
  )}</div><p id="count" aria-live="polite">${commands.length} commands</p><table><thead><tr><th>Command</th><th>Description and syntax</th><th>Access / cost</th></tr></thead><tbody>${commands.map((c) => `<tr data-filter="${[c.category, c.collection || c.category === "String" ? c.category : "Any key / server", c.access, c.roles.join(",")].join("|")}"><td>${link(c.path, c.name)}<small>${c.category}</small></td><td>${c.summary}<br><code>${c.syntax}</code></td><td>${c.access}<small>${c.cost.includes(" ") && !/[+×]|log/.test(c.cost) ? c.cost : "O(" + c.cost + ")"}</small></td></tr>`).join("")}</tbody></table>`;
export const pages: Page[] = [
  ...guides("start"),
  ...guides("concepts"),
  {
    title: "Command explorer",
    path: "commands",
    desc: "Search the TCP command set by name, syntax or behavior. Cluster covers static routing. KEYS and DBSIZE are unavailable.",
    html: explorer,
    group: "Commands",
    edit: "src/render.ts",
    file: "internal/engine/engine.go",
  },
  ...commands.map(reference),
  ...guides("internals"),
  ...guides("operations"),
  ...guides("future"),
];
export const slug = (s: string) =>
  s
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, "-")
    .replace(/-$/, "");
export const index = pages.map(({ title, group, path, desc, html }) => ({
  title,
  group,
  path: href(path),
  desc,
  body: html.replace(/<[^>]*>/g, " ").replace(/\s+/g, " "),
}));
