// The case on the website, investigated as a learner would, against a running site.
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import test, { after, before } from "node:test";
import { chromium } from "playwright-core";
import { check, open } from "./browser.mjs";

const ID = "backups-that-never-ran";
const PAGE = `/labs/${ID}/investigate`;
const LAB = new URL(`../../labs/${ID}/`, import.meta.url);
const json = (name) => JSON.parse(readFileSync(new URL(name, LAB), "utf8"));
const lab = json("lab.json");
const recording = json("case/recording.json");
const question = (id) => lab.questions.find((one) => one.id === id);
const option = (id, chosen) => question(id).options.find((one) => one.id === chosen);

let browser;
before(async () => (browser = await chromium.launch({ channel: "chrome" })));
after(() => browser.close());

const button = (tab, name) => tab.getByRole("button", { name, exact: true });
const item = (tab, name) => tab.getByRole("button", { name: new RegExp(`${name}\\s*(Looked at)?$`) });
const step = (tab, name) => tab.getByRole("region", { name });
/** The form or block of one question, found by its prompt. */
const asked = (tab, id) => tab.locator(".question").filter({ hasText: question(id).prompt });

/** Everything of the lab that the page has asked for so far. */
function watch() {
  const fetched = [];
  const has = (text) => fetched.some((script) => script.replaceAll("\\", "").includes(text.replaceAll("\\", "")));
  return { has, before: (page) => page.on("response", async (response) => response.url().endsWith(".js") && fetched.push(await response.text().catch(() => ""))) };
}

test("a case from the brief to Investigated, with one wrong prediction", async () => {
  const seen = watch();
  const { context, tab, errors } = await open(browser, `/labs/${ID}`, { before: seen.before });
  const investigate = tab.getByRole("link", { name: "Investigate now" });
  const install = tab.getByRole("heading", { name: "Work on this lab" });
  assert.ok((await investigate.boundingBox()).y < (await install.boundingBox()).y, "the button is below the install steps");
  await check(tab, "case-0-lab-page");
  await investigate.click();
  await tab.getByRole("heading", { name: `Investigate: ${lab.title}` }).waitFor();

  await tab.getByText("Tomorrow morning the team moves the database").waitFor();
  const reason = lab.solution[0].why;
  const wrong = option("cause", "disk");
  for (const text of ["server version mismatch", wrong.text, wrong.feedback, lab.hints[0], reason]) {
    assert.ok(!seen.has(text), `arrived with the page: ${text}`);
  }
  await check(tab, "case-1-brief-and-evidence");

  // Evidence, including something that does not help.
  for (const name of ["Log of the database service", "Files in /backups", "Version of the database server"]) await item(tab, name).click();
  await tab.getByText("ls -l /backups").waitFor();
  await tab.getByText("earlier lines are left out").waitFor();
  await tab.getByText("Recorded from the running lab, ").first().waitFor();
  assert.ok(!seen.has("server version mismatch"), "output arrived before it was opened");
  await item(tab, "Temporary files of the backup container").click();
  await tab.getByText("aborting because of server version mismatch").waitFor();
  await item(tab, "backup/backup.sh").click();
  await item(tab, "Version of pg_dump in the backup container").click();
  await item(tab, "Version of pg_dump in the backup container").click(); // And closed again.
  assert.equal(await item(tab, "Version of pg_dump in the backup container").getAttribute("aria-expanded"), "false");
  await check(tab, "case-2-evidence-open");

  // The questions on the evidence: the value of the same recording is right.
  const size = asked(tab, "dump-size");
  await size.getByRole("textbox").fill("4096");
  await size.getByRole("textbox").press("Enter");
  await size.getByText("Not that.").waitFor();
  await size.getByRole("textbox").fill(recording.expected["dump-size"]);
  await button(size, "Check the answer").click();
  await size.getByText("Right.").waitFor();
  const version = asked(tab, "pg-dump-version");
  await version.getByRole("textbox").fill(recording.expected["pg-dump-version"]);
  await button(version, "Check the answer").click();
  await version.getByText("Right.").waitFor();
  await check(tab, "case-3-evidence-answers");

  // The causes stay closed until a prediction, which needs how sure.
  await tab.getByText("The options open when you have saved a prediction.").first().waitFor();
  assert.ok(!seen.has(wrong.text), "options arrived before the prediction");
  const predict = step(tab, "4. Predict the cause");
  await predict.getByRole("textbox").fill("The disk is full, so the dumps are empty.");
  await button(predict, "Save my prediction").click();
  await predict.getByText("say how sure you are").waitFor();
  await predict.getByRole("radio", { name: /^Very sure/ }).check();
  await check(tab, "case-4-prediction");
  await button(predict, "Save my prediction").click();
  await predict.getByText("How sure you were: very sure.").waitFor();

  const cause = asked(tab, "cause");
  await cause.getByRole("radio", { name: wrong.text }).check();
  assert.ok(!seen.has(wrong.feedback), "feedback arrived before the choice was checked");
  await button(cause, "Check this choice").click();
  await cause.getByText("Not this one.").waitFor();
  await cause.getByText(wrong.feedback).waitFor();
  assert.ok(!seen.has(lab.hints[0]), "hints arrived before one was asked for");
  await button(tab, "Ask for a hint").click();
  await tab.getByText(`Hint 1 of ${lab.hints.length}.`).waitFor();
  await check(tab, "case-5-wrong-cause");

  // A reload keeps the answers and the feedback.
  await tab.reload({ waitUntil: "networkidle" });
  await asked(tab, "cause").getByText(wrong.feedback).waitFor();
  await tab.getByText(`Hint 1 of ${lab.hints.length}.`).waitFor();
  assert.equal(await asked(tab, "dump-size").getByRole("textbox").inputValue(), recording.expected["dump-size"]);

  await cause.getByRole("radio", { name: option("cause", "version").text }).check();
  await button(cause, "Check this choice").click();
  await cause.getByText("Right.").waitFor();
  await cause.getByText(question("cause").explanation).waitFor();
  await check(tab, "case-6-cause-found");

  await tab.getByText("These open when you have saved a prediction").waitFor();
  assert.ok(!seen.has(reason), "the fix arrived before the prevention question");
  const prevention = asked(tab, "prevention");
  await prevention.getByRole("radio", { name: option("prevention", "fresh-backup").text }).check();
  await button(prevention, "Check this choice").click();
  await prevention.getByText("Right.").waitFor();
  await check(tab, "case-7-prevention");

  assert.equal(await tab.getByRole("heading", { name: "Investigated", exact: true }).count(), 0);
  await button(tab, "Read the post-mortem and the fix").click();
  await tab.getByRole("heading", { name: "What happened at GitLab" }).waitFor();
  for (const change of lab.solution) {
    await tab.getByRole("heading", { name: change.file, exact: true }).waitFor();
    await tab.getByText(change.why).waitFor();
  }
  await tab.getByRole("heading", { name: "Investigated", exact: true }).waitFor();
  await tab.getByText("You have not fixed it").waitFor();
  await tab.getByText(`refault start ${ID}`).waitFor();
  await tab.getByRole("row", { name: "The cause Found after another choice" }).waitFor();
  await tab.getByRole("row", { name: "How sure you said you were Very sure" }).waitFor();
  assert.doesNotMatch(await tab.locator(".case-end").innerText(), /score|would be hired|you passed|completed/i);
  await check(tab, "case-8-investigated");

  await tab.reload({ waitUntil: "networkidle" });
  await tab.getByRole("heading", { name: "Investigated", exact: true }).waitFor();
  await button(tab, "Investigate again from the start").click();
  await button(tab, "Remove and start again").click();
  await tab.getByText("These open when you have saved a prediction").waitFor();
  assert.equal(await asked(tab, "dump-size").getByRole("textbox").inputValue(), "");
  assert.equal(await tab.getByRole("heading", { name: "Investigated", exact: true }).count(), 0);
  assert.deepEqual(errors, []);
  await context.close();
});

