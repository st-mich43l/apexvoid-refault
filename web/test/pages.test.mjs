// Opens every page in Google Chrome against a running site, by default the local
// preview: docker compose -f deploy/compose.yaml up -d --build --wait
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { createRequire } from "node:module";
import test, { after, before } from "node:test";
import { chromium } from "playwright-core";
import { cards } from "../scripts/og-data.mjs";

const BASE = process.env.BASE_URL ?? "http://127.0.0.1:8088";
const axe = readFileSync(createRequire(import.meta.url).resolve("axe-core/axe.min.js"), "utf8");
const paths = ["/", ...cards().filter((card) => card.id !== "home").map((card) => `/labs/${card.id}`), "/no-such-page"];
const widths = [1360, 768, 390];

let browser;
before(async () => (browser = await chromium.launch({ channel: "chrome" })));
after(() => browser.close());

async function open(path, width) {
  const tab = await browser.newPage({ viewport: { width, height: 900 } });
  const errors = []; // The Content-Security-Policy reports what it blocks here.
  tab.on("console", (message) => message.type() === "error" && errors.push(message.text()));
  tab.on("pageerror", (error) => errors.push(error.message));
  await tab.goto(BASE + path, { waitUntil: "networkidle" });
  await tab.evaluate(() => document.fonts.ready);
  return { tab, errors };
}

for (const path of paths) {
  test(`${path} fits every width and logs no error`, async () => {
    for (const width of widths) {
      const { tab, errors } = await open(path, width);
      // With the disclosures open, too.
      await tab.evaluate(() => document.querySelectorAll("details").forEach((details) => (details.open = true)));
      const scroll = await tab.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth);
      assert.equal(scroll, 0, `${path} scrolls sideways by ${scroll}px at ${width}px`);
      assert.deepEqual(errors, [], `${path} at ${width}px`);
      await tab.close();
    }
  });

  test(`${path} has no serious accessibility problem`, async () => {
    for (const width of widths) {
      const { tab } = await open(path, width);
      await tab.evaluate(() => document.querySelectorAll("details").forEach((details) => (details.open = true)));
      await tab.evaluate(axe);
      const found = await tab.evaluate(async () => (await window.axe.run()).violations);
      const serious = found.filter((violation) => ["serious", "critical"].includes(violation.impact));
      assert.deepEqual(serious.map((v) => `${v.id}: ${v.nodes.map((node) => node.target.join(" ")).join(", ")}`), [], `${path} at ${width}px`);
      await tab.close();
    }
  });

  test(`${path} can be used by keyboard`, async () => {
    for (const width of widths) {
      const { tab } = await open(path, width);
      const expected = await tab.evaluate(() =>
        [...document.querySelectorAll("a[href], button, summary")].filter((element) => element.checkVisibility()).length,
      );
      const reached = new Set();
      for (let press = 0; press < expected + 2; press++) {
        await tab.keyboard.press("Tab");
        const focus = await tab.evaluate(() => {
          const element = document.activeElement;
          if (!element || element === document.body) return null;
          element.dataset.key ??= String(Math.random());
          const box = element.getBoundingClientRect();
          return {
            key: element.dataset.key,
            name: element.textContent.trim().slice(0, 40),
            outline: getComputedStyle(element).outlineStyle !== "none",
            visible: box.bottom > 0 && box.top < innerHeight && box.height >= 24,
          };
        });
        if (!focus) continue;
        assert.ok(focus.outline, `no focus ring on "${focus.name}" at ${width}px`);
        assert.ok(focus.visible, `"${focus.name}" is focused but out of sight or too small at ${width}px`);
        reached.add(focus.key);
      }
      assert.equal(reached.size, expected, `${path} at ${width}px: Tab reaches ${reached.size} of ${expected} controls`);
      await tab.close();
    }
  });
}
