Marigold & Fern sells tea by post. The shop puts every order on a Kafka topic, and two senders take orders from it and ask the mail service to send each customer a confirmation.

This morning customers are writing in. Some have had **the same confirmation several times**. Others ordered hours ago and have had **nothing**. Both senders are running, and mail is going out all the time.

Find out why, get every order confirmed, and make sure a sender that fails half way does no harm.

## What you have

- `sender/`: your code. `sender.py` sends the confirmations, `settings.py` holds its settings and `MAIL.md` describes the mail service.
- `shop/`: the shop, the mail service and the harness the checks use. They are not yours, so leave them as they are.
- `refault logs sender` shows what the senders do. `refault shell` opens a shell next to Kafka: the tools are in `/opt/kafka/bin`, and `wget -qO- mail:8000/stats` asks the mail service what customers received.
- `refault check` rebuilds the sender before it tests. To run your change against the live shop, run `refault start the-queue-that-never-shrinks` again.

## What must be true when you finish

- Every order is confirmed, and confirmed once.
- When the mail service takes four times as long, work still gets finished and recorded every few seconds.
- A sender can be killed at any moment, or another one started, and no customer is left out or written to twice.

Keep reading `BOOTSTRAP`, `TOPIC`, `GROUP` and `MAIL_URL` from the environment: the checks set them to try your sender on a topic and a mail service of their own.
