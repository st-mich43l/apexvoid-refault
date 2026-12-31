// Investigates cases in Google Chrome against a running site, as a learner would.
import assert from "node:assert/strict";
import { existsSync, readdirSync, readFileSync } from "node:fs";
import test, { after, before } from "node:test";
import { chromium } from "playwright-core";
import { BASE, check, open as openPage } from "./browser.mjs";

const LABS = new URL("../../labs/", import.meta.url);
const read = (path) => JSON.parse(readFileSync(new URL(path, LABS), "utf8"));
const cases = readdirSync(LABS).filter((id) => existsSync(new URL(`${id}/recording.json`, LABS)));
const FIRST = "backups-that-never-ran";
const url = (id) => `/labs/${id}/investigate`;

async function open(...args) {
  const page = await openPage(...args);
  page.tab.setDefaultTimeout(8000);
  return page;
}

let browser;
before(async () => (browser = await chromium.launch({ channel: "chrome" })));
after(() => browser.close());

const expected = (id, question) => (question.probe ? read(`${id}/recording.json`).expected[question.id] : question.accept[0]);
const shown = (text) => text.replaceAll("`", "");
const right = (question) => question.options.find((option) => option.correct);
const step = (tab, name) => tab.locator(".step", { has: tab.getByRole("heading", { name, exact: true }) });

async function choose(tab, question, option) {
  const group = tab.getByRole("group", { name: question.prompt });
  await group.getByRole("radio", { name: option.text, exact: true }).check();
  await tab.locator(".choice-question", { has: group }).getByRole("button", { name: "Answer", exact: true }).click();
}

async function answerEvidence(tab, id, question, value) {
  await tab.getByLabel(question.prompt, { exact: true }).fill(value);
  await tab.getByLabel(question.prompt, { exact: true }).press("Enter");
}

async function predict(tab, text) {
  await tab.getByLabel("In your own words, why is this happening?").fill(text);
  await tab.getByLabel("Fairly sure").check();
  await tab.getByRole("button", { name: "Save my prediction" }).click();
}

test("a case from the brief to investigated, with wrong turns and a reload", async () => {
  const { questions, hints } = read(`${FIRST}/lab.json`);
  const [size, version, cause, prevention] = questions;
  const { context, tab, errors } = await open(browser, `/labs/${FIRST}`);
  await tab.getByRole("link", { name: "Investigate now" }).click();
  await tab.getByRole("region", { name: "The brief" }).waitFor();
  await check(tab, "case-1-brief");

  // Look around, and find something.
  await tab.getByRole("button", { name: "Files in /backups" }).click();
  assert.match(await tab.getByRole("region", { name: "Files in /backups" }).innerText(), /orders-\d+T\d+Z\.dump/);
  await tab.getByRole("button", { name: "backup/backup.sh" }).click();
  await tab.getByRole("searchbox", { name: "Find" }).fill("pg_dump");
  await tab.locator("mark").first().waitFor();
  await check(tab, "case-2-evidence");

  // The options wait for a prediction.
  assert.equal(await tab.getByText(right(cause).text).count(), 0);
  await answerEvidence(tab, FIRST, size, "4096");
  await tab.getByText("“4096” is not it.").waitFor();
  await answerEvidence(tab, FIRST, size, expected(FIRST, size));
  await tab.getByText(shown(size.explanation)).waitFor();
  await answerEvidence(tab, FIRST, version, expected(FIRST, version));
  await tab.getByText(shown(version.explanation)).waitFor();
  await tab.getByLabel("Your notes").fill("empty files");
  await predict(tab, "The disk is full");

  const wrong = cause.options.find((option) => !option.correct);
  await choose(tab, cause, wrong);
  await tab.getByText(shown(wrong.feedback)).waitFor();
  await tab.getByRole("button", { name: "Give me a hint" }).click();
  await tab.getByText(shown(hints[0])).waitFor();
  await check(tab, "case-3-cause");

  await tab.reload({ waitUntil: "networkidle" });
  await tab.getByText("The disk is full", { exact: true }).waitFor();
  assert.equal(await tab.getByLabel("Your notes").inputValue(), "empty files");
  await choose(tab, cause, right(cause));
  await tab.getByText(shown(cause.explanation)).waitFor();
  await choose(tab, prevention, right(prevention));

  await tab.getByRole("heading", { name: "Investigated, with hints" }).waitFor();
  await tab.getByText("On try 2, with 1 hint").waitFor();
  await tab.getByText("Show the change").first().click();
  await tab.locator(".diff .added").first().waitFor();
  await tab.getByText("Read the post-mortem").click();
  await check(tab, "case-4-review");
  // Nothing on the website says that a system was repaired.
  assert.doesNotMatch(await tab.locator("main").innerText(), /\b(you fixed|lab passed|solved)\b/i);

  await tab.goto(`${BASE}/`, { waitUntil: "networkidle" });
  await tab.locator(".row", { hasText: "Backups that never ran" }).getByText("Investigated", { exact: true }).waitFor();
  assert.deepEqual(errors, []);
  await context.close();
});

