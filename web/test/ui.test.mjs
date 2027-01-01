// Fixes real labs in Google Chrome against `refault ui` and real Docker, as a
// learner would. It builds the binary, uses a home folder of its own, and removes
// each lab's containers and data afterwards. It refuses to run when a Compose
// project it would use is already there.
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
const GO_LAB = "up-and-down-every-minute";
const CLUSTER_LAB = "new-version-never-arrives"; // Kubernetes, with wide permissions.
const read = (id, ...path) => readFileSync(join(REPO, "labs", id, ...path), "utf8");
const about = (id) => JSON.parse(read(id, "lab.json"));
const lab = about(LAB);
const file = (kind, name) => read(LAB, kind, name);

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

const composeOf = (id, ...args) => execFileSync("docker", ["compose", "-p", `refault-${id}`, "-f", join(home, "labs", id, "compose.yaml"), ...args], { encoding: "utf8" });
const compose = (...args) => composeOf(LAB, ...args);

before(async () => {
  for (const id of [LAB, GO_LAB, CLUSTER_LAB]) {
    assert.equal(execFileSync("docker", ["ps", "-aq", "--filter", `label=com.docker.compose.project=refault-${id}`], { encoding: "utf8" }), "", `refault-${id} already exists on this computer; this test would remove it`);
  }
  execFileSync("go", ["build", "-o", binary, "./cmd/refault"], { cwd: REPO, stdio: "inherit" });
  browser = await chromium.launch({ channel: "chrome" });
});

after(async () => {
  await browser?.close();
  for (const server of servers) server.kill("SIGINT");
  for (const id of [LAB, GO_LAB, CLUSTER_LAB]) {
    try {
      composeOf(id, "down", "--volumes", "--remove-orphans");
    } catch {
      // Nothing was started.
    }
  }
  rmSync(work, { recursive: true, force: true });
});

/** The side list, where the terminal, the logs and the files are chosen. */
const look = (tab, name) => tab.getByRole("navigation", { name: "What to look at" }).getByRole("button", { name });
const stepTo = (tab, name) => tab.getByRole("list", { name: "Steps" }).getByRole("button", { name }).click();
/** An answered question, as the one line it becomes. */
const answered = (tab, question) => tab.locator(".case-ask .q.done", { hasText: question.prompt });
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
/** Waits for something that the page cannot show. */
async function until(done, otherwise) {
  for (let i = 0; i < 40; i++) {
    if (done()) return;
    await new Promise((resolve) => setTimeout(resolve, 250));
  }
  assert.fail(otherwise);
}
const focusAgain = (tab) => tab.evaluate(() => window.dispatchEvent(new Event("focus")));

async function choose(tab, question, option) {
  const group = tab.getByRole("group", { name: question.prompt });
  await group.getByRole("radio", { name: option.text, exact: true }).check();
  await tab.locator(".choice-question", { has: group }).getByRole("button", { name: "Answer", exact: true }).click();
}

const editorOf = (tab, name) => tab.getByRole("textbox", { name, exact: true });
const textOf = (editor) => editor.evaluate((content) => [...content.querySelectorAll(".cm-line")].map((line) => line.textContent).join("\n"));

/** Commands typed in the open terminal, and what it shows. */
const screen = (tab) => tab.locator(".shell-area .xterm-rows");
async function type(tab, command, shows) {
  await tab.locator(".shell-area .xterm-screen").click();
  await tab.keyboard.type(command);
  await tab.keyboard.press("Enter");
  await screen(tab).getByText(shows).first().waitFor();
}
const marked = (id, service) => composeOf(id, "exec", "-T", service, "sh", "-c", "grep -l REFAULT_TERMINAL= /proc/[0-9]*/environ 2>/dev/null | wc -l").trim();

