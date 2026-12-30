// How Relaypost signs and sends, as inbox/relaypost.md describes.
const crypto = require("node:crypto");

const URL = "http://inbox:8080/webhooks/relaypost";
const WAIT = 3000;
const AGAIN = [1000, 10000]; // Before the second and the third attempt.

const sleep = (ms) => new Promise((done) => setTimeout(done, ms));
const hex = (bytes) => crypto.randomBytes(bytes).toString("hex");

const event = (from, conversation, text) => ({
  id: `evt_${hex(6)}`,
  type: "message.received",
  data: { conversation, from, text },
});

// The body as it goes over the wire, spaces and all.
const body = (message) => `${JSON.stringify(message, null, 2)}\n`;

const sign = (secret, stamp, payload) =>
  `v1=${crypto.createHmac("sha256", secret).update(`${stamp}.${payload}`).digest("hex")}`;

const now = () => Math.floor(Date.now() / 1000);

// One request. Says the status, or why there was none.
async function post(payload, headers) {
  const started = Date.now();
  try {
    const answer = await fetch(URL, {
      method: "POST",
      headers: { "content-type": "application/json", ...headers },
      body: payload,
      signal: AbortSignal.timeout(WAIT),
    });
    await answer.arrayBuffer();
    return { status: answer.status, ms: Date.now() - started };
  } catch (error) {
    const why = error.name === "TimeoutError" ? `no answer within ${WAIT / 1000} s` : "could not connect";
    return { why, ms: Date.now() - started };
  }
}

const ok = (answer) => answer.status >= 200 && answer.status < 300;
const said = (answer) => (answer.status ? `answered ${answer.status} after ${answer.ms} ms` : answer.why);

// Every attempt for one event. `lost` pretends the first good answer never arrived.
async function deliver(message, { lost = false, log = () => {} } = {}) {
  const attempts = [];
  const payload = body(message);
  for (let attempt = 1; attempt <= AGAIN.length + 1; attempt++) {
    const stamp = now();
    const answer = await post(payload, {
      "relaypost-timestamp": String(stamp),
      "relaypost-signature": sign(process.env.RELAYPOST_SECRET, stamp, payload),
      "relaypost-attempt": String(attempt),
    });
    attempts.push(answer);
    const missed = lost && ok(answer);
    lost = lost && !ok(answer);
    const last = attempt > AGAIN.length;
    const done = ok(answer) && !missed;
    log(
      `${message.id} “${message.data.text}” attempt ${attempt}: ${said(answer)}` +
        (missed ? ", but the answer was lost on the way" : "") +
        (done ? "" : last ? ", giving up" : ", will send again"),
    );
    if (done || last) break;
    await sleep(AGAIN[attempt - 1]);
  }
  return attempts;
}

module.exports = { body, deliver, event, hex, now, ok, post, sign, sleep };
