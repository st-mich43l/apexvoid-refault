Kestrel Couriers takes its customers' calls at one dispatch desk. The calls come in through two phone companies, **Elmtel** and **Farrowline**, and reach the desk through a proxy.

Customers say that a call **connects and sounds fine, then ends by itself** in the middle of a sentence. Only Farrowline customers say it. The dispatchers say they did not hang up.

Find out why, make calls last as long as the people on them want, and make sure that the next call like this does not go unnoticed.

## What you have

- `proxy/kamailio.cfg`: the proxy's configuration. `desk/pbx.conf`: the settings of the desk's phone system. Both are yours.
- `refault logs desk` shows what became of each call. `refault logs elmtel farrowline` shows what customers noticed. `refault logs proxy` shows the requests the proxy saw.
- `refault shell` opens a bench. `call farrowline` and `call elmtel --seconds 10` ring the desk as a customer would. `/traces` holds the messages each side sent and received: `elmtel.log` and `farrowline.log` for the customers, `desk.log` for the desk. `proxy.log` is there too.
- A change takes effect when you run `refault check`, or `refault start cut-off-in-mid-sentence` again.

The `box` folder builds the phones. There is nothing to fix in it.

The lab carries the messages that set calls up and end them. There is no audio.

## What must be true when you finish

- Calls through both companies are set up completely and stay up until somebody hangs up.
- Either side can hang up, and the other hears it.
- When the desk's phone system gives up on a call, as it does in this incident, the proxy's log names it: a line containing `CUT-OFF` and the call's Call-ID. Calls that end normally are never named.
