// The home page and /install, used as a learner would, against a running site.
import assert from "node:assert/strict";
import { readdirSync, readFileSync } from "node:fs";
import test, { after, before } from "node:test";
import { chromium } from "playwright-core";
import { check, open } from "./browser.mjs";

const LABS = new URL("../../labs/", import.meta.url);
const read = (path) => JSON.parse(readFileSync(new URL(path, LABS), "utf8"));
const labs = readdirSync(LABS, { withFileTypes: true }).filter((entry) => entry.isDirectory()).map((entry) => read(`${entry.name}/lab.json`));

// What the instrument must show, from the recording itself.
const recorded = read("backups-that-never-ran/recording.json").outputs.log.output.split("\n").filter((line) => line.includes("backup completed")).slice(-5).map((line) => line.slice(line.indexOf("| ") + 2));
const clock = (line) => line.slice(11, 16);

const GROUPS = ["Entry", "Mid", "Senior"];
const group = (tab, level) => tab.locator(".group", { has: tab.getByRole("heading", { name: level, exact: true }) });

let browser;
before(async () => (browser = await chromium.launch({ channel: "chrome" })));
after(() => browser.close());

/** A browser that already holds this progress. */
const holding = (cases) => ({
  before: (tab) => tab.addInitScript((data) => localStorage.setItem("refault.practice", data), JSON.stringify({ version: 1, interviews: [], cases })),
});
const progress = (fields = {}) => ({ answers: {}, prediction: "", hintsUsed: 0, notes: "", seen: [], ...fields });
const solved = { attempts: 1, solved: true, revealed: false };

test("each run of the instrument shows what was recorded", async () => {
  assert.equal(recorded.length, 5);
  const { context, tab, errors } = await open(browser, "/");
  const runs = tab.getByRole("group", { name: "Five recorded runs of a backup job" }).getByRole("button");
  const strip = tab.locator(".instrument-read");
  const chosen = async (index) => {
    assert.equal(await runs.nth(index).getAttribute("aria-pressed"), "true");
    assert.equal(await tab.getByRole("button", { pressed: true }).filter({ has: tab.locator(".instrument-job") }).count(), 1);
    assert.match(await strip.innerText(), /0 bytes/);
    assert.ok((await strip.innerText()).includes(recorded[index]), `run ${index + 1} does not show its line`);
    assert.equal(await runs.nth(index).getAttribute("aria-label"), `Run at ${clock(recorded[index])} UTC: completed, 0 bytes`);
  };

  assert.equal(await runs.count(), 5);
  await chosen(2);
  await runs.nth(0).click();
  await chosen(0);
  // Arrows move between runs, and stop at the ends.
  for (const [key, index] of [["ArrowLeft", 0], ["ArrowRight", 1], ["End", 4], ["ArrowRight", 4], ["ArrowLeft", 3], ["Home", 0]]) {
    await tab.keyboard.press(key);
    await chosen(index);
    assert.ok(await runs.nth(index).evaluate((button) => button === document.activeElement), `${key} did not move the focus`);
  }
  assert.deepEqual(errors, []);
  await context.close();
});

test("the filter by track is kept in the address, and each group counts its own labs", async () => {
  const go = labs.filter((lab) => lab.track === "go");
  const counts = async (tab, list) => {
    for (const level of GROUPS) {
      const total = list.filter((lab) => lab.level === level).length;
      assert.equal(await group(tab, level).count(), total === 0 ? 0 : 1, `${level}: an empty group must disappear`);
      if (total) assert.equal(await group(tab, level).locator(".row").count(), total);
      if (total) assert.match(await group(tab, level).locator(".group-count").innerText(), new RegExp(`^0 of ${total}`));
    }
  };

  const { context, tab, errors } = await open(browser, "/");
  await tab.getByRole("heading", { name: `${labs.length} outages to investigate` }).waitFor();
  await counts(tab, labs);
  assert.equal(await tab.getByRole("status").filter({ hasText: "shown" }).count(), 0, "nothing to announce before filtering");
  // Shortest first in each group.
  for (const level of GROUPS) {
    const minutes = (await group(tab, level).locator(".row-time").allInnerTexts()).map((text) => parseInt(text, 10));
    assert.deepEqual(minutes, [...minutes].sort((a, b) => a - b), `${level} is not in order of time`);
  }

  const filter = tab.getByRole("group", { name: "Filter by track" });
  await filter.getByRole("button", { name: "Go", exact: true }).click();
  assert.equal(new URL(tab.url()).search + new URL(tab.url()).hash, "?track=go#labs");
  await tab.getByText(`${go.length} labs shown`).waitFor();
  await counts(tab, go);

  // The address alone gives the same list.
  await tab.reload({ waitUntil: "networkidle" });
  assert.equal(await filter.getByRole("button", { name: "Go", exact: true }).getAttribute("aria-pressed"), "true");
  await counts(tab, go);

  await filter.getByRole("button", { name: "All" }).click();
  assert.equal(new URL(tab.url()).search + new URL(tab.url()).hash, "#labs");
  await counts(tab, labs);
  assert.deepEqual(errors, []);
  await context.close();

  const unknown = await open(browser, "/?track=cobol");
  await counts(unknown.tab, labs);
  await unknown.context.close();
});

