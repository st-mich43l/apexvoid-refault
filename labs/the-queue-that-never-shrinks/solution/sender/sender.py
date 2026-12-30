"""Sends a confirmation for every order placed."""

import json
import logging
import urllib.request

from confluent_kafka import Consumer, KafkaException

import settings

logging.basicConfig(format="%(asctime)s %(message)s", level=logging.INFO)
log = logging.getLogger("sender")


def send(order):
    # The same order always carries the same key, so asking again is harmless.
    request = urllib.request.Request(
        settings.MAIL_URL + "/send",
        data=json.dumps(order).encode(),
        headers={"Content-Type": "application/json", "Idempotency-Key": order["order"]},
    )
    urllib.request.urlopen(request, timeout=10).close()


def main():
    consumer = Consumer(
        {
            "bootstrap.servers": settings.BOOTSTRAP,
            "group.id": settings.GROUP,
            "auto.offset.reset": "earliest",
            "enable.auto.commit": False,
            "session.timeout.ms": 6000,
            "max.poll.interval.ms": settings.MAX_POLL_INTERVAL_MS,
        }
    )
    consumer.subscribe([settings.TOPIC])
    while True:
        batch = []
        for message in consumer.consume(num_messages=settings.BATCH_SIZE, timeout=1.0):
            if message.error():
                log.warning("kafka: %s", message.error().str())
            else:
                batch.append(message)
        if not batch:
            continue
        for message in batch:
            send(json.loads(message.value()))
        try:
            consumer.commit(asynchronous=False)
            log.info("sent %d confirmations and recorded it", len(batch))
        except KafkaException as error:
            log.warning("sent %d confirmations, could not record it: %s", len(batch), error.args[0].str())


if __name__ == "__main__":
    main()
