from datetime import datetime

from sqlalchemy import DateTime
from sqlalchemy.orm import DeclarativeBase, Mapped, mapped_column


class Base(DeclarativeBase):
    pass


class Event(Base):
    __tablename__ = "events"

    id: Mapped[int] = mapped_column(primary_key=True)
    name: Mapped[str]


class Ticket(Base):
    __tablename__ = "tickets"

    code: Mapped[str] = mapped_column(primary_key=True)
    event_id: Mapped[int]
    order_id: Mapped[int]
    holder: Mapped[str]
    seat: Mapped[str]
    used_at: Mapped[datetime | None] = mapped_column(DateTime(timezone=True))


class WalletPass(Base):
    __tablename__ = "wallet_passes"

    id: Mapped[int] = mapped_column(primary_key=True)
    ticket_code: Mapped[str]
    signature: Mapped[str | None]
