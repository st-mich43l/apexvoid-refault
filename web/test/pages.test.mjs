// Opens every page in Google Chrome against a running site, by default the local
// preview: docker compose -f deploy/compose.yaml up -d --build --wait
import assert from "node:assert/strict";
import { existsSync } from "node:fs";
import test, { after, before } from "node:test";
import { chromium } from "playwright-core";
import { cards } from "../scripts/og-data.mjs";
import { open as openIn, seriousProblems, WIDTHS as widths } from "./browser.mjs";

const cases = cards().filter((card) => card.lab && existsSync(new URL(`../../labs/${card.path.slice("/labs/".length)}/case/case.json`, import.meta.url)));
const paths = [...cards().map((card) => card.path), ...cases.map((card) => `${card.path}/investigate`), "/no-such-page"];

let browser;
before(async () => (browser = await chromium.launch({ channel: "chrome" })));
after(() => browser.close());

const open = (path, width) => openIn(browser, path, { width });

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
      assert.deepEqual(await seriousProblems(tab), [], `${path} at ${width}px`);
      await tab.close();
    }
  });

  test(`${path} can be used by keyboard`, async () => {
    for (const width of widths) {
      const { tab } = await open(path, width);
      // Tab stops once in each group of radio buttons.
      const expected = await tab.evaluate(() => {
        const stops = [...document.querySelectorAll("a[href], button:not(:disabled), summary, select, textarea, input")].filter((element) => element.checkVisibility());
        return new Set(stops.map((element) => (element.type === "radio" ? `radio:${element.name}` : element))).size;
      });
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
