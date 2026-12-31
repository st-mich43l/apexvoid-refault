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
  const broken = files(new URL("workspace/", lab.dir)).map(read).join("\n");
  return lab.solution.flatMap(({ file }) => {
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

// The manifest says which files a page loads before the
// learner does anything: those it imports, not those it may import later.
const manifest = JSON.parse(read(new URL("manifest.json", DIST)));

const chunk = (key) => {
  assert.ok(manifest[key], `the build has no chunk ${key}`);
  return manifest[key];
};

function closure(keys, seen = new Set()) {
  for (const key of keys) {
    if (seen.has(key)) continue;
    seen.add(key);
    closure(chunk(key).imports ?? [], seen);
  }
  return seen;
}

const text = (keys) => plain([...closure(keys)].map((key) => read(new URL(chunk(key).file, DIST))).join("\n"));
const contains = (haystack, needles) => needles.filter((needle) => haystack.includes(plain(needle)));

const shared = JSON.parse(read(new URL("../../interviews/systems.json", import.meta.url)));
const sets = [
  ...Object.entries(shared).map(([level, set]) => ({ key: `systems/${level}`, written: `systems-written/${level}`, set })),
  ...labs.flatMap((lab) => {
    const material = read(new URL("interview.json", lab.dir));
    if (!material) return [];
    return Object.entries(JSON.parse(material).designReview ?? {}).map(([level, set]) => ({ key: `review/${lab.id}/${level}`, written: `review-written/${lab.id}/${level}`, set }));
  }),
];
const asked = (set) => [set.opening, ...(set.numbers ?? []), ...set.questions.flatMap((q) => [q.prompt, ...q.followUps])];
const written = (set) => set.questions.flatMap((q) => [...Object.values(q.examples), ...(q.alsoAccept ?? []), q.source?.url].filter(Boolean));

test("no page loads an interview question or example before it is asked for", () => {
  const first = text(["index.html", "src/pages/interview/InterviewPage.tsx"]) + plain(read(new URL("index.html", DIST)) + read(new URL("interview.html", DIST)));
  assert.ok(sets.length > 40, "found too little to look for");
  assert.ok(first.includes("Practise the interview you are going to have"), "the interview page is not in the first load");
  for (const { key, set } of sets) {
    // Systems openings are one line of instructions, the same for every level.
    assert.deepEqual(contains(first, [...asked(set), ...written(set)]), [], `${key}: in the first load`);
  }
});

test("the questions arrive without their written examples", () => {
  for (const { key, written: after, set } of sets) {
    const questions = text([`virtual:interview/${key}`]);
    assert.equal(contains(questions, asked(set)).length, asked(set).length, `${key}: a question is missing`);
    assert.deepEqual(contains(questions, written(set)), [], `${key}: examples arrive with the questions`);
    assert.equal(contains(text([`virtual:interview/${after}`]), written(set).slice(0, 3)).length, 3, `${after}: examples are missing`);
  }
});

// Cases. What may be seen grows with each step: the evidence, then the marks of
// the evidence questions, then the options and hints, then the fix.
const investigable = labs.filter((lab) => existsSync(new URL("recording.json", lab.dir)));
const stage = (lab, wanted) => lab.questions.filter((question) => (question.stage === "evidence") === wanted);
const options = (lab) => stage(lab, false).flatMap((q) => [q.explanation, ...q.options.flatMap((o) => [o.text, o.feedback])]).filter(Boolean);
const explained = (lab) => stage(lab, true).map((question) => question.explanation);
const repair = (lab) => [...lab.solution.map((change) => change.why), ...solutionLines(lab)];

test("no page loads a hint, option, explanation or fix before it is asked for", () => {
  assert.equal(investigable.length, labs.length, "a lab has no recorded evidence");
  const pages = files(DIST).filter((file) => file.pathname.endsWith(".html")).map(read).join("\n");
  const first = text(["index.html", "src/pages/interview/InterviewPage.tsx", "src/pages/case/CasePage.tsx"]) + plain(pages);
  assert.ok(first.includes("Save my prediction"), "the case page is not in the first load");
  for (const lab of labs) {
    const secrets = [...lab.hints, ...options(lab), ...explained(lab), ...repair(lab)];
    assert.ok(secrets.length > 10, `${lab.id}: found too little to look for`);
    assert.deepEqual(contains(first, secrets), [], `${lab.id}: spoilers in the first load`);
  }
});

test("each step of a case loads only what it needs", () => {
  for (const lab of investigable) {
    const part = (name) => text([`virtual:case/${name}/${lab.id}`]);
    assert.deepEqual(contains(part("evidence"), [...lab.hints, ...options(lab), ...explained(lab), ...repair(lab)]), [], `${lab.id}: the evidence tells`);
    assert.deepEqual(contains(part("marks"), [...lab.hints, ...options(lab), ...repair(lab)]), [], `${lab.id}: the marks tell the cause`);
    assert.deepEqual(contains(part("choices"), lab.solution.map((change) => change.why)), [], `${lab.id}: the options tell the fix`);
    assert.equal(contains(part("choices"), lab.hints).length, lab.hints.length, `${lab.id}: a hint is missing`);
    assert.equal(contains(part("fix"), lab.solution.map((change) => change.why)).length, lab.solution.length, `${lab.id}: a reason is missing`);
  }
});

test("the evidence does not say what it proves", () => {
  for (const lab of investigable) {
    const evidence = text([`virtual:case/evidence/${lab.id}`]);
    for (const word of ['proves:', 'until:', 'fromFiles', '"proves"', '"until"']) assert.ok(!evidence.includes(word), `${lab.id}: ${word}`);
  }
});
