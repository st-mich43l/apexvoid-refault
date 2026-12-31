// Fixes a real lab in Google Chrome against `refault ui` and real Docker, as a
// learner would. It builds the binary, uses a home folder of its own, and removes
// the lab's containers and data afterwards. It starts and removes the Compose
// project refault-backups-that-never-ran, so do not run it beside a real one.
import assert from "node:assert/strict";
import { execFileSync, spawn } from "node:child_process";
import { mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test, { after, before } from "node:test";
import { fileURLToPath } from "node:url";
import { chromium } from "playwright-core";
import { check } from "./browser.mjs";

const REPO = fileURLToPath(new URL("../..", import.meta.url));
const LAB = "backups-that-never-ran";
const PROJECT = `refault-${LAB}`;
const lab = JSON.parse(readFileSync(join(REPO, "labs", LAB, "lab.json"), "utf8"));
const file = (kind, name) => readFileSync(join(REPO, "labs", LAB, kind, name), "utf8");

const work = mkdtempSync(join(tmpdir(), "refault-ui-test-"));
const home = join(work, "home");
const binary = join(work, "refault");

let browser;
const servers = [];

/** Runs `refault ui` and returns the address it prints. */
function serve(env = {}) {
  const server = spawn(binary, ["ui", "--no-open"], { env: { ...process.env, REFAULT_HOME: home, ...env } });
  servers.push(server);
  server.said = "";
  return new Promise((resolve, reject) => {
    for (const stream of [server.stdout, server.stderr]) {
      stream.on("data", (chunk) => {
        server.said += chunk;
        const address = server.said.match(/http:\/\/127\.0\.0\.1:\d+\/\S*/);
        if (address) resolve({ server, address: address[0] });
      });
    }
    server.on("exit", () => reject(new Error(`refault ui stopped: ${server.said}`)));
  });
}

async function visit(address) {
  const context = await browser.newContext({ viewport: { width: 1360, height: 900 }, reducedMotion: "reduce" }) // No colour is caught halfway through a fade.;
  const tab = await context.newPage();
  tab.setDefaultTimeout(15000);
  const errors = []; // The Content-Security-Policy reports what it blocks here.
  // A refusal that the page expects, such as a consent question, is logged by
  // the browser as a failed resource.
  tab.on("console", (message) => message.type() === "error" && !message.text().startsWith("Failed to load resource") && errors.push(message.text()));
  tab.on("pageerror", (error) => errors.push(error.message));
  await tab.goto(address, { waitUntil: "networkidle" });
  await tab.evaluate(() => document.fonts.ready);
  return { context, tab, errors };
}

const compose = (...args) => execFileSync("docker", ["compose", "-p", PROJECT, "-f", join(home, "labs", LAB, "compose.yaml"), ...args], { encoding: "utf8" });

before(async () => {
  assert.equal(execFileSync("docker", ["ps", "-aq", "--filter", `label=com.docker.compose.project=${PROJECT}`], { encoding: "utf8" }), "", `${PROJECT} already exists on this computer; this test would remove it`);
  execFileSync("go", ["build", "-o", binary, "./cmd/refault"], { cwd: REPO, stdio: "inherit" });
  browser = await chromium.launch({ channel: "chrome" });
});

after(async () => {
  await browser?.close();
  for (const server of servers) server.kill("SIGINT");
  try {
    compose("down", "--volumes", "--remove-orphans");
  } catch {
    // Nothing was started.
  }
  rmSync(work, { recursive: true, force: true });
});

const step = (tab, name) => tab.locator(".step", { has: tab.getByRole("heading", { name, exact: true }) });
const workTab = (tab, name) => tab.getByRole("tab", { name, exact: true });
/** The check button is inside the window without any scrolling. */
async function checkInView(tab) {
  const size = tab.viewportSize();
  for (const [width, height] of [[1360, 900], [1024, 600], [390, 844]]) {
    await tab.setViewportSize({ width, height });
    await tab.evaluate(() => window.scrollTo(0, 0));
    const box = await tab.getByRole("button", { name: "Check my fix" }).boundingBox();
    assert.ok(box.y >= 0 && box.y + box.height <= height, `Check my fix is outside a ${width}x${height} window: ${JSON.stringify(box)}`);
    if (process.env.SCREENSHOTS) await tab.screenshot({ path: `${process.env.SCREENSHOTS}/ui-window-${width}.png` });
  }
  await tab.setViewportSize(size);
}
const focusAgain = (tab) => tab.evaluate(() => window.dispatchEvent(new Event("focus")));

async function choose(tab, question, option) {
  const group = tab.getByRole("group", { name: question.prompt });
  await group.getByRole("radio", { name: option.text, exact: true }).check();
  await tab.locator(".choice-question", { has: group }).getByRole("button", { name: "Answer", exact: true }).click();
}

async function save(tab, name, content) {
  await tab.getByRole("combobox", { name: "File", exact: true }).selectOption(name);
  const editor = tab.getByRole("textbox", { name, exact: true });
  await editor.fill(content);
  await tab.getByRole("button", { name: "Save", exact: true }).click();
  await tab.getByText(`Saved ${name}.`).waitFor();
}

async function runCheck(tab) {
  await tab.getByRole("button", { name: "Check my fix" }).click();
  await tab.getByText("Checking…").first().waitFor();
}

test("a lab from the list to the comparison", { timeout: 900_000 }, async () => {
  const { server, address } = await serve();
  const { context, tab, errors } = await visit(address);
  assert.ok(!tab.url().includes("token"), "the token stays in the address bar");
  await tab.getByRole("heading", { name: lab.title }).waitFor();
  assert.equal(await tab.getByRole("button", { name: /^Start / }).count(), 20);
  await check(tab, "ui-1-labs");

  // A lab with wide permissions asks first, and a no starts nothing.
  const first = tab.getByRole("button", { name: `Start ${lab.title}` });
  const elevated = tab.locator(".pick", { hasText: "needs wide permissions" }).first();
  await elevated.getByRole("button", { name: /^Start / }).click();
  await tab.getByRole("dialog").getByText("needs a container with wide permissions on your computer").waitFor();
  await tab.screenshot({ path: process.env.SCREENSHOTS ? `${process.env.SCREENSHOTS}/ui-consent-1360.png` : undefined });
  await tab.getByRole("button", { name: "Cancel" }).click();
  await tab.getByRole("dialog").waitFor({ state: "detached" });

  await first.click();
  await tab.getByRole("button", { name: "Check my fix" }).waitFor({ timeout: 600_000 });
  await tab.getByRole("heading", { name: lab.title }).waitFor();
  await check(tab, "ui-2-room");
  await checkInView(tab);

  // Investigate: a wrong value, then the one the running lab shows.
  const [, version, cause, prevention] = lab.questions;
  const value = tab.getByLabel(version.prompt, { exact: true });
  await value.fill("1");
  await value.press("Enter");
  await tab.getByText("Not that.").waitFor();
  const probe = file("probes", version.probe.script);
  await value.fill(compose("exec", "-T", version.probe.service, "sh", "-c", probe).trim());
  await value.press("Enter");
  await step(tab, "What does the system show?").getByText(/^Right: /).waitFor();

  // Predict, then diagnose. A step that is not the current one opens by its heading.
  await tab.getByRole("button", { name: "What do you think is wrong?" }).click();
  await tab.getByLabel("In your own words, why is this happening?").fill("The dump fails, and the script reports success anyway.");
  await tab.getByRole("button", { name: "Save my prediction" }).click();
  await tab.getByRole("button", { name: "What is the cause?" }).click();
  await choose(tab, cause, cause.options.find((one) => !one.correct));
  await tab.getByText("Not that.").waitFor();
  await choose(tab, cause, cause.options.find((one) => one.correct));
  await step(tab, "What is the cause?").getByText(/^Right: /).waitFor();
  await tab.getByRole("button", { name: "Give me a hint" }).click();
  await tab.getByRole("button", { name: /^Another hint/ }).waitFor();

  await workTab(tab, "Logs").click();
  await tab.getByRole("region", { name: "Logs" }).getByText("backup").first().waitFor();
  await check(tab, "ui-3-logs");

  // Before any change, the checks fail and say why in full.
  await runCheck(tab);
  await tab.getByText(/^Last check: \d of \d passed/).waitFor({ timeout: 600_000 });
  assert.ok((await tab.locator(".results .failed pre").first().innerText()).length > 0);
  await check(tab, "ui-4-failed");

  // Edit a file, and lose nothing when it changes on disk underneath.
  await workTab(tab, "Files").click();
  const script = "backup/backup.sh";
  await tab.getByRole("combobox", { name: "File", exact: true }).selectOption(script);
  const editor = tab.getByRole("textbox", { name: script, exact: true });
  const opened = await editor.inputValue();
  await editor.fill(`${opened}# mine\n`);
  await check(tab, "ui-5-files");
  const onDisk = join(home, "labs", LAB, script);
  writeFileSync(onDisk, `${opened}# theirs\n`);
  await tab.getByRole("button", { name: "Save", exact: true }).click();
  await tab.getByText("This file changed on disk after you opened it.").waitFor();
  assert.equal(readFileSync(onDisk, "utf8"), `${opened}# theirs\n`, "a save overwrote a change on disk");
  await check(tab, "ui-6-changed");
  await tab.getByRole("button", { name: "Keep my version" }).click();
  assert.equal(await editor.inputValue(), `${opened}# mine\n`);
  await tab.getByRole("button", { name: "Save", exact: true }).click();
  await tab.getByText(`Saved ${script}.`).waitFor();
  assert.equal(readFileSync(onDisk, "utf8"), `${opened}# mine\n`);
  writeFileSync(onDisk, `${opened}# theirs again\n`);
  await focusAgain(tab);
  await tab.getByRole("button", { name: "Reload it" }).click();
  await tab.waitForFunction((name) => document.querySelector(`textarea[aria-label="${name}"]`).value.endsWith("# theirs again\n"), script);

  // Leaving with unsaved edits asks first.
  await editor.fill("unsaved");
  const [asked] = await Promise.all([tab.waitForEvent("dialog"), tab.evaluate(() => void setTimeout(() => location.reload(), 100))]);
  assert.equal(asked.type(), "beforeunload");
  await asked.dismiss();
  assert.equal(await editor.inputValue(), "unsaved");
  // The list of labs is another screen, not leaving: the edit is still there after it.
  await tab.getByRole("link", { name: "All labs" }).click();
  await tab.getByRole("link", { name: "Open" }).click();
  await workTab(tab, "Files").click();
  await tab.getByRole("combobox", { name: "File", exact: true }).selectOption(script);
  assert.equal(await editor.inputValue(), "unsaved");

  // Fix it with the reference, one saved file at a time, and check.
  for (const name of ["backup/backup.sh", "backup/check_backup.sh", "backup/Dockerfile"]) await save(tab, name, file("solution", name));
  await runCheck(tab);
  await tab.getByRole("heading", { name: "Your fix passed. Compare it." }).waitFor({ timeout: 600_000 });
  await tab.getByRole("columnheader", { name: "The reference" }).first().waitFor();
  await check(tab, "ui-7-compare");
  await tab.getByRole("button", { name: "Back to the lab" }).click();
  await tab.getByText(/^Last check: all \d passed/).waitFor();

  // Reset asks in the server's words, and a no changes nothing.
  await tab.getByRole("button", { name: "Reset" }).click();
  await tab.getByRole("dialog").getByText("This deletes your edits in").waitFor();
  await tab.getByRole("button", { name: "Cancel" }).click();
  assert.equal(readFileSync(onDisk, "utf8"), file("solution", script));
  await tab.getByRole("button", { name: "Stop" }).click();
  await tab.getByText("This lab is not running.").waitFor({ timeout: 120_000 });
  await check(tab, "ui-8-stopped");

  assert.deepEqual(errors, []);
  await context.close();
  const ended = new Promise((resolve) => server.on("exit", resolve));
  server.kill("SIGINT");
  assert.equal(await ended, 0);
  assert.match(server.said, /Stopped `refault ui`\./);
});

test("without Docker, the page says so and what to do", async () => {
  const { address } = await serve({ DOCKER_HOST: "tcp://127.0.0.1:1", DOCKER_CONTEXT: "" });
  const { context, tab, errors } = await visit(address);
  await tab.getByRole("alert").getByText("Docker is not running").waitFor();
  await check(tab, "ui-9-no-docker");
  assert.deepEqual(errors, []);
  await context.close();
});
