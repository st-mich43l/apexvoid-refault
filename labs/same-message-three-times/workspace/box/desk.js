// The desk the support agents read. Another team runs it. It shows what it is
// given, in the order it was given it.
const http = require("node:http");

const notes = [];

http
  .createServer(async (request, response) => {
    if (request.url !== "/notes") return response.writeHead(404).end();
    if (request.method === "GET") {
      return response.writeHead(200, { "content-type": "application/json" }).end(JSON.stringify(notes));
    }
    if (request.method !== "POST") return response.writeHead(405).end();
    let note;
    try {
      const chunks = [];
      for await (const chunk of request) chunks.push(chunk);
      note = JSON.parse(Buffer.concat(chunks));
    } catch {
      return response.writeHead(400).end("a note is a JSON object\n");
    }
    const { conversation, from, name, text } = note ?? {};
    if (![conversation, from, text].every((value) => typeof value === "string")) {
      return response.writeHead(400).end("a note needs conversation, from, name and text\n");
    }
    notes.push({ at: new Date().toISOString().slice(11, 19), conversation, from, name, text });
    console.log(`note ${notes.length}: ${name ?? "(no name)"}: “${text}”`);
    response.writeHead(201).end();
  })
  .listen(8000);
