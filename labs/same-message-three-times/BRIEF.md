Juniper Cycle Works repairs bicycles. Customers send messages to the shop, and Relaypost, a messaging company, posts each one to the shop's inbox. The inbox adds the customer's name and puts the message on the desk, where support agents read it.

This morning the agents see **each message three times**, and **sometimes in the wrong order**. One agent promised a bike for Friday to a customer who had already written that it must be Thursday.

Find out why, and put it right.

## What you have

- `inbox/server.js`: the inbox. It is yours, and you may add files next to it.
- `inbox/relaypost.md`: Relaypost's rules for the address it posts to.
- The customer system and the desk belong to other teams, and you cannot change them. `GET http://customers:8000/customers/<phone>` answers `{"name": ...}`. The desk takes `POST http://desk:8000/notes` with `{"conversation", "from", "name", "text"}`.
- `/data` in the inbox keeps its files when the inbox restarts.
- `refault logs relay`, `inbox`, `desk` and `customers` show what each did.
- `refault shell` opens a shell in the inbox. `send Ana "Is it ready?"` sends a message as a customer, and `desk` shows what the agents see.
- A change takes effect when you run `refault check`, or `refault start same-message-three-times` again.

The `box` folder plays Relaypost and the other teams. There is nothing to fix in it.

## What must be true when you finish

- The agents see every message once, with the customer's name, and each customer's messages in the order they were written.
- That stays true when Relaypost sends a message again, and when the inbox restarts.
- A request that Relaypost did not send is refused, and never reaches the agents.

The checks write as customers of their own, and restart the inbox. They take a few minutes.
