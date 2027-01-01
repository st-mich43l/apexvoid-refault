// The website's copy of the interview rules, against the cases the Go tests
// read, and the storage of a learner's answers. Needs Node 22.18 or newer.
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import test from "node:test";
import { diff } from "../src/case/diff.ts";
import { readLog } from "../src/case/log.ts";
import * as cases from "../src/case/rules.ts";
import * as rules from "../src/interview/rules.ts";
import { createStore, KEY } from "../src/store.ts";

const shared = JSON.parse(readFileSync(new URL("../../internal/interview/testdata/web.json", import.meta.url), "utf8"));
const systems = rules.findRound("systems");
const material = (questions) => ({ opening: "", numbers: [], questions });
const start = (questions, now = 0) => rules.newInterview({ id: 1, level: "mid", round: systems, material: material(questions), now });

test("the levels and rounds are the command line's", () => {
  assert.deepEqual(rules.LEVELS, shared.levels);
  assert.deepEqual(rules.ROUNDS, shared.rounds);
});

test("the clock", () => {
  for (const one of shared.clock) {
    const interview = start([]);
    for (const step of one.steps) {
      const now = step.at * 1000;
      if (step.do === "tick") interview.clock = rules.tick(interview.clock, now);
      else {
        const ok = step.do === "pause" ? rules.pause(interview, now) : rules.resume(interview, now, step.do === "continue");
        assert.equal(ok, step.ok, `${one.name}: ${step.do} at ${step.at}`);
      }
    }
    const { clock, pauses } = interview;
    assert.deepEqual(
      [clock.used / 1000, rules.timeLeft(clock) / 1000, pauses, rules.isOver(clock)],
      [one.used, one.left, one.pauses, one.over],
      one.name,
    );
  }
});

test("drawing systems questions and choosing a lab", () => {
  for (const one of shared.draw) {
    assert.deepEqual(rules.draw(one.pool, one.asked, () => one.pick).map((q) => q.id), one.want, one.name);
  }
  for (const one of shared.lab) {
    assert.deepEqual(rules.chooseLab(one.candidates, one.done, one.previous, () => one.pick), { lab: one.want, seen: one.seen }, one.name);
  }
});

test("the report", () => {
  const { questions, answers, want } = shared.report;
  const interview = start(questions.map(({ id, skill }) => ({ id, skill, prompt: id, followUps: [] })));
  for (const { id } of questions) {
    if (!(id in answers)) break;
    assert.ok(rules.write(interview, 1000, "notes", []));
    assert.ok(rules.answer(interview, 1000));
    assert.ok(rules.showExamples(interview, 1000));
    assert.ok(rules.rate(interview, 1000, answers[id]));
  }
  rules.finish(interview, 2000);
  const written = Object.fromEntries(questions.map((q) => [q.id, { examples: q.examples }]));
  const got = rules.rows(interview, written).map((row) =>
    Object.fromEntries(Object.entries({ skill: row.skill, answered: row.answered, rating: row.rating, nextMark: row.nextMark, nextStep: row.nextStep }).filter(([, value]) => value !== undefined)));
  assert.deepEqual(got, want);
});

test("what an answer may do", () => {
  const interview = start([{ id: "q1", skill: "linux", prompt: "p", followUps: ["f"] }, { id: "q2", skill: "networks", prompt: "p2", followUps: [] }]);
  assert.equal(rules.answer(interview, 1000), false, "an empty answer");
  assert.equal(rules.rate(interview, 1000, "good"), false, "a rating before the examples");
  assert.ok(rules.skip(interview, 1000));
  assert.ok(rules.rate(interview, 1000, "strong"));
  assert.equal(interview.answers.q1.rating, undefined, "a skipped question has no rating");

  // The time runs out while the second answer is being written.
  rules.write(interview, 1000, "half a sentence", []);
  assert.ok(rules.answer(interview, systems.minutes * 60_000 + 5000));
  assert.equal(interview.answers.q2.late, true);

  rules.finish(interview, 2_000_000);
  assert.equal(rules.write(interview, 2_000_001, "changed", []), false, "a finished interview changes");
  const [skipped, late] = rules.rows(interview, {});
  assert.equal(rules.verdict(skipped), "not answered");
  assert.equal(late.late, true);
});

test("the Markdown report keeps every note and claims nothing", () => {
  const interview = start([{ id: "q1", skill: "linux", prompt: "Why?", followUps: ["And then?"] }]);
  rules.write(interview, 1000, "line one\nline two", ["after that"]);
  rules.finish(interview, 61_000);
  const text = rules.markdown(interview, rules.rows(interview, {}), { role: "DevOps Engineer" });
  for (const part of ["# Interview report", "Mid, systems questions", "Path: DevOps Engineer.", "Time used: 1:01 of 30:00. Pauses: 0.",
    "### Linux: not rated", "> line one\n> line two", "Follow-up: And then?", "> after that", "These ratings are your own"]) {
    assert.ok(text.includes(part), `missing ${JSON.stringify(part)} in\n${text}`);
  }
});

/** A Storage that can refuse. */
function fakeStorage(initial = {}, { refuseWrites = false } = {}) {
  const items = new Map(Object.entries(initial));
  return {
    items,
    get length() { return items.size; },
    key: (i) => [...items.keys()][i] ?? null,
    getItem: (key) => items.get(key) ?? null,
    setItem(key, value) {
      if (refuseWrites) throw new Error("QuotaExceededError");
      items.set(key, value);
    },
    removeItem: (key) => void items.delete(key),
  };
}