async function save(tab, name, content) {
  await look(tab, name).click();
  await editorOf(tab, name).fill(content);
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
  await tab.getByRole("button", { name: "Go", exact: true }).click();
  assert.ok((await tab.getByRole("button", { name: /^Start / }).count()) < 20, "the filter shows every lab");
  await tab.getByRole("button", { name: "All", exact: true }).click();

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

  // A terminal is open in the service the lab names.
  await context.grantPermissions(["clipboard-read", "clipboard-write"]);
  await screen(tab).getByText(/[#$]/).first().waitFor();
  await type(tab, "ls /backups", /\.dump/);
  await check(tab, "ui-2b-terminal");

  // A keyboard user can get out of it.
  await tab.keyboard.press("Control+Shift+Enter");
  assert.equal(await tab.evaluate(() => document.activeElement.id), "shell-service");

  // It follows the size of the page.
  const size = async (label) => {
    const shown = new RegExp(`${label}=(\\d+x\\d+)`); // Its own label, so that an older line cannot answer.
    await type(tab, `clear; echo ${label}=$(stty size | tr ' ' x)`, shown);
    return (await screen(tab).innerText()).match(shown)[1];
  };
  const wide = await size("wide");
  await tab.setViewportSize({ width: 1000, height: 700 });
  await tab.waitForTimeout(300);
  assert.notEqual(await size("narrow"), wide);
  await tab.setViewportSize({ width: 1360, height: 900 });

  // Copy and paste.
  await type(tab, "clear; echo copied-$((40+2))", "copied-42");
  const word = await screen(tab).getByText("copied-42", { exact: true }).boundingBox();
  await tab.mouse.dblclick(word.x + 5, word.y + word.height / 2); // xterm takes the mouse on a layer above its text.
  await tab.keyboard.press("Control+Shift+C");
  assert.equal(await tab.evaluate(() => navigator.clipboard.readText()), "copied-42");
  await tab.evaluate(() => navigator.clipboard.writeText("echo pasted-$((1+1))"));
  await tab.keyboard.press("Control+Shift+V");
  await tab.keyboard.press("Enter");
  await screen(tab).getByText("pasted-2").waitFor();

  // More than one terminal, and closing one ends its shell.
  await tab.getByRole("combobox", { name: "Service" }).first().selectOption("db");
  await tab.getByRole("button", { name: "New terminal" }).click();
  await tab.getByRole("button", { name: "db 2", exact: true }).waitFor();
  await screen(tab).getByText("pasted-2").waitFor({ state: "detached" }); // The new terminal is in place.
  // Typed at once, perhaps before its connection is open: nothing may be lost.
  await type(tab, "echo in-$(cat /etc/hostname | wc -l)-db", "in-1-db");
  assert.notEqual(marked(LAB, "db"), "0");
  await tab.getByRole("button", { name: "Close terminal db 2" }).click();
  await until(() => marked(LAB, "db") === "0", "the closed terminal's shell still runs");

  // Closing the browser's tab, here by loading the page again, ends the others.
  assert.notEqual(marked(LAB, "backup"), "0");
  await tab.reload({ waitUntil: "networkidle" });
  await tab.getByRole("button", { name: "Check my fix" }).waitFor();
  await tab.getByRole("button", { name: "backup 2", exact: true }).waitFor({ state: "detached" });
  await until(() => marked(LAB, "backup") === "1", "the shell of the closed page still runs");

  // Investigate: a wrong value, then the one the running lab shows. The second
  // question can be taken first.
  const [, version, cause, prevention] = lab.questions;
  await tab.locator(".case-ask .q.later").getByRole("button", { name: version.prompt }).click();
  const value = tab.getByLabel(version.prompt, { exact: true });
  await value.fill("1");
  await value.press("Enter");
  await tab.getByText("Not that.").waitFor();
  const probe = file("probes", version.probe.script);
  await value.fill(compose("exec", "-T", version.probe.service, "sh", "-c", probe).trim());
  await value.press("Enter");
  await answered(tab, version).waitFor();

  // Predict, then diagnose.
  await stepTo(tab, "Prediction");
  await tab.getByLabel("In your own words, why is this happening?").fill("The dump fails, and the script reports success anyway.");
  await tab.getByRole("button", { name: "Save my prediction" }).click();
  await choose(tab, cause, cause.options.find((one) => !one.correct));
  await tab.getByText("Not that.").waitFor();
  await choose(tab, cause, cause.options.find((one) => one.correct));
  await answered(tab, cause).getByText(cause.options.find((one) => one.correct).text).waitFor();
  await tab.getByRole("button", { name: "Give me a hint" }).click();
  await tab.getByRole("button", { name: /^Another hint/ }).waitFor();

  await look(tab, "Logs").click();
  await tab.getByRole("region", { name: "Logs" }).getByText("backup").first().waitFor();
  await check(tab, "ui-3-logs");

  // Before any change, the checks fail and say why in full.
  await runCheck(tab);
  await tab.getByText(/^Last check: \d of \d passed/).waitFor({ timeout: 600_000 });
  assert.ok((await tab.locator(".results .failed pre").first().innerText()).length > 0);
  await check(tab, "ui-4-failed");

  // Edit a file, and lose nothing when it changes on disk underneath.
  const script = "backup/backup.sh";
  await look(tab, script).click();
  const editor = editorOf(tab, script);
  await editor.waitFor();
  const opened = readFileSync(join(home, "labs", LAB, script), "utf8");
  await editor.fill(`${opened}# mine\n`);
  await check(tab, "ui-5-files");
  const onDisk = join(home, "labs", LAB, script);
  writeFileSync(onDisk, `${opened}# theirs\n`);
  await tab.getByRole("button", { name: "Save", exact: true }).click();
  await tab.getByText("This file changed on disk after you opened it.").waitFor();
  assert.equal(readFileSync(onDisk, "utf8"), `${opened}# theirs\n`, "a save overwrote a change on disk");
  await check(tab, "ui-6-changed");
  await tab.getByRole("button", { name: "Keep my version" }).click();
  assert.equal(await textOf(editor), `${opened}# mine\n`);
  await tab.getByRole("button", { name: "Save", exact: true }).click();
  await tab.getByText(`Saved ${script}.`).waitFor();
  assert.equal(readFileSync(onDisk, "utf8"), `${opened}# mine\n`);
  writeFileSync(onDisk, `${opened}# theirs again\n`);
  await focusAgain(tab);
  await tab.getByRole("button", { name: "Reload it" }).click();
  await editor.getByText("# theirs again").waitFor();

  // Leaving with unsaved edits asks first.
  await editor.fill("unsaved");
  const [asked] = await Promise.all([tab.waitForEvent("dialog"), tab.evaluate(() => void setTimeout(() => location.reload(), 100))]);
  assert.equal(asked.type(), "beforeunload");
  await asked.dismiss();
  assert.equal(await textOf(editor), "unsaved");
  // The list of labs is another screen, not leaving: the edit is still there after it.
  await tab.getByRole("link", { name: "Labs", exact: true }).click();
  await tab.getByRole("link", { name: "Open" }).click();
  await look(tab, script).click();
  assert.equal(await textOf(editor), "unsaved");
  // Searching and leaving the editor work from the keyboard.
  await editor.click();
  await tab.keyboard.press("Control+f");
  await tab.locator(".cm-search").getByRole("textbox", { name: "Find" }).waitFor();
  await tab.keyboard.press("Escape");
  await tab.keyboard.press("Escape");
  await tab.keyboard.press("Tab");
  assert.equal(await tab.evaluate(() => document.activeElement.classList.contains("cm-content")), false, "Tab is trapped in the editor");

  // Fix it with the reference, one saved file at a time, and check.
  for (const name of ["backup/backup.sh", "backup/check_backup.sh", "backup/Dockerfile"]) await save(tab, name, file("solution", name));
  await runCheck(tab);
  await tab.getByRole("heading", { name: "Your fix passed. Compare it." }).waitFor({ timeout: 600_000 });
  await tab.getByRole("columnheader", { name: "The reference" }).first().waitFor();
  await check(tab, "ui-7-compare");
  await tab.getByRole("button", { name: "Back to the lab" }).click();
  await tab.getByText(/^Last check: all \d passed/).waitFor();

  // On a phone a bar turns between the system and the questions, and Check stays.
  await tab.setViewportSize({ width: 390, height: 844 });
  const bar = tab.getByRole("group", { name: "Show" });
  const questions = tab.getByRole("region", { name: "Questions" });
  await bar.getByRole("button", { name: "System" }).click();
  assert.equal(await questions.isVisible(), false);
  await bar.getByRole("button", { name: "Questions" }).click();
  assert.equal(await questions.isVisible(), true);
  assert.equal(await tab.getByRole("button", { name: "Check my fix" }).isVisible(), true);
  await bar.getByRole("button", { name: "System" }).click();
  await tab.setViewportSize({ width: 1360, height: 900 });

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

for (const [id, names, wide] of [
  [GO_LAB, ["app/main.go", "app/worker.go"], false],
  [CLUSTER_LAB, ["manifests/shop.yaml", "manifests/release.sh"], true],
]) {
  test(`${id}: from start to a passed check with the reference fix`, { timeout: 900_000 }, async () => {
    const { server, address } = await serve();
    const { context, tab, errors } = await visit(address);
    const back = tab.getByRole("link", { name: "Labs", exact: true });
    if (await back.isVisible()) await back.click();
    await tab.getByRole("button", { name: `Start ${about(id).title}` }).click();
    if (wide) await tab.getByRole("button", { name: "I agree, start it" }).click();
    await tab.getByRole("heading", { name: about(id).title, level: 1 }).waitFor({ timeout: 600_000 });
    await tab.getByRole("button", { name: "Check my fix" }).and(tab.locator(":enabled")).waitFor({ timeout: 600_000 });
    for (const name of names) await save(tab, name, read(id, "solution", name));
    for (const name of names) assert.equal(readFileSync(join(home, "labs", id, name), "utf8"), read(id, "solution", name), `${name} was not saved as typed`);
    await runCheck(tab);
    await tab.getByRole("heading", { name: "Your fix passed. Compare it." }).waitFor({ timeout: 600_000 });
    assert.deepEqual(errors, []);
    await context.close();
    server.kill("SIGINT");
    composeOf(id, "down", "--volumes", "--remove-orphans");
  });
}

test("without Docker, the page says so and what to do", async () => {
  const { address } = await serve({ DOCKER_HOST: "tcp://127.0.0.1:1", DOCKER_CONTEXT: "" });
  const { context, tab, errors } = await visit(address);
  await tab.getByRole("alert").getByText("Docker is not running").waitFor();
  await check(tab, "ui-9-no-docker");
  assert.deepEqual(errors, []);
  await context.close();
});
