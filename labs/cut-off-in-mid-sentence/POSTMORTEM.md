## What was broken

1. **The proxy wrote itself into the route of every call**, in the `Record-Route` header, so that later messages of the call would pass through it.
2. **On the Farrowline side it wrote an address where nothing listens.** The `advertise` setting of that socket named port 5080. The proxy listens on 5060.
3. **The call still connected**, because the answer travels back the way the request came and needs no route.
4. **The ACK did not arrive.** It is the first message that the customer's phone sends along the route. It went to port 5080, and the desk never saw it.
5. **The desk kept sending its answer**, and after 64 times its base timer, T1, it gave up and sent BYE. With the usual T1 of 500 ms, that is 32 seconds.

## Why the simple repairs fail

A longer timer gives the lost message more time to stay lost, and calls end later. Restarting the proxy brings it back with the same address. Dropping the desk's BYE at the proxy leaves a customer talking into a call that the desk has already closed.

## The trade-off in staying in the route

A proxy that records itself in the route sees every message of a call, so it can log, bill and end calls, and it must then be reachable, by the address it announces, for as long as each call lasts. A proxy that does not record itself is out of the path after the first answer: less to go wrong, and less that it knows. Here the desk cannot be reached from outside, so the proxy has to stay in.

## A call that ends this way

To a counter of answered calls, such a call is a success. The sign is in the order of messages: a BYE for a call whose ACK never passed. The reference fix remembers which calls were acknowledged and names the others.

## Where this comes from

This is a known failure, not a report of a real outage. The courier company and the phone companies are invented. [RFC 3261, section 13.3.1.4](https://www.rfc-editor.org/rfc/rfc3261#section-13.3.1.4) says what the answering side does when no ACK comes, and a [thread on the Kamailio users' list](https://lists.kamailio.org/pipermail/sr-users/2020-May/109217.html) shows the same symptom caused by an address in the route.

## Take this to work

- "Calls drop after about half a minute" means: look for the ACK.
- Read the `Record-Route` and `Route` headers, and ask of each address who has to reach it, and from where.
- Test a call by keeping it up, not only by connecting it.
