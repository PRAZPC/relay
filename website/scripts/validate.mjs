import assert from "node:assert/strict";
import { readFileSync, existsSync, readdirSync } from "node:fs";
import { commands } from "../src/commands.ts";
const read = (p) => readFileSync(p, "utf8"),
  go = (f) => read("../internal/" + f + ".go");
const inventory = new Set();
const collect = (s) => {
  for (const m of s.matchAll(/"([A-Z]+)"/g)) inventory.add(m[1]);
};
for (const line of go("engine/engine").split("\n"))
  if (/^\s*case "/.test(line)) collect(line);
collect(
  go("engine/collections").split("var collectionCommands")[1].split("\n}")[0],
);
for (const f of ["server/transaction", "server/pubsub"])
  collect(go(f).split("func ")[1].split("\n}")[0]);
for (const f of ["server/server", "server/sharding"])
  for (const m of go(f).matchAll(/(?:args\[0\]|command) == "[A-Z]+"/g))
    collect(m[0]);
assert.deepEqual(new Set(commands.map((c) => c.name)), inventory);
assert.equal(inventory.size, commands.length, "Duplicate command");
const index = JSON.parse(read("dist/search.json"));
const pages = new Map(index.map((p) => [p.path, p]));
assert.equal(index.length, pages.size, "Duplicate route");
for (const c of commands) {
  assert(pages.has("/relay/" + c.path + "/"), c.name);
  assert(
    c.example.at(-1).split(" ")[0] === c.name &&
      c.expected &&
      c.returns &&
      c.roles.length &&
      c.cost &&
      existsSync("../" + c.file),
    c.name,
  );
  for (const line of c.example) assert(inventory.has(line.split(" ")[0]), line);
}
const { files, commit } = JSON.parse(read("src/generated.json"));
const targets = new Set();
for (const [file, functions] of Object.entries(files)) {
  const lines = read("../" + file).split("\n");
  for (const f of functions) {
    assert(lines[f.line - 1].includes(f.name + "("), file);
    targets.add(file + "#L" + f.line);
  }
}
const htmlFiles = readdirSync("dist", { recursive: true }).filter((f) =>
  f.endsWith(".html"),
);
assert.equal(htmlFiles.length, index.length + 1);
for (const page of index) {
  const html = read("dist/" + page.path.slice(7) + "index.html");
  assert(
    page.title &&
      page.desc &&
      page.group &&
      /<h1>.+?<\/h1>/.test(html) &&
      html.includes("<title>"),
    page.path,
  );
  for (const [, url] of html.matchAll(/(?:href|src)="([^"]+)"/g)) {
    if (url.startsWith("#"))
      assert(html.includes('id="' + url.slice(1) + '"'), page.path + url);
    if (url.startsWith("/")) {
      assert(url.startsWith("/relay/"), url);
      const path = url.slice(7).split(/[?#]/)[0];
      assert(
        existsSync(
          "dist/" + path + (!path || path.endsWith("/") ? "index.html" : ""),
        ),
        url,
      );
    }
    const ref = url.split("/blob/" + commit + "/")[1];
    if (ref)
      assert(
        ref.includes("#") ? targets.has(ref) : existsSync("../" + ref),
        url,
      );
    if (url.includes("/edit/"))
      assert(existsSync(url.split("/website/")[1]), url);
  }
}
console.log(
  pages.size,
  "pages,",
  commands.length,
  "commands and",
  targets.size,
  "Go declaration anchors verified",
);
