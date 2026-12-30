// What the checks do: send messages as Relaypost and read the desk.
const { body, deliver, event, hex, now, ok, post, sign, sleep } = require("./relaypost.js");
const { nameFor } = require("./names.js");

const QUIET = 12000; // Longer than a lookup, and than Relaypost's last wait.

function stop(lines) {
  console.log(lines.slice(0, 6).join("\n"));
  process.exit(1);
}

// Customers nobody has seen, so that each check counts only its own messages.
const customers = (count) =>
  Array.from({ length: count }, () => ({
    phone: `+44 7700 ${900200 + Math.floor(Math.random() * 99000)}`,
    conversation: `cnv_${hex(4)}`,
  }));

const messages = (people, texts) =>
  people.map((who, i) => texts[i % texts.length].map((text) => event(who.phone, who.conversation, `${text} (${hex(2)})`)));

async function ready() {
  const up = async (url) => {
    for (let tries = 0; tries < 60; tries++) {
      try {
        await fetch(url, { signal: AbortSignal.timeout(1000) });
        return;
      } catch {
        await sleep(500);
      }
    }
    stop([`Nothing answers at ${url}. See \`refault logs\` for that service.`]);
  };
  await up("http://inbox:8080/");
  await up("http://desk:8000/notes");
}

const onDesk = async () => (await fetch("http://desk:8000/notes")).json();

const written = (note, message) => note.conversation === message.data.conversation && note.text === message.data.text;

// Waits until every message is there and the desk has gone quiet, or gives up.
// An inbox that is still working through other messages is not quiet.
async function settle(sent) {
  const ours = new Set(sent.map((m) => m.data.conversation));
  let notes = [];
  let count = 0;
  let changed = Date.now();
  for (const started = Date.now(); Date.now() - started < 120000; await sleep(500)) {
    notes = await onDesk();
    if (notes.length !== count) changed = Date.now();
    count = notes.length;
    const all = sent.every((m) => notes.some((note) => written(note, m)));
    if (Date.now() - changed >= (all ? QUIET : 2 * QUIET)) break;
  }
  return notes.filter((note) => ours.has(note.conversation));
}

function judge(conversations, notes) {
  const wrong = [];
  for (const sent of conversations) {
    const name = nameFor(sent[0].data.from);
    const arrived = [];
    for (const [i, message] of sent.entries()) {
      const found = notes.filter((note) => written(note, message));
      if (found.length === 0) wrong.push(`${name}'s message ${i + 1}, “${message.data.text}”, never reached the desk.`);
      if (found.length > 1) wrong.push(`The agents see ${name}'s message “${message.data.text}” ${found.length} times.`);
      if (found.some((note) => note.name !== name)) wrong.push(`A message from ${name} is on the desk without that name.`);
    }
    for (const note of notes) {
      const i = sent.findIndex((message) => written(note, message));
      if (i >= 0 && !arrived.includes(i + 1)) arrived.push(i + 1);
    }
    if (arrived.some((n, at) => at > 0 && n < arrived[at - 1])) {
      wrong.push(`${name}'s messages are on the desk in the order ${arrived.join(", ")}.`);
    }
  }
  return wrong;
}

// Sends each conversation's messages a little apart, as a person types them.
const type = (conversations, gap, options = () => ({})) =>
  conversations.flatMap((sent) =>
    sent.map(async (message, i) => {
      await sleep(i * gap);
      return deliver(message, options(message, i));
    }),
  );

async function starts() {
  const conversations = messages(customers(3), [["Is my bike ready?"], ["The chain slips"], ["Can I come at five?"]]);
  const sent = conversations.flat();
  const attempts = await Promise.all(type(conversations, 0));
  const late = attempts.filter(([first]) => !ok(first));
  const wrong = [];
  if (late.length) {
    const [first] = late[0];
    wrong.push(
      `Relaypost could not deliver ${late.length} of ${sent.length} messages at the first attempt: ` +
        `${first.status ? `the inbox answered ${first.status}` : first.why}.`,
    );
  }
  return wrong.concat(judge(conversations, await settle(sent)));
}

async function once() {
  const conversations = messages(customers(3), [
    ["My bike is with you", "I need it on Friday", "Sorry, make that Thursday"],
    ["The brake squeaks", "Call me first", "Mornings are best"],
    ["Please cancel", "No, keep it", "See you at five"],
  ]);
  const sent = conversations.flat();
  // Relaypost misses one answer in each conversation, and sends again.
  await Promise.all(type(conversations, 1000, (message, i) => ({ lost: i === 0 })));
  await settle(sent);
  await Promise.all(conversations.map((list) => deliver(list[1])));
  return judge(conversations, await settle(sent));
}

async function restart() {
  const conversations = messages(customers(3), [
    ["Is it ready?", "I am outside"],
    ["The light is broken", "The front one"],
    ["Please keep the old part", "I want to see it"],
  ]);
  const sent = conversations.flat();
  const restartInbox = async () => {
    const answer = await fetch("http://inbox:9000/restart", { signal: AbortSignal.timeout(20000) });
    await answer.arrayBuffer();
    await ready();
  };

  const delivering = type(conversations, 500);
  await sleep(2000);
  await restartInbox();
  await Promise.all(delivering);
  let wrong = judge(conversations, await settle(sent));
  if (wrong.length) return ["After a restart while messages were coming in:", ...wrong];

  await restartInbox();
  for (const message of sent) await deliver(message);
  wrong = judge(conversations, await settle(sent));
  return wrong.length ? ["After a restart, when Relaypost sent the same events again:", ...wrong] : [];
}

async function genuine() {
  const [who] = customers(1);
  const make = (text) => event(who.phone, who.conversation, `${text} (${hex(2)})`);
  const secret = process.env.RELAYPOST_SECRET;

  const forged = [];
  const forge = (what, message, headers, payload = body(message)) =>
    forged.push({ what, message, headers, payload });
  const headers = (key, stamp, payload) => ({
    "relaypost-timestamp": String(stamp),
    "relaypost-signature": sign(key, stamp, payload),
    "relaypost-attempt": "1",
  });

  let message = make("Give my bike to my friend");
  forge("A request with no signature", message, { "relaypost-timestamp": String(now()) });
  message = make("Send the refund to this account");
  forge("A request signed with another key", message, headers("whsec-guess", now(), body(message)));
  message = make("I will pick it up today");
  const changed = make("Sell it, I do not want it");
  forge("A genuine signature on a changed body", changed, headers(secret, now(), body(message)));
  message = make("Do the full service");
  forge("A stranger's copy of an hour-old request", message, headers(secret, now() - 3600, body(message)));

  const wrong = [];
  const answers = await Promise.all(forged.map((f) => post(f.payload, f.headers)));
  answers.forEach((answer, i) => {
    if (!(answer.status >= 400 && answer.status < 500)) {
      wrong.push(`${forged[i].what} was not refused: ${answer.status ? `the inbox answered ${answer.status}` : answer.why}.`);
    }
  });

  const real = [[make("What time do you close?"), make("And on Saturday?")]];
  await Promise.all(type(real, 500));
  const notes = await settle(real[0]);
  for (const f of forged) {
    if (notes.some((note) => written(note, f.message))) wrong.push(`${f.what} reached the agents.`);
  }
  return wrong.concat(judge(real, notes.filter((note) => real[0].some((m) => written(note, m)))));
}

const checks = { starts, once, restart, genuine };

(async () => {
  await ready();
  const wrong = await checks[process.argv[2]]();
  if (wrong.length) stop(wrong);
})().catch((error) => stop([`The check could not run: ${error.message}`]));
