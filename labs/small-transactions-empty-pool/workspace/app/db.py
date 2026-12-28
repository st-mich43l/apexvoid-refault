import os

from sqlalchemy import create_engine
from sqlalchemy.orm import sessionmaker

POOL_SIZE = int(os.environ.get("POOL_SIZE", "5"))
MAX_OVERFLOW = int(os.environ.get("MAX_OVERFLOW", "0"))
POOL_TIMEOUT = float(os.environ.get("POOL_TIMEOUT", "1"))

engine = create_engine(
    os.environ["DATABASE_URL"],
    pool_size=POOL_SIZE,
    max_overflow=MAX_OVERFLOW,
    pool_timeout=POOL_TIMEOUT,
)
Session = sessionmaker(engine, expire_on_commit=False)