test("the latest started case is offered, and investigated ones are counted", async () => {
  const none = await open(browser, "/");
  assert.equal(await none.tab.getByText("Carry on where you stopped").count(), 0);
  await none.context.close();

  const asks = read("retries-that-made-it-worse/lab.json").questions.filter((q) => q.stage === "evidence");
  const { context, tab, errors } = await open(browser, "/", holding({
    "retries-that-made-it-worse": progress({ answers: Object.fromEntries(asks.map((q) => [q.id, solved])), at: 2000 }),
    "tills-offline-at-midnight": progress({ done: 500, at: 3000, prediction: "p", answers: Object.fromEntries(read("tills-offline-at-midnight/lab.json").questions.map((q) => [q.id, solved])) }),
    "backups-that-never-ran": progress({ at: 1000 }),
  }));

  // The finished case is newer, but has no step left.
  const carry = tab.getByRole("link", { name: /Carry on where you stopped/ });
  assert.equal(await carry.getAttribute("href"), "/labs/retries-that-made-it-worse/investigate");
  assert.match(await carry.innerText(), /The blip that would not end[\s\S]*Step 2 of 4/);

  const row = (title) => tab.locator(".row", { hasText: title });
  await row("Tills offline at midnight").getByText("Investigated", { exact: true }).waitFor();
  await row("Backups that never ran").getByText("Step 1 of 4").waitFor();
  assert.match(await group(tab, "Entry").locator(".group-count").innerText(), /^1 of 3/);
  assert.match(await group(tab, "Mid").locator(".group-count").innerText(), /^0 of 12/);
  await check(tab, "home");
  assert.deepEqual(errors, []);
  await context.close();
});

test("on a small screen the header stays on one line, and the headline on two", async () => {
  for (const width of [320, 390]) {
    const { context, tab } = await open(browser, "/", { width });
    // A link left out at this width takes no place on any line.
    const tops = await tab.locator("header.bar a").evaluateAll((links) => links.filter((link) => link.checkVisibility()).map((link) => Math.round(link.getBoundingClientRect().top)));
    assert.equal(new Set(tops).size, 1, `the header wraps at ${width}px`);
    assert.equal(await tab.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth), 0);
    const lines = await tab.locator("h1 span").evaluateAll((spans) => spans.map((span) => Math.round(span.offsetHeight / parseFloat(getComputedStyle(span).lineHeight))));
    assert.deepEqual(lines, [1, 1], `the headline wraps at ${width}px`);
    await context.close();
  }
});

test("the install commands are on their own page, and the pages that need them link to it", async () => {
  const command = /go install github\.com/;
  const { context, tab, errors } = await open(browser, "/");
  assert.doesNotMatch(await tab.locator("main").innerText(), command);
  await tab.getByRole("link", { name: "Set up your computer" }).click();
  await tab.getByRole("heading", { level: 1, name: "Set up your computer" }).waitFor();
  assert.match(await tab.locator("main").innerText(), command);
  await check(tab, "install");

  await tab.goto(new URL("/labs/backups-that-never-ran", tab.url()).href);
  assert.doesNotMatch(await tab.locator("main").innerText(), command);
  assert.equal(await tab.getByRole("link", { name: "Set up your computer" }).getAttribute("href"), "/install");
  assert.deepEqual(errors, []);
  await context.close();
});
