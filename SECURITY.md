# Security

## What is in scope

- The SDKs and the CLI in this repository.
- The public Pumvox API they call, including the license check and the swap route's origin gate.
- The sign-in message and the Pumvox key format described in [docs/director-cut.md](docs/director-cut.md).

## How to report

Please do not open a public issue for a vulnerability. Open a private report with GitHub's **Report a vulnerability**
button on the Security tab of this repository. Say what you found, how to reproduce it and what it could reach.

We answer within three days and keep you posted until it is fixed. Please give us time to ship a fix before you tell
anyone else.

## By design

- Pumvox never holds a key that can move funds. Swaps are signed by the visitor's wallet in the browser.
- The sign-in message signs no transaction and moves nothing; a Pumvox key only proves which wallet signed it.
- Nothing about a visitor is stored on the server.
- The SDKs only read.
