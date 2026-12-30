// The inbox for customer messages. Relaypost posts each one here, and the
// support agents read them on the desk.
const crypto = require("node:crypto");
const http = require("node:http");
const { DatabaseSync } = require("node:sqlite");

const CUSTOMERS = "http://customers:8000/customers/";
const DESK = "http://desk:8000/notes";
const SECRET = process.env.RELAYPOST_SECRET;

// Every event that was answered for, and whether the agents have it yet.
const store = new DatabaseSync("/data/inbox.db");
store.exec(`CREATE TABLE IF NOT EXISTS events (
  n INTEGER PRIMARY KEY,
  id TEXT NOT NULL UNIQUE,
  body TEXT NOT NULL,
  done INTEGER NOT NULL DEFAULT 0
)`);
const keep = store.prepare("INSERT OR IGNORE INTO events (id, body) VALUES (?, ?)");
const finish = store.prepare("UPDATE events SET done = 1 WHERE id = ?");

async function lookUp(phone) {
  const answer = await fetch(CUSTOMERS + encodeURIComponent(phone));
  if (!answer.ok) throw new Error(`the customer system answered ${answer.status}`);
  return answer.json();
}

async function showAgents(note) {
  const answer = await fetch(DESK, { method: "POST", body: JSON.stringify(note) });
  if (!answer.ok) throw new Error(`the desk answered ${answer.status}`);
}

async function handle(event) {
  const { conversation, from, text } = event.data;
  for (;;) {
    try {
      const { name } = await lookUp(from);
      await showAgents({ conversation, from, name, text });
      finish.run(event.id);
      console.log(`${event.id}: on the desk`);
      return;
    } catch (error) {
      console.error(`${event.id}: ${error.message}, trying again`);
      await new Promise((done) => setTimeout(done, 1000));
    }
  }
}

// One conversation is handled in the order it arrived. Others do not wait.
const queues = new Map();

function queue(event) {
  const key = event.data.conversation;
  const before = queues.get(key) ?? Promise.resolve();
  queues.set(key, before.then(() => handle(event)));
}

function fromRelaypost(headers, body) {
  const stamp = headers["relaypost-timestamp"];
  const mac = crypto.createHmac("sha256", SECRET).update(`${stamp}.`).update(body).digest("hex");
  const expected = Buffer.from(`v1=${mac}`);
  const given = Buffer.from(headers["relaypost-signature"] ?? "");
  return (
    given.length === expected.length &&
    crypto.timingSafeEqual(given, expected) &&
    Math.abs(Date.now() / 1000 - Number(stamp)) <= 300
  );
}

// Take up what was answered for but not finished before the last stop.
for (const row of store.prepare("SELECT body FROM events WHERE done = 0 ORDER BY n").all()) {
  queue(JSON.parse(row.body));
}

http
  .createServer(async (request, response) => {
    if (request.method !== "POST" || request.url !== "/webhooks/relaypost") {
      response.writeHead(404).end();
      return;
    }
    try {
      const chunks = [];
      for await (const chunk of request) chunks.push(chunk);
      const body = Buffer.concat(chunks);
      if (!fromRelaypost(request.headers, body)) {
        response.writeHead(401).end();
        return;
      }
      const event = JSON.parse(body);
      const fresh = keep.run(event.id, body.toString()).changes === 1;
      response.writeHead(200).end("ok\n");
      if (fresh) queue(event);
    } catch (error) {
      console.error(error.message);
      if (!response.headersSent) response.writeHead(500).end();
    }
  })
  .listen(8080, () => console.log("inbox: listening on port 8080"));
