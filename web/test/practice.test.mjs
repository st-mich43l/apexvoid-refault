// Interview practice, used as a learner would, against a running site.
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import test, { after, before } from "node:test";
import { chromium } from "playwright-core";
import { check, open } from "./browser.mjs";

const ROOT = new URL("../../", import.meta.url);
const systems = JSON.parse(readFileSync(new URL("interviews/systems.json", ROOT), "utf8"));
const roles = JSON.parse(readFileSync(new URL("interviews/roles.json", ROOT), "utf8"));
const examples = systems.mid.questions.flatMap((q) => Object.values(q.examples));

let browser;
before(async () => (browser = await chromium.launch({ channel: "chrome" })));
after(() => browser.close());

const button = (tab, name) => tab.getByRole("button", { name, exact: true });
const notes = (tab) => tab.getByLabel("Your answer");
const seconds = async (tab) => {
  const [minutes, rest] = (await tab.locator(".room-time").textContent()).split(":");
  return Number(minutes) * 60 + Number(rest);
};

test("a Mid systems round, with a reload in the middle and a downloaded report", async () => {
  const fetched = []; // The text of every script the page has asked for.
  const { context, tab, errors } = await open(browser, "/interview", {
    before: (page) => page.on("response", async (response) => response.url().endsWith(".js") && fetched.push(await response.text().catch(() => ""))),
  });
  const shown = () => examples.filter((text) => fetched.some((script) => script.includes(text.replaceAll('"', '\\"')) || script.includes(text)));

  await check(tab, "interview-1-setup");
  assert.equal(shown().length, 0, "examples arrived with the setup page");
  await button(tab, "Start the interview").click();
  await tab.getByText("Question 1 of 5").waitFor();
  await check(tab, "interview-2-question");

  // Nothing of the written examples is on the page or downloaded before an answer.
  assert.equal(shown().length, 0, "examples arrived with the questions");
  assert.equal(await button(tab, "Done answering").isDisabled(), true, "an empty answer");
  await notes(tab).fill("I would look at what the system says before I change anything.");
  await button(tab, "Done answering").click();
  await tab.getByLabel(/^Follow-up:/).first().fill("And then I would check it.");
  await check(tab, "interview-3-follow-up");
  assert.equal(shown().length, 0, "examples arrived before they were asked for");
  await button(tab, "Show the examples").click();
  await tab.getByText("What a listener would hear").waitFor();
  assert.ok(shown().length > 0);
  await tab.getByRole("radio", { name: "Good", exact: true }).check();
  await check(tab, "interview-4-examples");
  await button(tab, "Next question").click();

  // A reload in the middle of the second answer loses nothing, and the clock goes on.
  await notes(tab).fill("Half a thought");
  await tab.waitForTimeout(1500);
  const before = await seconds(tab);
  await tab.reload({ waitUntil: "networkidle" });
  await tab.getByText("Question 2 of 5").waitFor();
  assert.equal(await notes(tab).inputValue(), "Half a thought");
  assert.ok((await seconds(tab)) <= before, "the clock started again");

  // A pause stops the clock and survives a reload too.
  await button(tab, "Pause").click();
  const paused = await seconds(tab);
  await tab.reload({ waitUntil: "networkidle" });
  await tab.waitForTimeout(2200);
  assert.equal(await seconds(tab), paused);
  assert.equal(await notes(tab).isDisabled(), true);
  await check(tab, "interview-5-paused");
  await button(tab, "Resume").click();

  await button(tab, "Done answering").click();
  await button(tab, "Show the examples").click();
  await button(tab, "Next question").click();
  await button(tab, "Skip").click();
  await tab.getByText("You skipped this one").waitFor();
  await button(tab, "Next question").click();

  await button(tab, "Finish and review").click();
  await check(tab, "interview-6-finish-early");
  await button(tab, "Finish").click();
  await tab.getByRole("heading", { name: "Your interview report" }).waitFor();
  await tab.getByText("You answered 2 of 5.").waitFor();
  await tab.getByText("These ratings are your own").waitFor();
  await tab.getByText("To reach strong").waitFor();
  await check(tab, "interview-7-report");

  const [download] = await Promise.all([tab.waitForEvent("download"), button(tab, "Download Markdown").click()]);
  const report = readFileSync(await download.path(), "utf8");
  for (const part of ["# Interview report", "Mid, systems questions", "Pauses: 1.", "> I would look at what the system says", "> And then I would check it.", "> Half a thought", ": good", ": not answered", "These ratings are your own"]) {
    assert.ok(report.includes(part), `the report is missing ${part}`);
  }
  assert.doesNotMatch(report, /passed|completed|would be hired/i);

  // The report has an address of its own, and the setup page lists it.
  await tab.reload({ waitUntil: "networkidle" });
  await tab.getByRole("heading", { name: "Your interview report" }).waitFor();
  await tab.getByRole("link", { name: "New interview" }).click();
  await tab.getByRole("link", { name: "Open the report" }).waitFor();

  await button(tab, "Delete my practice data").click();
  await check(tab, "interview-8-delete");
  await button(tab, "Delete it").click();
  await tab.getByText("Your practice data is deleted.").waitFor();
  assert.equal(await tab.evaluate(() => localStorage.length), 0);
  assert.equal(await tab.getByRole("link", { name: "Open the report" }).count(), 0);
  assert.deepEqual(errors, []);
  await context.close();
});

