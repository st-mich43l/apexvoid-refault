## What was broken

1. **One certificate signed all the others.** Both of head office's server certificates came from the same issuing certificate, which the company root had signed for one year.
2. **It ran out at midnight.** A till checks every certificate from the server's up to the root it trusts. One expired link is enough, so everything signed by that certificate was refused at the same moment. The server certificates themselves were good for months.
3. **The monitor read one certificate per file.** `openssl x509` stops after the first, which is the server's own. The expired one was second in the same file.

Renewing the server certificates changes nothing, because the new ones are signed by the same expired certificate. Turning verification off would have brought the tills back and left them talking to anyone.

Signing the issuing certificate again **with the same key and name** keeps every certificate it had already signed valid. A new key works too, but then every server certificate has to be signed again.

## What happened at Mozilla

Firefox required add-ons to be digitally signed. Nearly all of them shared one intermediate certificate, which expired just after 01:00 UTC on May 4, 2019, and add-ons signed with it could no longer be verified. Firefox checked add-ons about once a day, at different times for different people, so users lost them at different moments.

Mozilla issued a new intermediate with the same subject name and public key, so the existing signatures were still good, and pushed it to browsers. Its post-mortem found that the team running the signing system knew the certificate was expiring but believed Firefox ignored expiry dates, and that testing did not cover certificate expiry.

Read the [account of the fix](https://hacks.mozilla.org/2019/05/technical-details-on-the-recent-firefox-add-on-outage/) and the [post-mortem](https://hacks.mozilla.org/2019/07/add-ons-outage-post-mortem-result/).

## Take this to work

- List every certificate you depend on, including the ones between your server's and the root.
- Alert weeks ahead, and check the alert itself with a certificate that is about to expire.
- When the pressure is on, fix the certificate, not the check.
