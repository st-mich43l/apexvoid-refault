// Every lab has a page of its own with a title, description and preview image.
// Run it after a build.
import assert from "node:assert/strict";
import { existsSync, readFileSync } from "node:fs";
import test from "node:test";
import { cards, stamp } from "../scripts/og-data.mjs";

const DIST = new URL("../dist/", import.meta.url);
const labs = cards().filter((card) => card.lab);
const escape = (text) => text.replace(/&/g, "&amp;").replace(/"/g, "&quot;").replace(/</g, "&lt;").replace(/>/g, "&gt;");

test("each preview image exists and shows the current text", () => {
  const stamps = JSON.parse(readFileSync(new URL("og/stamps.json", DIST), "utf8"));
  for (const card of cards()) {
    assert.ok(existsSync(new URL(`og/${card.id}.png`, DIST)), `no image for ${card.id}: run npm run og`);
    assert.equal(stamps[card.id], stamp(card), `the image for ${card.id} is out of date: run npm run og`);
  }
});

const named = (file, title, { id, summary, path }) => {
  const page = readFileSync(new URL(file, DIST), "utf8");
  assert.ok(page.includes(`<title>${escape(title)} | Refault</title>`), `${id}: title`);
  for (const content of [summary, `https://refaultlab.apexvoid.net/og/${id}.png`, `https://refaultlab.apexvoid.net${path}`]) {
    assert.ok(page.includes(`content="${escape(content)}"`), `${id}: ${content}`);
  }
};

test("each lab page names its lab before any script runs", () => {
  for (const lab of labs) named(`labs/${lab.id}.html`, lab.title, lab);
});

test("the install page has its own title and preview", () => {
  named("install.html", "Set up your computer", cards().find((card) => card.id === "install"));
});

test("each drill page names its drill before any script runs", () => {
  named("drills.html", "Drills", cards().find((card) => card.id === "drills"));
  const drills = cards().filter((card) => card.drill);
  assert.ok(drills.length > 0);
  for (const drill of drills) named(`${drill.path.slice(1)}.html`, drill.title, drill);
});

test("the interview page has its own title and preview", () => {
  named("interview.html", "Interview practice", cards().find((card) => card.id === "interview"));
});
