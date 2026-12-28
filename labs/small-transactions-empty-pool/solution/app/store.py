"""Database access. A check-in is one short transaction with a handful of statements."""

from dataclasses import dataclass

from sqlalchemy import func, select, update

from db import Session
from models import Event, Ticket, WalletPass


@dataclass
class Admission:
    ticket: Ticket
    event: str
    party: list[Ticket]
    admitted: int
    pass_number: int


def admit(code: str) -> Admission | None:
    """Claims the ticket and reads what the door needs. None if it cannot be claimed."""
    with Session.begin() as session:
        # One statement tests and marks, so two doors cannot both claim a ticket.
        claim = update(Ticket).where(Ticket.code == code, Ticket.used_at.is_(None))
        ticket = session.scalar(claim.values(used_at=func.now()).returning(Ticket))
        if ticket is None:
            return None
        party = session.scalars(select(Ticket).where(Ticket.order_id == ticket.order_id).order_by(Ticket.code))
        party = list(party)
        event = session.scalar(select(Event.name).where(Event.id == ticket.event_id))
        used = (Ticket.event_id == ticket.event_id, Ticket.used_at.is_not(None))
        admitted = session.scalar(select(func.count()).select_from(Ticket).where(*used))
        wallet_pass = WalletPass(ticket_code=code)
        session.add(wallet_pass)
        session.flush()  # The database gives the pass its number.
        return Admission(ticket, event, party, admitted, wallet_pass.id)


def exists(code: str) -> bool:
    with Session.begin() as session:
        return session.get(Ticket, code) is not None