const add = (store) => store.update((data) => data.interviews.push(start([])));

test("answers are saved, and deleted on request", () => {
  const storage = fakeStorage();
  const store = createStore(() => storage);
  assert.deepEqual(store.get().interviews, []);
  add(store);
  assert.equal(JSON.parse(storage.items.get(KEY)).interviews.length, 1);
  assert.equal(createStore(() => storage).get().interviews.length, 1, "after a reload");
  store.clear();
  assert.equal(storage.items.size, 0);
  assert.deepEqual(store.get().interviews, []);
});

test("blocked storage keeps the answers while the page is open", () => {
  for (const storage of [() => { throw new Error("SecurityError"); }, () => fakeStorage({}, { refuseWrites: true })]) {
    const store = createStore(storage);
    add(store);
    add(store);
    assert.equal(store.get().interviews.length, 2);
    assert.equal(store.blocked(), true);
    assert.deepEqual(store.aside(), []);
    store.clear();
    assert.deepEqual(store.get().interviews, []);
  }
});

test("broken and other versions of the data are kept aside, never overwritten", () => {
  const older = JSON.stringify({ interviews: [{ notes: "written long ago" }] });
  for (const saved of ["{not json", older, JSON.stringify({ version: 2, interviews: [], cases: {} }), JSON.stringify({ version: 1, interviews: [{ id: "x" }], cases: {} }), JSON.stringify({ version: 1, interviews: [], cases: { lab: { answers: 3 } } })]) {
    const storage = fakeStorage({ [KEY]: saved });
    const store = createStore(() => storage);
    assert.deepEqual(store.get().interviews, []);
    assert.deepEqual(store.aside(), [saved]);
    add(store);
    assert.deepEqual(store.aside(), [saved], "after new work");
    assert.equal(store.blocked(), false);
    store.clear();
    assert.equal(storage.items.size, 0, "delete removes the old data too");
  }
});

// Cases, against the file that internal/practice reads.
const practice = JSON.parse(readFileSync(new URL("../../internal/practice/testdata/web.json", import.meta.url), "utf8"));

test("two answers are the same when the command line says so", () => {
  for (const { a, b, want } of practice.same) assert.equal(cases.same(a, b), want, `${a} and ${b}`);
});

test("a case is marked as the command line marks a lab", () => {
  const key = (id) => practice.questions.find((question) => question.id === id);
  const outcomes = { none: "investigated", hints: "investigated with hints", answer: "investigated after seeing an answer" };
  for (const one of practice.sessions) {
    const progress = cases.begin();
    one.steps.forEach((step, i) => {
      const where = `${one.name}, step ${i}`;
      if (step.do === "answer") {
        const mark = cases.answer(progress, key(step.question), step.value);
        assert.equal(mark === undefined ? "refused" : mark.correct ? "right" : "wrong", step.want, where);
        if (mark?.correct) assert.equal(mark.explanation, key(step.question).explanation, where);
        else if (mark) assert.equal(mark.feedback ?? "", step.feedback, where);
      } else if (step.do === "reveal") {
        assert.equal(cases.reveal(progress, key(step.question)), step.answer, where);
      } else {
        const ok = step.do === "predict" ? cases.predict(progress, step.value) : cases.hint(progress, practice.hints);
        assert.equal(ok ? "ok" : "refused", step.want, where);
      }
    });
    for (const [id, attempts] of Object.entries(one.attempts)) {
      const shown = one.shown.includes(id);
      assert.deepEqual(progress.answers[id], { attempts, solved: !shown, revealed: shown }, `${one.name}: ${id}`);
    }
    assert.equal(progress.hintsUsed, one.hintsUsed, one.name);
    assert.equal(cases.outcome(progress, practice.questions.map((question) => question.id)), outcomes[one.help], one.name);
    assert.ok(cases.isProgress(JSON.parse(JSON.stringify(progress))));
  }
});

test("a change is shown line by line", () => {
  const lines = diff("a\nb\nc\n", "a\nx\nc\nd\n").map(({ kind, text }) => `${kind} ${text}`);
  assert.deepEqual(lines, ["same a", "removed b", "added x", "same c", "added d"]);
});

test("a log loses the repeated name and gets a column for its times", () => {
  const got = readLog("counts-1  | 09:41:02 counts: failover\ncounts-1  | 09:41:07 counts: 120 calls\n");
  assert.deepEqual(got.lines.map((line) => [line.time, line.text]), [["09:41:02", "failover"], ["09:41:07", "120 calls"]]);
  assert.equal(got.width, 8);
  assert.equal(got.lines[0].full, "counts-1  | 09:41:02 counts: failover");

  // The date and zone go, a fraction of a second stays.
  const stamped = readLog("db-1  | 2026-12-31 09:40:40.150 UTC [1] LOG:  ready");
  assert.deepEqual([stamped.lines[0].time, stamped.lines[0].text, stamped.width], ["09:40:40.150", "[1] LOG:  ready", 12]);

  // Two containers keep their names, and a time here and there stays in its line.
  const two = readLog("app-1  | listening\ndb-1  | ready");
  assert.deepEqual(two.lines.map((line) => line.text), ["app-1  | listening", "db-1  | ready"]);
  const rare = readLog("gateway-1  | panic\ngateway-1  | goroutine 1\ngateway-1  | 09:00:00 restarting");
  assert.deepEqual([rare.width, rare.lines[2].text], [0, "09:00:00 restarting"]);
});
