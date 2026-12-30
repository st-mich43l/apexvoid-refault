// The inbox for customer messages. Relaypost posts each one here, and the
// support agents read them on the desk.
const http = require("node:http");

const CUSTOMERS = "http://customers:8000/customers/";
const DESK = "http://desk:8000/notes";

async function lookUp(phone) {
  const answer = await fetch(CUSTOMERS + encodeURIComponent(phone));
  if (!answer.ok) throw new Error(`the customer system answered ${answer.status}`);
  return answer.json();
}

async function showAgents(note) {
  const answer = await fetch(DESK, { method: "POST", body: JSON.stringify(note) });
  if (!answer.ok) throw new Error(`the desk answered ${answer.status}`);
}

async function receive(event) {
  const { conversation, from, text } = event.data;
  const started = Date.now();
  const { name } = await lookUp(from);
  const found = Date.now() - started;
  await showAgents({ conversation, from, name, text });
  console.log(`${event.id}: found ${name} in ${found} ms, on the desk after ${Date.now() - started} ms`);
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
      await receive(JSON.parse(Buffer.concat(chunks)));
      response.writeHead(200).end("ok\n");
    } catch (error) {
      console.error(error.message);
      response.writeHead(500).end();
    }
  })
  .listen(8080, () => console.log("inbox: listening on port 8080"));
