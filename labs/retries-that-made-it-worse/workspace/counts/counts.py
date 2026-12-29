"""The counts team's service: how many readers have a book on their shelf.
It is not ours: leave it as it is.

Each worker reads one count at a time from the database, in the order the calls
arrived. It does not notice that a caller has stopped waiting until it replies."""

import asyncio
import json
import os
import time

SECONDS_PER_CALL = 0.02  # One worker answers 50 calls a second.
MOST_WAITING = 150  # Beyond this, the call that has waited longest is dropped.
STALL_AFTER, STALL_SECONDS = 20, 8

waiting: asyncio.Queue = asyncio.Queue()
seen = {"calls": 0, "answered": 0, "too late": 0, "dropped": 0}
stalled_until = 0.0


async def worker():
    due = time.monotonic()
    while True:
        reader, writer, book = await waiting.get()
        due = max(due + SECONDS_PER_CALL, time.monotonic() - 0.2, stalled_until)
        await asyncio.sleep(max(0, due - time.monotonic()))
        if reader.at_eof():
            seen["too late"] += 1
        else:
            seen["answered"] += 1
        reply(writer, 200, {"book": book, "readers": 40 + sum(book.encode()) % 900})


def reply(writer, status, body):
    content = json.dumps(body).encode()
    head = f"HTTP/1.1 {status} -\r\nContent-Length: {len(content)}\r\nConnection: close\r\n\r\n"
    if not writer.is_closing():
        writer.write(head.encode() + content)
        writer.close()


async def serve(reader, writer):
    try:
        request = (await reader.readuntil(b"\r\n\r\n")).decode()
        path = request.split()[1]
    except (OSError, asyncio.IncompleteReadError, IndexError):
        return writer.close()
    if path == "/health":
        return reply(writer, 200, {"status": "ok"})
    seen["calls"] += 1
    if waiting.qsize() >= MOST_WAITING:
        seen["dropped"] += 1
        waiting.get_nowait()[1].close()
    waiting.put_nowait((reader, writer, path.rsplit("/", 1)[-1]))


async def report():
    while True:
        await asyncio.sleep(5)
        print(
            f"{time.strftime('%H:%M:%S')} counts: in the last 5 s {seen['calls']} calls, {seen['answered']} answered, "
            f"{seen['too late']} answered after the caller had gone, {seen['dropped']} dropped unanswered. "
            f"{waiting.qsize()} waiting now."
        )
        for key in seen:
            seen[key] = 0


async def stall():
    global stalled_until
    await asyncio.sleep(STALL_AFTER)
    stalled_until = time.monotonic() + STALL_SECONDS
    print(f"{time.strftime('%H:%M:%S')} counts: database failover, nothing is answered for {STALL_SECONDS} s")
    await asyncio.sleep(STALL_SECONDS)
    print(f"{time.strftime('%H:%M:%S')} counts: failover finished, answering again")


async def main():
    workers = [asyncio.create_task(worker()) for _ in range(int(os.environ.get("WORKERS", "1")))]
    server = await asyncio.start_server(serve, "0.0.0.0", 8000, backlog=256)
    await asyncio.gather(server.serve_forever(), report(), stall(), *workers)


asyncio.run(main())
