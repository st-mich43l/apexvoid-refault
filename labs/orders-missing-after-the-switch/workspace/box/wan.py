"""The link between the sites. GET :9000/cut breaks it, GET :9000/heal mends it."""

import asyncio

ROUTES = {
    5432: ("db-east", 5432),  # from West to the East database
    5433: ("db-west", 5432),  # from East to the West database
    8000: ("shop-east", 8000),  # from West to the East shop server
}
broken = False
open_ends = set()


async def carry(reader, writer):
    try:
        while data := await reader.read(65536):
            writer.write(data)
            await writer.drain()
    except OSError:
        pass
    finally:
        writer.close()


async def link(destination, reader, writer):
    if broken:
        writer.close()
        return
    try:
        far_reader, far_writer = await asyncio.open_connection(*destination)
    except OSError:
        writer.close()
        return
    ends = {writer, far_writer}
    open_ends.update(ends)
    await asyncio.gather(carry(reader, far_writer), carry(far_reader, writer))
    open_ends.difference_update(ends)


async def control(reader, writer):
    global broken
    words = (await reader.readline()).split()
    if len(words) > 1 and words[1] in (b"/cut", b"/heal"):
        broken = words[1] == b"/cut"
        if broken:
            for end in list(open_ends):
                end.close()
        print("the link is down" if broken else "the link is up", flush=True)
    body = b"down" if broken else b"up"
    writer.write(b"HTTP/1.1 200 OK\r\nContent-Length: %d\r\nConnection: close\r\n\r\n%s" % (len(body), body))
    await writer.drain()
    writer.close()


async def main():
    for port, destination in ROUTES.items():
        await asyncio.start_server(lambda r, w, d=destination: link(d, r, w), "0.0.0.0", port)
    await asyncio.start_server(control, "0.0.0.0", 9000)
    await asyncio.Event().wait()


asyncio.run(main())
