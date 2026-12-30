import os

BOOTSTRAP = os.environ.get("BOOTSTRAP", "kafka:9092")
TOPIC = os.environ.get("TOPIC", "orders")
GROUP = os.environ.get("GROUP", "confirmations")
MAIL_URL = os.environ.get("MAIL_URL", "http://mail:8000")

# Few enough that even on a slow mail day a batch is done, and recorded, well
# inside the time allowed between two asks.
BATCH_SIZE = 20
MAX_POLL_INTERVAL_MS = 10000