test("when the time ends, the learner chooses, and no note is lost", async () => {
  const { context, tab, errors } = await open(browser, "/interview", { before: (page) => page.clock.install() });
  await button(tab, "Start the interview").click();
  await notes(tab).fill("Written just before the end");
  await tab.clock.fastForward("31:00");
  await tab.getByText("The time is over.").waitFor();
  assert.equal(await notes(tab).inputValue(), "Written just before the end");
  await check(tab, "interview-9-time-over");

  await button(tab, "Done answering").click();
  await button(tab, "Show the examples").click();
  await button(tab, "Next question").click();
  // The next question waits for the choice.
  assert.equal(await notes(tab).count(), 0);
  await button(tab, "Continue without the clock").click();
  await tab.getByText("Question 2 of 5").waitFor();
  await tab.getByText("used, without the clock").waitFor();
  assert.deepEqual(errors, []);
  await context.close();
});

test("a design review warns first, lets the learner choose, and follows a role", async () => {
  const { context, tab, errors } = await open(browser, "/interview");
  const platform = roles.find((role) => role.id === "platform");
  await tab.getByLabel("A role (optional)").selectOption("platform");
  await tab.getByRole("radio", { name: /Design review/ }).check();
  await button(tab, "Choose the lab").click();
  await tab.getByText("This reveals what caused an outage").waitFor();
  const choices = await tab.getByLabel("Or choose another lab").locator("option").evaluateAll((all) => all.map((o) => o.value));
  assert.ok(choices.length > 1);
  assert.ok(choices.every((id) => platform.labs.includes(id)), `not on the path: ${choices}`);
  await check(tab, "interview-10-warning");
  const material = JSON.parse(readFileSync(new URL(`labs/${choices[1]}/interview.json`, ROOT), "utf8"));
  assert.equal(await tab.getByText(material.designReview.mid.opening).count(), 0, "the task was shown before the choice");
  await tab.getByLabel("Or choose another lab").selectOption(choices[1]);
  await button(tab, "Start, and reveal it").click();
  await tab.getByText(material.designReview.mid.opening).waitFor();
  await tab.getByText("Numbers to reason with").waitFor();
  await check(tab, "interview-11-design-review");
  await button(tab, "Finish and review").click();
  await button(tab, "Finish").click();
  await tab.getByText("Path: Platform Engineer.").waitFor();
  assert.deepEqual(errors, []);
  await context.close();
});

