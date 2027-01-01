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

/** Opens the explanation of an answered question, and waits for it. */
async function why(tab, question) {
  await tab.locator(".q.done", { hasText: question.prompt }).getByText("Why", { exact: true }).click();
  await tab.getByText(shown(question.explanation)).waitFor();
}

/** Goes on from a finished step. */
const onward = (tab, name) => tab.getByRole("button", { name }).click();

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
  await why(tab, size);
  await answerEvidence(tab, FIRST, version, expected(FIRST, version));
  await why(tab, version);
  await tab.getByLabel("Your notes").fill("empty files");
  await onward(tab, "Next: your prediction");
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
  await why(tab, cause);
  await onward(tab, "Next: how to catch it earlier");
  await choose(tab, prevention, right(prevention));
  await onward(tab, "See the review");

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
  const [cause, prevention] = questions.filter((q) => q.stage !== "evidence");
  await onward(tab, "Next: your prediction");
  await predict(tab, "no idea");
  await choose(tab, cause, right(cause));
  await onward(tab, "Next: how to catch it earlier");
  await choose(tab, prevention, right(prevention));
  await onward(tab, "See the review");
  await tab.getByRole("heading", { name: "Investigated, after seeing an answer" }).waitFor();
  await tab.getByRole("button", { name: "Investigate it again" }).click();
  await tab.getByRole("button", { name: "Start again" }).click();
  await tab.getByLabel(questions[0].prompt, { exact: true }).waitFor();
  await context.close();
});

test("a case works when the browser stores nothing", async () => {
  const { context, tab, errors } = await open(browser, url(FIRST), {
    before: (page) => page.addInitScript(() => Object.defineProperty(window, "localStorage", { get() { throw new DOMException("blocked", "SecurityError"); } })),
  });
  await onward(tab, "Predict before answering");
  await predict(tab, "kept while the page is open");
  await tab.getByText("kept while the page is open").waitFor();
  assert.deepEqual(errors, []);
  await context.close();
});

test("the evidence can be used by keyboard", async () => {
  const { context, tab } = await open(browser, url(FIRST));
  await tab.getByRole("button", { name: "Version of pg_dump", exact: true }).focus();
  await tab.keyboard.press("Enter");
  await tab.getByRole("region", { name: "Version of pg_dump" }).waitFor();
  await context.close();
});

// Three evidence questions, and a log in which every line names its container.
const LONG = "retries-that-made-it-worse";

test("one question at a time, and the later ones in any order", async () => {
  const [one, two, three] = read(`${LONG}/lab.json`).questions;
  const { context, tab, errors } = await open(browser, url(LONG));
  const field = (question) => tab.getByRole("textbox", { name: question.prompt });
  const later = (question) => tab.locator(".q.later").getByRole("button", { name: question.prompt });

  assert.equal(await field(one).count(), 1);
  assert.equal(await tab.locator(".case-ask .check-field").count(), 1);
  assert.equal(await later(two).count(), 1);
  await later(three).click();
  assert.ok(await field(three).evaluate((input) => input === document.activeElement), "the chosen question has no focus");
  await answerEvidence(tab, LONG, three, expected(LONG, three));

  // The finished one is one line with its answer, and the first open one comes next.
  const done = tab.locator(".q.done", { hasText: three.prompt });
  assert.match(await done.innerText(), new RegExp(`\\b${expected(LONG, three)}\\b`));
  assert.equal(await tab.getByText(shown(three.explanation)).isVisible(), false, "the explanation was not asked for");
  assert.ok(await field(one).evaluate((input) => input === document.activeElement), "the focus did not move on");
  assert.equal(await later(two).count(), 1);
  assert.deepEqual(errors, []);
  await context.close();
});

test("the steps show where the learner is and lead back", async () => {
  const { questions } = read(`${FIRST}/lab.json`);
  const { context, tab } = await open(browser, url(FIRST));
  const steps = tab.getByRole("list", { name: "Steps" });
  const here = () => steps.locator("[aria-current=step]").innerText();

  assert.match(await here(), /Evidence/);
  assert.equal(await steps.getByRole("button", { name: /Cause/ }).count(), 0, "the cause is not open yet");
  await onward(tab, "Predict before answering");
  await predict(tab, "a guess at it");
  assert.match(await here(), /Cause/);
  await steps.getByRole("button", { name: /Prediction, done/ }).click();
  await tab.locator("blockquote", { hasText: "a guess at it" }).waitFor();
  await steps.getByRole("button", { name: /Evidence/ }).click();
  await tab.getByLabel(questions[0].prompt, { exact: true }).waitFor();
  await context.close();
});

