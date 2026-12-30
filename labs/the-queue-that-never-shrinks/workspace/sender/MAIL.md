# The mail service

`POST /send` with a JSON body such as `{"order": "A-1042", "to": "ana@example.com"}`
sends one confirmation. It takes a moment, and longer on a busy day.

If the request carries an `Idempotency-Key` header, the service sends at most one
confirmation for each key. A repeated key is answered `200` and nothing is sent.

`GET /stats` counts the orders confirmed and those confirmed more than once.
