"""Wallet passes. The database numbers each pass, and the vendor signs it."""

import signer
from db import Session
from models import WalletPass


def issue(code: str) -> str:
    with Session.begin() as session:
        wallet_pass = WalletPass(ticket_code=code)
        session.add(wallet_pass)
        session.flush()  # The database gives the pass its number.
        wallet_pass.signature = signer.sign(code, wallet_pass.id)
    return wallet_pass.signature