test("answers that are asked for are shown, and said to be shown", async () => {
  const { context, tab, errors } = await open(browser, PAGE);
  for (const id of ["dump-size", "pg-dump-version"]) {
    await button(asked(tab, id), "Show the answer").click();
    await asked(tab, id).getByText("Shown, not found.").waitFor();
  }
  const predict = step(tab, "4. Predict the cause");
  await predict.getByRole("textbox").fill("No idea yet.");
  await predict.getByRole("radio", { name: /^Not sure/ }).check();
  await button(predict, "Save my prediction").click();
  for (const id of ["cause", "prevention"]) {
    await button(asked(tab, id), "Show the answer").click();
    await asked(tab, id).getByText("Shown, not found.").waitFor();
  }
  await button(tab, "Read the post-mortem and the fix").click();
  await tab.getByRole("row", { name: "The cause Shown, not found" }).waitFor();
  await tab.getByRole("row", { name: "Questions on the evidence 0 of 2 found, 2 shown" }).waitFor();
  assert.deepEqual(errors, []);
  await context.close();
});

test("blocked storage still lets a case be investigated", async () => {
  const { context, tab, errors } = await open(browser, PAGE, {
    before: (page) => page.addInitScript(() => Object.defineProperty(window, "localStorage", { get: () => { throw new DOMException("blocked", "SecurityError"); } })),
  });
  await tab.getByText("Your browser does not let this page store anything").waitFor();
  const size = asked(tab, "dump-size");
  await size.getByRole("textbox").fill(recording.expected["dump-size"]);
  await button(size, "Check the answer").click();
  await size.getByText("Right.").waitFor();
  await check(tab, "case-9-blocked-storage");
  assert.deepEqual(errors, []);
  await context.close();
});

for (const [name, saved] of [["broken saved data", "{not json"], ["a case saved in another shape", JSON.stringify({ version: 1, interviews: [], cases: { [ID]: { done: true } } })]]) {
  test(`${name} is kept aside and the case works`, async () => {
    const { context, tab, errors } = await open(browser, PAGE, { before: (page) => page.addInitScript((text) => localStorage.setItem("refault.practice", text), saved) });
    await tab.getByText("Earlier saved data could not be read").waitFor();
    await item(tab, "Files in /backups").click();
    await tab.getByText("ls -l /backups").waitFor();
    assert.deepEqual(errors, []);
    await context.close();
  });
}

test("the design review warning offers the case first", async () => {
  const { context, tab, errors } = await open(browser, "/interview");
  await tab.getByRole("radio", { name: /Design review/ }).check();
  await button(tab, "Choose the lab").click();
  await tab.getByLabel("Or choose another lab").selectOption(ID);
  await tab.getByText("Investigate this case first").waitFor();
  await tab.getByRole("link", { name: "work out the cause from the recorded evidence" }).click();
  await tab.getByRole("heading", { name: `Investigate: ${lab.title}` }).waitFor();
  assert.deepEqual(errors, []);
  await context.close();
});
