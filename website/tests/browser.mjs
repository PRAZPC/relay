import { chromium } from "playwright";
import { mkdirSync, existsSync } from "node:fs";
import assert from "node:assert/strict";
const chrome = "C:/Program Files/Google/Chrome/Application/chrome.exe";
const browser = await chromium.launch({
  executablePath: existsSync(chrome) ? chrome : undefined,
});
try {
  const page = await browser.newPage({
    permissions: ["clipboard-read", "clipboard-write"],
  });
  page.setDefaultTimeout(6000);
  const errors = [];
  page.on("pageerror", (e) => {
    console.error(e);
    errors.push(e.message);
  });
  page.on("response", (r) => {
    if (r.status() >= 400) errors.push(r.url());
  });
  const base = "http://127.0.0.1:4321/relay/";
  const open = async (path = "") => {
    await page.goto(base + path);
    await page.evaluate(() => document.fonts.ready);
  };
  const click = (s) => page.locator(s).first().click(),
    text = (s) => page.locator(s).first().innerText();
  const check = async (s, pattern) => assert.match(await text(s), pattern);
  const resize = (width) =>
    page.setViewportSize({ width, height: width < 700 ? 844 : 960 });
  mkdirSync("screens", { recursive: true });
  const shot = (name) => page.screenshot({ path: "screens/" + name + ".png" });
  await resize(1440);
  await open();
  await shot("desktop");
  await click(".actions .primary");
  await check("h1", /Installation/);
  await open("quick-start/");
  await click(".session button");
  assert.equal(
    await page.evaluate(() => navigator.clipboard.readText()),
    "go run ./cmd/relay-server",
  );
  for (const [term, title] of [
    ["memory", "Memory"],
    ["semantic cache", "Relay Gateway"],
    ["SET", "Commands / SET"],
  ]) {
    await page.keyboard.press("Control+k");
    await page.fill("dialog input", term);
    await page.waitForFunction(
      (t) => document.querySelector("#results a")?.textContent.includes(t),
      title,
    );
    if (term === "SET") {
      await page.keyboard.press("ArrowDown");
      await page.keyboard.press("Enter");
      await page.waitForURL("**/commands/set/");
    } else await page.keyboard.press("Escape");
  }
  await page.reload();
  await check("h1", /^SET$/);
  await check("article table", /PX/);
  await shot("set");
  await click('article a[href="/relay/commands/get/"]');
  await check("h1", /^GET$/);
  await open("commands/");
  await page.fill("#filters input", "VSEARCH");
  await check("#count", /^1 matching/);
  await open("playground/");
  await page.waitForSelector("#cmd:enabled", { timeout: 15000 });
  const run = async (s) => {
    await page.fill("#cmd", s);
    await page.press("#cmd", "Enter");
  };
  await run("SET name Prazwal");
  await run("GET name");
  await check("#log", /Prazwal\s*$/);
  await run("SET temp test PX 100");
  await page.waitForTimeout(170);
  await run("GET temp");
  await check("#log", /\(nil\)/);
  for (let i = 0; i < 12; i++) {
    await page.selectOption("#scenario", { index: i });
    await click("#run");
    assert.doesNotMatch(await text("#log"), /ERR|unknown command/i);
    if (i === 8) await check("#log", /QUEUED.*4/s);
    if (i === 10) {
      await check("#log", /doctor.*game/s);
      await shot("playground");
    }
  }
  await open("architecture/request-lifecycle/");
  await shot("lifecycle");
  for (let i = 0; i < 8; i++) {
    await page.selectOption("#path", { index: i });
    await page.evaluate(() => {
      for (let j = 0; j < 35 && !document.querySelector("#next").disabled; j++)
        document.querySelector("#next").click();
    });
    await check("#stage", /Display result/);
  }
  await click("#first");
  await click("#auto");
  await click("#auto");
  await open("architecture/protocol/");
  await check("#encoded", /36 bytes/);
  await open("architecture/memory-management/");
  await click("#add");
  for (let i = 0; i < 3; i++) await click("#pressure");
  await check("#decision", /Evicted name/);
  await open("architecture/persistence/");
  for (let i = 0; i < 5; i++) await click("#append");
  await click("#compact");
  await click("#replay");
  for (let i = 0; i < 6; i++) await click("#replay");
  await check("#display", /Memory · score = 50/);
  await open("vectors/");
  await shot("vectors");
  await click("#add");
  await check("#ranks", /clinic/);
  await open("roadmap/llm-gateway/");
  await shot("gateway");
  await page.selectOption("#case", { index: 1 });
  await check("#verdict", /Reject/);
  await page.fill("#v5", "100");
  await check("#totals", /Forwarded \/ day\s+0.00/);
  await open();
  await page.selectOption(".theme select", "dark");
  await page.reload();
  await shot("dark");
  await page.selectOption(".theme select", "light");
  for (const width of [1440, 1280, 1024, 768, 390, 360]) {
    await resize(width);
    for (const path of [
      "",
      "commands/",
      "commands/set/",
      "architecture/request-lifecycle/",
      "architecture/memory-management/",
      "vectors/",
      "roadmap/llm-gateway/",
      "playground/",
    ]) {
      await open(path);
      if (path === "playground/") await page.waitForSelector("#cmd:enabled");
      assert(
        await page.evaluate(
          () => document.documentElement.scrollWidth <= innerWidth,
        ),
        path + " overflow " + width,
      );
      if (!path && width === 390) {
        await shot("mobile");
        await click("#menu");
        await click('#side a[href="/relay/installation/"]');
        await check("h1", /Installation/);
      }
    }
  }
  assert.deepEqual(errors, []);
  console.log("Browser journeys passed at six widths");
} finally {
  await browser.close();
}