test("answers can be shown, and the case says so", async () => {
  const { context, tab } = await open(browser, url(FIRST));
  const { questions } = read(`${FIRST}/lab.json`);
  for (const question of questions.filter((q) => q.stage === "evidence")) {
    await answerEvidence(tab, FIRST, question, "no idea");
    await tab.locator("form.value", { hasText: question.prompt }).getByRole("button", { name: "Show the answer" }).click();
  }
  await predict(tab, "no idea");
  for (const question of questions.filter((q) => q.stage !== "evidence")) await choose(tab, question, right(question));
  await tab.getByRole("heading", { name: "Investigated, after seeing an answer" }).waitFor();
  await tab.getByRole("button", { name: "Investigate it again" }).click();
  await tab.getByRole("button", { name: "Start again" }).click();
  await tab.getByLabel("In your own words, why is this happening?").waitFor();
  await context.close();
});

test("a case works when the browser stores nothing", async () => {
  const { context, tab, errors } = await open(browser, url(FIRST), {
    before: (page) => page.addInitScript(() => Object.defineProperty(window, "localStorage", { get() { throw new DOMException("blocked", "SecurityError"); } })),
  });
  await predict(tab, "kept while the page is open");
  await tab.getByText("kept while the page is open").waitFor();
  assert.deepEqual(errors, []);
  await context.close();
});

test("the evidence can be used by keyboard", async () => {
  const { context, tab } = await open(browser, url(FIRST));
  await tab.getByRole("button", { name: "Version of pg_dump" }).focus();
  await tab.keyboard.press("Enter");
  await tab.getByRole("region", { name: "Version of pg_dump" }).waitFor();
  await context.close();
});

for (const id of cases) {
  test(`${id}: every recorded answer is accepted, and every view fits`, async () => {
    const { questions, title } = read(`${id}/lab.json`);
    const { context, tab, errors } = await open(browser, url(id));
    assert.equal(await tab.title(), `Investigate: ${title} | Refault`);
    // Every exhibit and file opens, also in the narrow layout's list.
    for (const button of await tab.locator(".desk-list button").all()) {
      await button.click();
      assert.equal(await tab.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth), 0);
    }
    for (const question of questions.filter((q) => q.stage === "evidence")) {
      await answerEvidence(tab, id, question, expected(id, question));
      await tab.getByText(shown(question.explanation)).waitFor();
    }
    await predict(tab, "a prediction");
    for (const question of questions.filter((q) => q.stage !== "evidence")) {
      await choose(tab, question, right(question));
      await tab.getByText(shown(question.explanation)).waitFor();
    }
    await tab.getByRole("heading", { name: "Investigated", exact: true }).waitFor();
    await tab.getByText("Show the change").first().click();
    await check(tab, `case-${id}`);
    assert.deepEqual(errors, []);
    await context.close();
  });
}
