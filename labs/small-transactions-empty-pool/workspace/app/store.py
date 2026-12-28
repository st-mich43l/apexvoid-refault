"""Database access. Each function opens and commits its own session, so no caller can forget to."""

from sqlalchemy import func, select, update

from db import Session
from models import Event, Ticket


def find_ticket(code: str) -> Ticket | None:
    with Session.begin() as session:
        return session.get(Ticket, code)


def mark_used(code: str) -> None:
    with Session.begin() as session:
        session.execute(update(Ticket).where(Ticket.code == code).values(used_at=func.now()))


def codes_in_order(order_id: int) -> list[str]:
    with Session.begin() as session:
        query = select(Ticket.code).where(Ticket.order_id == order_id).order_by(Ticket.code)
        return list(session.scalars(query))


def event_name(event_id: int) -> str:
    with Session.begin() as session:
        return session.get(Event, event_id).name


def admitted_count(event_id: int) -> int:
    with Session.begin() as session:
        query = select(func.count()).select_from(Ticket)
        return session.scalar(query.where(Ticket.event_id == event_id, Ticket.used_at.is_not(None)))
