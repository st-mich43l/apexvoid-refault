"""Wallet passes. The database numbers each pass, and the vendor signs it."""

from sqlalchemy import update

import signer
from db import Session
from models import WalletPass


def sign(code: str, number: int) -> str:
    signature = signer.sign(code, number)  # No session is open while we wait for the vendor.
    with Session.begin() as session:
        session.execute(update(WalletPass).where(WalletPass.id == number).values(signature=signature))
    return signature
