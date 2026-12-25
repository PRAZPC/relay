import { spawn, execFileSync } from "node:child_process";
import { createServer, connect } from "node:net";
import { mkdtempSync, statSync, readFileSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { once } from "node:events";
import { setTimeout as delay } from "node:timers/promises";
import assert from "node:assert/strict";
import { commands } from "../src/commands.ts";
const dir = mkdtempSync(join(tmpdir(), "relay-docs-")),
  bin = join(dir, process.platform === "win32" ? "server.exe" : "server");
execFileSync("go", [
  "build",
  "-buildvcs=false",
  "-o",
  bin,
  "../cmd/relay-server",
]);
const env = Object.fromEntries(
  Object.entries(process.env).filter(([k]) => !k.startsWith("RELAY_")),
);
const listener = createServer().listen(0, "127.0.0.1");
await once(listener, "listening");
const port = listener.address().port,
  addr = "127.0.0.1:" + port;
listener.close();
let server,
  socket,
  serial = 0;
async function start() {
  server = spawn(bin, [], {
    env: { ...env, RELAY_DATA_DIR: dir, RELAY_LISTEN_ADDR: addr },
    cwd: dir,
    stdio: "inherit",
    windowsHide: true,
  });
  for (let i = 0; i < 100; i++) {
    socket = connect(port, "127.0.0.1");
    try {
      await once(socket, "connect");
      return;
    } catch {
      await delay(40);
    }
  }
  throw Error("No isolated listener");
}
async function stop() {
  socket?.destroy();
  if (server && server.exitCode === null && !server.signalCode) {
    const done = once(server, "exit");
    server.kill();
    await done;
  }
}
function parse(buf) {
  let at = 0;
  function next() {
    const i = buf.indexOf("\r\n", at);
    if (i < 0) throw Error("partial");
    const t = String.fromCharCode(buf[at]),
      v = buf.toString("utf8", at + 1, i);
    at = i + 2;
    if (t === "*" || t === "$") {
      if (v === "-1") return null;
      if (t === "*") return Array.from({ length: +v }, next);
      const value = buf.toString("utf8", at, at + Number(v));
      at += Number(v) + 2;
      if (at > buf.length) throw Error("partial");
      return value;
    }
    return v;
  }
  return next();
}
async function send(s) {
  const a = s.split(" ");
  socket.write(
    "*" +
      a.length +
      "\r\n" +
      a.map((v) => "$" + Buffer.byteLength(v) + "\r\n" + v + "\r\n").join(""),
  );
  let buf = Buffer.alloc(0);
  while (true) {
    const [b] = await once(socket, "data", {
      signal: AbortSignal.timeout(4000),
    });
    buf = Buffer.concat([buf, b]);
    try {
      return parse(buf);
    } catch {}
  }
}
try {
  await start();
  assert.equal(await send("SET name Prazwal"), "OK");
  assert.equal(statSync(join(dir, "relay.aof")).size, 61);
  assert.equal(await send("SET name other NX"), null);
  assert.equal(await send("SET name update XX"), "OK");
  assert.equal(
    await send("GET name extra"),
    "ERR wrong number of arguments for 'GET' command",
  );
  assert.equal(await send("SET tmp v PX 100"), "OK");
  await delay(150);
  assert.equal(await send("TTL tmp"), "-2");
  for (const c of commands.filter(
    (c) => c.roles.includes("Standalone") && c.name !== "QUIT",
  )) {
    await send("DISCARD");
    await send("UNWATCH");
    await send("DEL a b name visits q user tags board emb x score");
    let result;
    for (const line of c.example) result = await send(line);
    assert.equal(
      Array.isArray(result) ? JSON.stringify(result) : result,
      c.expected,
      c.name,
    );
    if (c.followUp) {
      const [line, expected] = c.followUp;
      const actual = await send(line);
      assert.equal(
        Array.isArray(actual) ? JSON.stringify(actual) : (actual ?? "(nil)"),
        expected,
        line,
      );
    }
    serial++;
  }
  // Compile and exercise the two complete Go programs with only the endpoint changed.
  for (const [guide, pattern] of [
    ["start", /true Hello Relay/],
    ["operations", /PONG/],
  ]) {
    const program = readFileSync("src/guides/" + guide + ".md", "utf8")
      .split("~~~go")
      .map((s) => s.trim())
      .find((s) => s.startsWith("package main"))
      .split("~~~")[0];
    const file = join(dir, guide + ".go");
    writeFileSync(file, program.replace("127.0.0.1:7000", addr));
    assert.match(
      execFileSync("go", ["run", file], { encoding: "utf8", env }),
      pattern,
    );
  }
  const cli = join(dir, process.platform === "win32" ? "cli.exe" : "cli");
  execFileSync("go", [
    "build",
    "-buildvcs=false",
    "-o",
    cli,
    "../cmd/relay-cli",
  ]);
  assert.match(
    execFileSync(cli, ["-i", addr], {
      env,
      input: "PING\nSET name Prazwal\nGET name\nquit\n",
      encoding: "utf8",
    }),
    /PONG.*OK.*Prazwal/s,
  );
  assert.throws(
    () => execFileSync(cli, [addr], { env, stdio: "pipe" }),
    (e) => e.stderr.toString().includes("(error) a Relay command is required"),
  );
  await send("SET durable yes");
  await stop();
  await start();
  assert.equal(await send("GET durable"), "yes");
  assert.equal(await send("COMPACT"), "OK");
  await stop();
  await start();
  assert.equal(await send("GET durable"), "yes");
  assert.equal(await send("QUIT"), "OK");
  console.log(
    serial + 1,
    "standalone examples, TTL, conditions, 61-byte log, restart and compaction verified",
  );
} finally {
  await stop();
}