test("everything needed to start is in one screen, and on a phone the button stays", async () => {
  const { context, tab, errors } = await open(browser, "/interview", { width: 1440 });
  const inWindow = async (locator, height) => {
    const box = await locator.boundingBox();
    return box !== null && box.y >= 0 && box.y + box.height <= height;
  };
  for (const name of ["Your level", "The round"]) assert.ok(await inWindow(tab.getByRole("group", { name }), 900), `${name} is below the screen`);
  assert.ok(await inWindow(tab.getByLabel("A role (optional)"), 900));
  assert.ok(await inWindow(button(tab, "Start the interview"), 900));

  await tab.setViewportSize({ width: 390, height: 844 });
  for (const scroll of [0, 600, 100000]) {
    await tab.evaluate((to) => window.scrollTo(0, to), scroll);
    assert.ok(await inWindow(button(tab, "Start the interview"), 844), `the button is out of sight after scrolling ${scroll}`);
  }
  // The warning of a design review takes the button's place, and is brought into view.
  await tab.getByRole("radio", { name: /Design review/ }).check();
  await button(tab, "Choose the lab").click();
  assert.ok(await inWindow(tab.getByRole("heading", { name: "This reveals what caused an outage" }), 844));
  assert.deepEqual(errors, []);
  await context.close();
});

test("an interview in progress has one header of its own", async () => {
  const { context, tab, errors } = await open(browser, "/interview");
  await button(tab, "Start the interview").click();
  await tab.getByText("Question 1 of 5").waitFor();
  assert.equal(await tab.getByRole("navigation", { name: "Main" }).isVisible(), false);
  await tab.getByRole("link", { name: "Labs", exact: true }).click();
  await tab.getByRole("navigation", { name: "Main" }).waitFor();
  assert.deepEqual(errors, []);
  await context.close();
});

test("rounds that need a system show the command that works", async () => {
  const { context, tab, errors } = await open(browser, "/interview");
  await tab.getByRole("radio", { name: /Troubleshooting/ }).check();
  await tab.getByText("refault interview --level mid --round troubleshooting").waitFor();
  await tab.getByLabel("A role (optional)").selectOption("sre");
  await tab.getByText("refault interview --role sre --level mid --round troubleshooting").waitFor();
  await check(tab, "interview-12-on-your-computer");
  // No lab on the DevOps path has a code change round, so the role is left out.
  await tab.getByLabel("A role (optional)").selectOption("devops");
  await tab.getByRole("radio", { name: /Code change/ }).check();
  await tab.getByText("No lab on the DevOps Engineer path has this round").waitFor();
  await tab.getByText("refault interview --level mid --round code-change").waitFor();
  await tab.getByRole("radio", { name: /^Staff/ }).check();
  await tab.getByText("This round is not offered at Staff").waitFor();
  assert.deepEqual(errors, []);
  await context.close();
});

test("blocked storage still lets a round be practised", async () => {
  const { context, tab, errors } = await open(browser, "/interview", {
    before: (page) => page.addInitScript(() => Object.defineProperty(window, "localStorage", { get: () => { throw new DOMException("blocked", "SecurityError"); } })),
  });
  await tab.getByText("Your browser does not let this page store anything").waitFor();
  await check(tab, "interview-13-blocked-storage");
  await button(tab, "Start the interview").click();
  await notes(tab).fill("Kept in memory");
  await button(tab, "Done answering").click();
  await button(tab, "Finish and review").click();
  await button(tab, "Finish").click();
  await tab.getByText("You answered 1 of 5.").waitFor();
  assert.deepEqual(errors, []);
  await context.close();
});

for (const [name, saved] of [["broken saved data", "{not json"], ["data from another version", JSON.stringify({ interviews: [] })]]) {
  test(`${name} is kept aside and the page works`, async () => {
    const { context, tab, errors } = await open(browser, "/interview", {
      before: (page) => page.addInitScript((text) => {
        if (!sessionStorage.getItem("seeded")) localStorage.setItem("refault.practice", text);
        sessionStorage.setItem("seeded", "yes");
      }, saved),
    });
    await tab.getByText("Earlier saved data could not be read").waitFor();
    const [download] = await Promise.all([tab.waitForEvent("download"), button(tab, "Download the old data").click()]);
    assert.equal(readFileSync(await download.path(), "utf8"), saved);
    await button(tab, "Start the interview").click();
    await tab.getByText("Question 1 of 5").waitFor();
    assert.deepEqual(errors, []);
    await context.close();
  });
}
