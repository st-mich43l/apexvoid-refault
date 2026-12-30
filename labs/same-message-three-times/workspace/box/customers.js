// The shop's customer system. Another team runs it.
const http = require("node:http");
const { nameFor } = require("./names.js");

const TAKES = [7000, 3500, 4000]; // In turn, for each customer.
const asked = new Map();

http
  .createServer((request, response) => {
    const phone = decodeURIComponent(request.url.replace("/customers/", ""));
    if (!request.url.startsWith("/customers/") || !phone) return response.writeHead(404).end();
    const count = asked.get(phone) ?? 0;
    asked.set(phone, count + 1);
    const took = TAKES[count % TAKES.length];
    setTimeout(() => {
      console.log(`looked up ${phone} in ${took} ms`);
      response.writeHead(200, { "content-type": "application/json" }).end(JSON.stringify({ name: nameFor(phone) }));
    }, took);
  })
  .listen(8000);
