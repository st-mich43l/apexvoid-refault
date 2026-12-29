"""The check-in API behind the door scanners."""

import logging

from fastapi import FastAPI, HTTPException
from fastapi.responses import JSONResponse
from pydantic import BaseModel
from sqlalchemy.exc import TimeoutError as PoolTimeout

import passes
import store
from db import MAX_OVERFLOW, POOL_SIZE, engine

log = logging.getLogger("uvicorn.error")
app = FastAPI(title="Gatepost check-in")


class CheckIn(BaseModel):
    code: str


@app.exception_handler(PoolTimeout)
def busy(request, error):
    log.error("%s %s: %s", request.method, request.url.path, error)
    return JSONResponse({"detail": "busy, please scan again"}, status_code=503)


@app.get("/health")
def health():
    return {"status": "ok"}


@app.get("/health/pool")
async def pool_health():
    # Reads counters only: it has to answer when no connection is free.
    capacity = POOL_SIZE + MAX_OVERFLOW
    in_use = engine.pool.checkedout()
    return JSONResponse({"in_use": in_use, "capacity": capacity}, status_code=503 if in_use >= capacity else 200)


@app.post("/checkins")
def check_in(body: CheckIn):
    admission = store.admit(body.code)
    if admission is None:
        if not store.exists(body.code):
            raise HTTPException(404, "unknown ticket")
        raise HTTPException(409, "already used")

    ticket = admission.ticket
    return {
        "ticket": ticket.code,
        "holder": ticket.holder,
        "seat": ticket.seat,
        "event": admission.event,
        "party": [
            {"holder": t.holder, "seat": t.seat, "checked_in": t.used_at is not None} for t in admission.party
        ],
        "admitted": admission.admitted,
        "pass": passes.sign(ticket.code, admission.pass_number),
    }
