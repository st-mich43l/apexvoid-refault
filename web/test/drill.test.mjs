// An architecture drill, used as a learner would, against a running site.
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import test, { after, before } from "node:test";
import { chromium } from "playwright-core";
import { check, open } from "./browser.mjs";

const DRILLS = new URL("../../drills/", import.meta.url);
const read = (file) => JSON.parse(readFileSync(new URL(file, DRILLS), "utf8"));
const ID = "orders-lost-with-a-data-centre";
const design = read(`${ID}/design.json`);
const { reference, why } = read(`${ID}/solution.json`);
const { hints } = read(`${ID}/drill.json`);
const text = (id) => design.changes.find((c) => c.id === id).text;

let browser;
before(async () => (browser = await chromium.launch({ channel: "chrome" })));
after(() => browser.close());

const button = (tab, name) => tab.getByRole("button", { name });
const box = (tab, id) => tab.getByRole("checkbox", { name: new RegExp(`^${text(id)}`) });

test("correcting a design: check, change, explain, pass, compare, start again", async () => {
  const fetched = []; // The text of every script the page has asked for.
  const { context, tab, errors } = await open(browser, "/drills", {
    before: (page) => page.on("response", async (response) => response.url().endsWith(".js") && fetched.push(await response.text().catch(() => ""))),
  });
  const has = (words) => fetched.some((script) => script.replaceAll("\\", "").includes(words));

  await check(tab, "drill-1-list");
  await tab.getByRole("link", { name: /^Orders disappeared/ }).click();
  await tab.getByRole("heading", { name: "The design" }).waitFor();
  await check(tab, "drill-2-as-given");
  assert.ok(!has(hints[0]) && !has(why), "help arrived before it was asked for");

  await button(tab, "Check the design").click();
  await tab.getByRole("heading", { name: "1 of 4 scenarios pass" }).waitFor();
  assert.equal(await tab.evaluate(() => document.activeElement.id), "results-name");
  await tab.getByText("Every copy of Orders database was there. It stops.").waitFor();
  await check(tab, "drill-3-failing");

  // A change that builds on another cannot be made first, and says why.
  assert.equal(await box(tab, "third-database-copy").isDisabled(), true);
  await tab.getByText(`First make: ${text("database-copy")}`).first().waitFor();

  // By keyboard: space ticks, and the sentence is typed.
  for (const id of reference) {
    await box(tab, id).focus();
    await tab.keyboard.press("Space");
    assert.equal(await box(tab, id).isChecked(), true, id);
  }
  await tab.getByText("The design has changed since the check.").waitFor();
  await button(tab, "Check the design").click();
  await tab.getByText("Say what each change gives up").waitFor();
  assert.match(await tab.evaluate(() => document.activeElement.id), /^because-/);
  const sentences = tab.getByLabel(/^What does it give up\?/);
  assert.equal(await sentences.count(), reference.length);
  for (let i = 0; i < reference.length; i++) await sentences.nth(i).fill(`It costs something, number ${i + 1}.`);
  assert.equal(await tab.getByText("Say what each change gives up").count(), 0, "the warning stayed after every sentence");
  await check(tab, "drill-4-changed");

  await tab.reload({ waitUntil: "networkidle" });
  await tab.getByRole("heading", { name: "The design" }).waitFor();
  assert.equal(await sentences.count(), reference.length, "the changes were lost in a reload");
  assert.equal(await sentences.first().inputValue(), "It costs something, number 1.");

  await button(tab, "Check the design").click();
  await tab.getByRole("heading", { name: "All scenarios pass, within the budget" }).waitFor();
  await tab.getByText("Result: solved", { exact: true }).waitFor();
  await check(tab, "drill-5-passed");
  assert.ok(!has(why), "the example arrived before it was asked for");

  await tab.getByRole("button", { name: "Table", exact: true }).click();
  await tab.getByRole("heading", { name: "Components" }).waitFor();
  await check(tab, "drill-6-table");

  await button(tab, "Show one design that passes").click();
  await tab.getByText(why).waitFor();
  assert.equal(await tab.getByText("Also yours").count(), reference.length);
  await check(tab, "drill-7-example");

  await button(tab, "Start again").click();
  await button(tab, "Remove them").click();
  assert.equal(await sentences.count(), 0);
  assert.equal(await tab.getByText("Result:").count(), 0);
  assert.deepEqual(errors, []);
  await context.close();
});

test("help before a pass is recorded with the result", async () => {
  const { context, tab, errors } = await open(browser, `/drills/${ID}`);
  await button(tab, "Show a hint (1 of 3)").click();
  await tab.getByText(hints[0]).waitFor();
  await button(tab, "Show one design that passes").click();
  await tab.getByText("You have not passed yet.").waitFor();
  assert.equal(await tab.getByText(why).count(), 0);
  await button(tab, "Keep trying").click();
  await button(tab, "Show one design that passes").click();
  await button(tab, "Show it").click();
  await tab.getByText(why).waitFor();
  assert.equal(await tab.getByText("Not in yours").count(), reference.length);

  for (const id of reference) await box(tab, id).check();
  const sentences = tab.getByLabel(/^What does it give up\?/);
  for (let i = 0; i < reference.length; i++) await sentences.nth(i).fill("Something.");
  await button(tab, "Check the design").click();
  await tab.getByText("Result: solved after seeing the answer").waitFor();
  await check(tab, "drill-8-with-help");
  assert.deepEqual(errors, []);
  await context.close();
});

// The second design has more parts than the first: every change made, to draw it at its fullest.
test("a design with every part added still fits", async () => {
  const id = "checkout-hangs-with-the-courier";
  const other = read(`${id}/design.json`);
  const { context, tab, errors } = await open(browser, `/drills/${id}`);
  for (const change of other.changes.filter((c) => c.id !== "database-worker" && c.id !== "stop-calling-at-checkout")) {
    await tab.getByRole("checkbox", { name: new RegExp(`^${change.text}`) }).check();
  }
  await tab.getByText("Over the budget").waitFor();
  await check(tab, "drill-9-everything");
  // No box of the drawing covers another.
  const covered = await tab.locator(".diagram rect").evaluateAll((rects) => {
    const boxes = rects.map((r) => r.getBoundingClientRect());
    return boxes.some((a, i) => boxes.some((b, j) => i < j && a.left < b.right && b.left < a.right && a.top < b.bottom && b.top < a.bottom));
  });
  assert.equal(covered, false);
  assert.deepEqual(errors, []);
  await context.close();
});

test("a drill that runs code shows its task and how to start it, and nothing to type in", async () => {
  const { context, tab, errors } = await open(browser, "/drills");
  await tab.getByRole("button", { name: "Code", exact: true }).click();
  assert.equal(await tab.getByRole("link", { name: /^Orders disappeared/ }).count(), 0, "the filter keeps every drill");
  await check(tab, "drill-6-code-list");
  await tab.getByRole("link", { name: /^Labels are lost/ }).click();
  await tab.getByRole("heading", { name: "Start it on your computer" }).waitFor();
  await tab.getByText("refault drill start labels-lost-to-a-hiccup").waitFor();
  await tab.getByRole("heading", { name: /must do$/ }).waitFor();
  assert.equal(await tab.locator("textarea, input, [contenteditable]").count(), 0, "there is something to type in");
  await check(tab, "drill-7-code-task");
  assert.deepEqual(errors, []);
  await context.close();
});
