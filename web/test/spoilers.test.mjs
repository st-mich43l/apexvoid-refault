// Fails when a hint or an answer reaches the built website. Run it after a build.
import assert from "node:assert/strict";
import { existsSync, readdirSync, readFileSync } from "node:fs";
import test from "node:test";

const LABS = new URL("../../labs/", import.meta.url);
const DIST = new URL("../dist/", import.meta.url);

// A minifier may escape quotes and line breaks, so compare without backslashes.
const plain = (text) => text.replaceAll("\\", "");

const entries = (dir) => readdirSync(dir, { withFileTypes: true });
const files = (dir) =>
  entries(dir).flatMap((entry) =>
    entry.isDirectory() ? files(new URL(`${entry.name}/`, dir)) : [new URL(entry.name, dir)],
  );
const read = (url) => (existsSync(url) ? readFileSync(url, "utf8") : "");

assert.ok(existsSync(DIST), "build the website first: npm run build");
const built = plain(files(DIST).map(read).join("\n"));
const labs = entries(LABS)
  .filter((entry) => entry.isDirectory())
  .map((entry) => {
    const dir = new URL(`${entry.name}/`, LABS);
    return { dir, ...JSON.parse(read(new URL("lab.json", dir))) };
  });

// Lines that only the reference fix has, long enough not to match by chance.
function solutionLines(lab) {
  const brief = read(new URL("BRIEF.md", lab.dir));
  return lab.solution.flatMap(({ file }) => {
    const broken = read(new URL(`workspace/${file}`, lab.dir));
    return read(new URL(`solution/${file}`, lab.dir))
      .split("\n")
      .map((line) => line.trim())
      .filter((line) => line.length >= 24 && !broken.includes(line) && !brief.includes(line));
  });
}

test("the build has the public text of every lab", () => {
  assert.ok(labs.length > 0);
  for (const lab of labs) {
    for (const text of [lab.title, lab.summary, ...lab.checks.map((check) => check.title)]) {
      assert.ok(built.includes(plain(text)), `${lab.id}: missing ${JSON.stringify(text)}`);
    }
  }
});

test("the build has no hint, option, feedback, explanation or solution text", () => {
  for (const lab of labs) {
    const secrets = [
      ...lab.hints,
      ...lab.questions.flatMap((question) => [
        question.explanation,
        ...(question.options ?? []).flatMap((option) => [option.text, option.feedback]),
      ]),
      ...lab.solution.map((change) => change.why),
      ...solutionLines(lab),
    ].filter(Boolean);
    assert.ok(secrets.length > 10, `${lab.id}: found too little to look for`);
    const leaked = secrets.filter((text) => built.includes(plain(text)));
    assert.deepEqual(leaked, [], `${lab.id}: spoilers in the built website`);
  }
});
