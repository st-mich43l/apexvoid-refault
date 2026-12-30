## What was broken

1. **The school was moving to a new signing key.** Timetable and grades had moved. Library and lunch had not.
2. **The older key was marked to be kept**, for that reason.
3. **The nightly job looked only at its age.** It stopped publishing it.
4. **Apps trust the published keys.** Within seconds they refused every token the older key had signed: last week's sessions in all four apps.
5. **The sign-in service still had the private half.** For library and lunch it went on signing with a key that no app would accept, so signing in again changed nothing there.

## Why the simple repairs fail

Turning off signature checks lets everyone in, including people who were never signed in. Asking everyone to sign in again, or pointing every app at the new key, leaves last week's sessions refused. Stopping the job means keys are never retired, and a leaked key then works for as long as anyone trusts it.

## What it takes to prove a key unused

A mark is a promise someone remembered to make. Use is a fact you can look up: what the service signs with today, and whether any token it signed can still be valid. The reference job asks for both. Publishing a removal in two steps helps too: stop publishing, wait for complaints while it is one line to undo, and only later delete.

## Where this comes from

The mechanism is taken from Microsoft's public report of the authentication errors of 15 March 2021 (tracking ID [LN01-P8Z](https://s3.documentcloud.org/documents/20515443/authentication-errors-across-multiple-microsoft-services-tracking-id-ln01-p8z.pdf)). A key had been marked to be retained for longer than usual, during a migration, and a fault made the automation ignore that and remove it. The school, its apps and everything else here are invented and far smaller.

## Take this to work

- Make automated deletion check use, not only age.
- Make a removal reversible: the repair here is possible because the public half was saved.
- Know how long the things that trust you cache what you publish. It sets how fast a mistake spreads and how fast the repair does.
