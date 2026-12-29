// Every lab has a page of its own with a title, description and preview image.
// Run it after a build.
import assert from "node:assert/strict";
import { existsSync, readFileSync } from "node:fs";
import test from "node:test";
import { cards, stamp } from "../scripts/og-data.mjs";

const DIST = new URL("../dist/", import.meta.url);
const labs = cards().filter((card) => card.id !== "home");
const escape = (text) => text.replace(/&/g, "&amp;").replace(/"/g, "&quot;").replace(/</g, "&lt;").replace(/>/g, "&gt;");

test("each preview image exists and shows the current text", () => {
  const stamps = JSON.parse(readFileSync(new URL("og/stamps.json", DIST), "utf8"));
  for (const card of cards()) {
    assert.ok(existsSync(new URL(`og/${card.id}.png`, DIST)), `no image for ${card.id}: run npm run og`);
    assert.equal(stamps[card.id], stamp(card), `the image for ${card.id} is out of date: run npm run og`);
  }
});

test("each lab page names its lab before any script runs", () => {
  for (const lab of labs) {
    const page = readFileSync(new URL(`labs/${lab.id}.html`, DIST), "utf8");
    assert.ok(page.includes(`<title>${escape(lab.title)} | Refault</title>`), `${lab.id}: title`);
    for (const content of [lab.summary, `https://refaultlab.apexvoid.net/og/${lab.id}.png`, `https://refaultlab.apexvoid.net/labs/${lab.id}`]) {
      assert.ok(page.includes(`content="${escape(content)}"`), `${lab.id}: ${content}`);
    }
  }
});
