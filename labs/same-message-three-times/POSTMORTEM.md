## What was broken

1. **The inbox did all its work before it answered.** It looked the customer up, which took seconds, put the message on the desk, and only then said 200.
2. **Relaypost waits three seconds.** With no answer it counts the attempt as failed and sends the event again, twice more.
3. **Nothing was failing.** Every attempt was still being worked on, so each one reached the desk: three copies of one message.
4. **The attempts finished in any order.** Lookups take different times, so a later message often got to the agents first.
5. **The inbox never asked who was calling.** Anyone who could reach the address could write to the agents as any customer.

## Why the simple repairs fail

Answering first and doing the work afterwards, with the event held in memory, loses every message that was waiting when the inbox restarts, after Relaypost has been told it arrived. Remembering seen ids in memory forgets them at the same moment, so a later resend is doubled. Accepting everything and doing nothing keeps Relaypost happy and the desk empty. Removing the lookup makes the inbox quick and leaves agents without a name. Working on events side by side keeps them quick and still out of order.

## The shape of the fix

Check that the request is genuine. Write it down. Answer. Then work from what you wrote, and mark it when it is done. The id decides whether an event is new, and writing it down is also how you remember it.

## What this does not solve

- The inbox can stop between putting a note on the desk and marking the event done. It would then put the note there again. Only the desk can close that gap, by accepting the event id and refusing it twice.
- Order here is the order of arrival. If a first attempt fails and the next message gets through before it is sent again, they arrive the other way round. A sender that numbers its events lets you wait for the missing one.

## Where this comes from

The mechanism follows Slack's public documentation of its [Events API](https://docs.slack.dev/apis/events-api/), which asks for an answer "within three seconds", says that a delivery with no answer in time is sent again, and advises queueing events instead of processing them as they arrive. It is documentation, not the report of an outage. The shop, Relaypost, its rules and its timings are invented.

## Take this to work

- A caller's time limit is part of your interface. Slow work belongs after the answer, and the answer belongs after the work is written down.
- Expect every event more than once, and at any time.
- Check signatures over the bytes you received, not over what you parsed from them.
- Test with the slow dependency slow.
