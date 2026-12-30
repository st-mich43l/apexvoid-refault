# Relaypost webhooks

Relaypost sends one request for each event to the address you give:

    POST /webhooks/relaypost
    content-type: application/json
    relaypost-timestamp: 1798620000
    relaypost-signature: v1=5257a869e7...
    relaypost-attempt: 1

    {
      "id": "evt_8c1f0a2b9d41",
      "type": "message.received",
      "data": { "conversation": "cnv_51aa02", "from": "+44 7700 900101", "text": "Hello" }
    }

## What counts as delivered

Answer with a 2xx status within 3 seconds. Any other status is a failed attempt,
and so is no answer in time.

## Sending again

We try each event up to three times: again 1 second after a failed attempt, and
once more 10 seconds after that. Then we give up. We may also send an event again
that you have already answered, if your answer did not reach us. The `id` stays
the same.

## Checking that a request is ours

`relaypost-signature` is `v1=` followed by the HMAC-SHA256, in hexadecimal, of
the timestamp, a full stop and the body exactly as you received it. The key is
your signing secret, which is in `RELAYPOST_SECRET`. Every attempt is signed
anew. Refuse a timestamp more than 5 minutes from your clock.

## Order

Events are sent in the order they happen. We do not wait for one to be delivered
before we send the next.
