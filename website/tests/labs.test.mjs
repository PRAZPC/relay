import test from "node:test";
import assert from "node:assert/strict";
import { cosine, costs, victims } from "../public/math.js";
import { commands } from "../src/commands.ts";
import { readFileSync } from "node:fs";
test("cosine direction and magnitude", () => {
  assert.equal(cosine([1, 0], [0, 2]), 0);
  assert.equal(cosine([1, 0], [-2, 0]), -1);
  assert(Math.abs(cosine([1, 0], [0.9, 0.1]) - 0.9938837) < 1e-6);
});
test("conditional semantic rate and fixed monthly fees", () => {
  const v = costs([100, 1000, 0, 1, 0, 50, 50, 0, 3, 1000, 5]);
  assert.equal(v.hits, 75);
  assert.equal(v.forward, 25);
  assert.equal(v.latency, 255);
  assert.equal(v.total, 0.125);
  assert.equal(costs([100, 10, 1, 1, 1, 100, 100, 50, 0, 10, 5]).forward, 0);
});
test("budget, frequency and deadline eligibility", () => {
  const a = { key: "a", size: 75, freq: 4, last: 3, deadline: 1 },
    b = { key: "b", size: 75, freq: 2, last: 4 };
  const plan = (policy, limit = 150) => victims([a, b], "c", 75, limit, policy);
  assert.deepEqual(plan("allkeys-lfu"), [b]);
  assert.deepEqual(plan("allkeys-lru"), [a]);
  assert.deepEqual(plan("volatile-lfu"), [a]);
  assert.deepEqual(plan("volatile-lru"), [a]);
  assert.equal(plan("noeviction"), null);
  assert.equal(plan("allkeys-lru", 149), null);
});
test("local examples use the compiled Go engine", async () => {
  await import("../public/wasm_exec.js");
  const go = new globalThis.Go();
  const { instance } = await WebAssembly.instantiate(
    readFileSync("public/relay.wasm"),
    go.importObject,
  );
  go.run(instance);
  for (const c of commands.filter((c) => c.local)) {
    globalThis.relayRun("");
    let reply;
    for (const line of c.example)
      reply = JSON.parse(globalThis.relayRun(line)).result;
    assert.equal(
      Array.isArray(reply) ? JSON.stringify(reply) : reply,
      c.expected,
      c.name,
    );
  }
});
