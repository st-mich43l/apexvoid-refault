"""The check-in API behind the door scanners."""

import logging

from fastapi import FastAPI, HTTPException
from fastapi.responses import JSONResponse
from pydantic import BaseModel
from sqlalchemy.exc import TimeoutError as PoolTimeout

import passes
import store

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


@app.post("/checkins")
def check_in(body: CheckIn):
    ticket = store.find_ticket(body.code)
    if ticket is None:
        raise HTTPException(404, "unknown ticket")
    if ticket.used_at is not None:
        raise HTTPException(409, "already used")
    store.mark_used(ticket.code)

    party = [store.find_ticket(code) for code in store.codes_in_order(ticket.order_id)]
    wallet_pass = passes.issue(ticket.code)

    return {
        "ticket": ticket.code,
        "holder": ticket.holder,
        "seat": ticket.seat,
        "event": store.event_name(ticket.event_id),
        "party": [{"holder": t.holder, "seat": t.seat, "checked_in": t.used_at is not None} for t in party],
        "admitted": store.admitted_count(ticket.event_id),
        "pass": wallet_pass,
    }
