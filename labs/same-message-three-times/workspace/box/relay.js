// Relaypost: sends this morning's messages, then whatever `send` asks it to.
const http = require("node:http");
const { deliver, event, hex, sleep } = require("./relaypost.js");
const { PHONES } = require("./names.js");

const MORNING = [
  ["ana", "My bike is still with you"],
  ["ana", "I need it by Friday"],
  ["ana", "Sorry, make that Thursday"],
  ["tom", "The back brake still squeaks"],
  ["tom", "Please call me before you change anything"],
  ["mei", "Please cancel my booking"],
  ["mei", "Keep it after all, I can come"],
];

const log = (line) => console.log(`${new Date().toISOString().slice(11, 19)} ${line}`);
const conversations = new Map(Object.values(PHONES).map((phone) => [phone, `cnv_${hex(3)}`]));

function send(who, text) {
  const from = PHONES[who.toLowerCase()];
  if (!from || typeof text !== "string") throw new Error("unknown customer");
  const message = event(from, conversations.get(from), text);
  deliver(message, { log });
  return message.id;
}

async function inboxAnswers() {
  for (;;) {
    try {
      await fetch("http://inbox:8080/", { signal: AbortSignal.timeout(1000) });
      return;
    } catch {
      await sleep(500);
    }
  }
}

http
  .createServer(async (request, response) => {
    if (request.method !== "POST" || request.url !== "/send") return response.writeHead(404).end();
    try {
      const chunks = [];
      for await (const chunk of request) chunks.push(chunk);
      const { who, text } = JSON.parse(Buffer.concat(chunks));
      const id = send(who, text);
      response.writeHead(202).end(`sent as ${id}\n`);
    } catch {
      response.writeHead(400).end("who is Ana, Tom or Mei\n");
    }
  })
  .listen(8000);

(async () => {
  await inboxAnswers();
  await sleep(1000);
  for (const [who, text] of MORNING) {
    send(who, text);
    await sleep(800);
  }
})();
