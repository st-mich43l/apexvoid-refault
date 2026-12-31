// What the page tests share. Set SCREENSHOTS to a folder outside the repository
// to keep a picture of each step they check.
import assert from "node:assert/strict";
import { mkdirSync, readFileSync } from "node:fs";
import { createRequire } from "node:module";

export const BASE = process.env.BASE_URL ?? "http://127.0.0.1:8088";
export const WIDTHS = [1360, 768, 390];
const axe = readFileSync(createRequire(import.meta.url).resolve("axe-core/axe.min.js"), "utf8");

/** A page in a browser context of its own, with what it logs as errors. */
export async function open(browser, path, { width = 1360, before } = {}) {
  const context = await browser.newContext({ viewport: { width, height: 900 }, acceptDownloads: true });
  const tab = await context.newPage();
  const errors = []; // The Content-Security-Policy reports what it blocks here.
  tab.on("console", (message) => message.type() === "error" && errors.push(message.text()));
  tab.on("pageerror", (error) => errors.push(error.message));
  await before?.(tab, context);
  await tab.goto(BASE + path, { waitUntil: "networkidle" });
  await tab.evaluate(() => document.fonts.ready);
  return { context, tab, errors };
}

export async function seriousProblems(tab) {
  // Added through the automation channel, so the page's own policy still holds.
  await tab.evaluate(axe);
  const found = await tab.evaluate(async () => (await window.axe.run()).violations);
  return found.filter((v) => ["serious", "critical"].includes(v.impact)).map((v) => `${v.id}: ${v.nodes.map((n) => n.target.join(" ")).join(", ")}`);
}

/** The view fits at every width and has no serious accessibility problem. */
export async function check(tab, step) {
  const size = tab.viewportSize();
  for (const width of WIDTHS) {
    await tab.setViewportSize({ width, height: 900 });
    const scroll = await tab.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth);
    assert.equal(scroll, 0, `${step} scrolls sideways by ${scroll}px at ${width}px`);
    assert.deepEqual(await seriousProblems(tab), [], `${step} at ${width}px`);
    if (process.env.SCREENSHOTS && width !== 768) {
      mkdirSync(process.env.SCREENSHOTS, { recursive: true });
      await tab.screenshot({ path: `${process.env.SCREENSHOTS}/${step}-${width}.png`, fullPage: true });
    }
  }
  await tab.setViewportSize(size);
}
