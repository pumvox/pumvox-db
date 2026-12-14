# Cast test vectors

`cast-vectors.json` holds the reference answers of the cast engine: each case is a list of trades, the options
(`dev`, `fromStart`), the cast the engine returns and the role it gives each named wallet. They were produced by the
engine the Pumvox site runs, and every SDK in this repository is tested against them.

| Case | What it covers |
|---|---|
| `pump-and-dump` | a full run with every role filled, a bot round trip and a partial seller |
| `newest-first-input` | the same trades handed over newest first, as the reel route sends them |
| `no-round-trips` | buys and one partial sell: no best or worst exit |
| `flat-tape` | a tape that never falls 10% under its high: no dip buyer |
| `float-dust` | float sums that leave dust: a round trip still closes |
| `dev-silent` | the dev never trades in the film and is still named |
| `empty` | no trades, no cast |

Wallet names are placeholders and the trades are made up for the test; they are not readings of any coin.

Compare numbers with a relative tolerance of 1e-9 and treat `null` as a value. Roles are listed in the order the
engine assigns them.
