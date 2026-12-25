import {
  readFileSync,
  writeFileSync,
  existsSync,
  mkdirSync,
  copyFileSync,
  readdirSync,
} from "node:fs";
import { execFileSync } from "node:child_process";
import { resolve } from "node:path";
const read = (p) => readFileSync(p, "utf8"),
  run = (cmd, ...args) => execFileSync(cmd, args, { encoding: "utf8" }).trim();
for (const dir of [".cache", "public", "src"])
  mkdirSync(dir, { recursive: true });
const root = run("go", "env", "GOROOT");
const runtime = ["lib", "misc"]
  .map((d) => root + "/" + d + "/wasm/wasm_exec.js")
  .find(existsSync);
if (runtime) copyFileSync(runtime, "public/wasm_exec.js");
else {
  // Auto-downloaded Go modules may omit misc/wasm. Only accept the pinned upstream loader.
  if (run("go", "env", "GOVERSION") !== "go1.22.0")
    throw Error("Install a full Go distribution with wasm_exec.js");
  const path = ".cache/wasm_exec.js";
  const data = existsSync(path)
    ? readFileSync(path)
    : Buffer.from(
        await (
          await fetch(
            "https://raw.githubusercontent.com/golang/go/go1.22.0/misc/wasm/wasm_exec.js",
          )
        ).arrayBuffer(),
      );
  const { createHash } = await import("node:crypto");
  if (
    createHash("sha256").update(data).digest("hex") !==
    "45ce9dfe7211247544ab6f4268eb8cb5b6f3d5ae602dc3b51447b7eada99c229"
  )
    throw Error("Unexpected Go loader contents");
  writeFileSync(path, data);
  writeFileSync("public/wasm_exec.js", data);
}
// Supply website-only accessors to the compiler without changing Relay.
const Replace = {};
for (const pkg of ["engine", "server"])
  Replace[resolve("../internal/" + pkg + "/docs_js.go")] = resolve(
    "wasm/" + pkg + ".txt",
  );
writeFileSync(".cache/overlay.json", JSON.stringify({ Replace }));
execFileSync(
  "go",
  [
    "build",
    "-buildvcs=false",
    "-overlay=.cache/overlay.json",
    "-trimpath",
    "-ldflags=-s -w",
    "-o",
    "public/relay.wasm",
    "./wasm",
  ],
  { stdio: "inherit", env: { ...process.env, GOOS: "js", GOARCH: "wasm" } },
);
const git = (...args) =>
  run(
    "git",
    "-c",
    "safe.directory=" + resolve("..").replaceAll("\\", "/"),
    ...args,
  );
// Keep traces centered on the relevant statement in long handlers.
const focus = {
  runInteractive: "strings.Fields",
  runCommand: "client.Do",
  Do: "parts :=",
  handleConnection: "readClientRequest",
  executeNodeRequest: "clusterReply",
  mutate: "e.mu.Lock",
  set: "invalidateWatchesLocked",
  planWrites: "needed :=",
  writeRecord: ".Sync()",
  setWithOptions: "condition :=",
  Execute: 'case "SET"',
  logMutation: "WriteArray",
  recordHeader: "header[4]",
};
function excerpt(text, name) {
  const lines = text.split("\n}")[0].split("\n");
  const at = focus[name]
    ? lines.findIndex((line) => line.includes(focus[name]))
    : 0;
  const start = Math.max(0, at - 3);
  return lines.slice(start, start + 8).join("\n");
}
const files = {};
for (const dir of ["cmd", "internal", "pkg"])
  for (const path of readdirSync("../" + dir, { recursive: true })) {
    const file = dir + "/" + path.replaceAll("\\", "/");
    if (!file.endsWith(".go") || file.endsWith("_test.go")) continue;
    const source = read("../" + file).replaceAll("\r", "");
    files[file] = [...source.matchAll(/^func (?:\([^)]*\) )?(\w+)\(/gm)].map(
      (m) => ({
        name: m[1],
        line: source.slice(0, m.index).split("\n").length,
        code: excerpt(source.slice(m.index), m[1]),
      }),
    );
  }
writeFileSync(
  "src/generated.json",
  JSON.stringify({
    commit: git("rev-parse", "HEAD"),
    branch: git("branch", "--show-current") || "master",
    files,
  }),
);
