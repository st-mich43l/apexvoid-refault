import os

BOOTSTRAP = os.environ.get("BOOTSTRAP", "kafka:9092")
TOPIC = os.environ.get("TOPIC", "orders")
GROUP = os.environ.get("GROUP", "confirmations")
MAIL_URL = os.environ.get("MAIL_URL", "http://mail:8000")

BATCH_SIZE = 500
MAX_POLL_INTERVAL_MS = 10000