test("a log reads easily and copies as recorded", async () => {
  const recorded = read(`${LONG}/recording.json`).outputs.counts.output.replace(/\n$/, "");
  const { context, tab, errors } = await open(browser, url(LONG));
  await context.grantPermissions(["clipboard-read", "clipboard-write"]);
  await tab.getByRole("button", { name: "Log of the counts service" }).click();
  const log = tab.getByRole("region", { name: "Log of the counts service" });
  const shownText = await log.innerText();
  assert.doesNotMatch(shownText, /counts-1|\| /, "the container's name is still shown");
  assert.equal(await log.locator(".time").count(), recorded.split("\n").length);

  const wrap = tab.getByRole("button", { name: "Wrap lines" });
  const wider = () => log.evaluate((pane) => pane.scrollWidth > pane.clientWidth);
  assert.equal(await wrap.getAttribute("aria-pressed"), "true");
  assert.equal(await wider(), false);
  await wrap.click();
  assert.equal(await wider(), true);

  await log.locator("pre").evaluate((pre) => getSelection().selectAllChildren(pre));
  await tab.keyboard.press("Control+C");
  assert.equal(await tab.evaluate(() => navigator.clipboard.readText()), recorded);
  assert.deepEqual(errors, []);
  await context.close();
});

test("a wide screen does not scroll, and a low one does", async () => {
  const { context, tab } = await open(browser, url(LONG));
  const scrolls = () => tab.evaluate(() => document.documentElement.scrollHeight > innerHeight);
  await tab.getByRole("button", { name: "Log of the counts service" }).click();
  assert.equal(await scrolls(), false, "the page scrolls at 900px high");
  await tab.setViewportSize({ width: 1360, height: 500 });
  assert.equal(await scrolls(), true, "a low window cannot be scrolled");
  await context.close();
});

test("on a phone a bar turns between evidence and questions, and each side keeps its place", async () => {
  const { context, tab, errors } = await open(browser, url(LONG), { width: 390 });
  const bar = tab.getByRole("group", { name: "Show" });
  const turn = (name) => bar.getByRole("button", { name }).click();
  const evidence = tab.getByRole("region", { name: "Evidence" });
  const questions = tab.getByRole("region", { name: "Questions" });

  // A new case starts with the brief.
  assert.equal(await evidence.isVisible(), true);
  assert.equal(await questions.isVisible(), false);
  await tab.getByRole("combobox", { name: "What to look at" }).selectOption({ label: "Log of the counts service" });
  const pane = tab.getByRole("region", { name: "Log of the counts service" });
  await pane.evaluate((element) => (element.scrollTop = 60));

  await turn(/^Questions/);
  assert.equal(await evidence.isVisible(), false);
  assert.match(await bar.getByRole("button", { name: /^Questions/ }).innerText(), /0 of 3/);
  const list = tab.locator(".case-ask-scroll");
  await list.evaluate((element) => (element.scrollTop = 40));
  await turn("Evidence");
  assert.equal(await pane.evaluate((element) => element.scrollTop), 60);
  await turn(/^Questions/);
  assert.equal(await list.evaluate((element) => element.scrollTop), await list.evaluate((element) => Math.min(40, element.scrollHeight - element.clientHeight)));

  // On the narrowest screen nothing is cut off at the side.
  await tab.setViewportSize({ width: 320, height: 640 });
  assert.equal(await list.evaluate((element) => element.scrollWidth - element.clientWidth), 0);
  await tab.setViewportSize({ width: 390, height: 900 });

  const box = await bar.boundingBox();
  assert.ok(box.y + box.height <= 900 && box.height >= 44, `the bar is out of the window: ${JSON.stringify(box)}`);
  assert.equal(await tab.evaluate(() => document.documentElement.scrollHeight > innerHeight), false);
  assert.deepEqual(errors, []);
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
      await why(tab, question);
    }
    await onward(tab, "Next: your prediction");
    await predict(tab, "a prediction");
    for (const question of questions.filter((q) => q.stage !== "evidence")) {
      await choose(tab, question, right(question));
      await why(tab, question);
      await onward(tab, question.stage === "cause" ? "Next: how to catch it earlier" : "See the review");
    }
    await tab.getByRole("heading", { name: "Investigated", exact: true }).waitFor();
    await tab.getByText("Show the change").first().click();
    await check(tab, `case-${id}`);
    assert.deepEqual(errors, []);
    await context.close();
  });
}
