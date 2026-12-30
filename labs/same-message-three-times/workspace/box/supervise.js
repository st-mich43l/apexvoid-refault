// Keeps the inbox running, and restarts it when a check asks. Nothing to fix here.
const { spawn } = require("node:child_process");
const http = require("node:http");

let child;
let stopped = () => {};

function start() {
  child = spawn("node", ["/app/server.js"], { stdio: "inherit" });
  child.on("exit", (code, signal) => {
    console.log(`inbox: stopped (${signal ?? `exit ${code}`}), starting again`);
    child = null;
    stopped();
    setTimeout(start, 2000);
  });
}

http
  .createServer((request, response) => {
    if (request.url !== "/restart") return response.writeHead(404).end();
    if (!child) return response.end("already restarting\n");
    stopped = () => response.end("stopped\n");
    child.kill("SIGKILL");
  })
  .listen(9000);

start();
