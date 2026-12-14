# The film

A film is a coin's real trades, every one of them, replayed in 3D. Nothing in it is sampled or smoothed: each cube is one
trade that happened on chain.

## Where the trades come from

The reel is read backwards from the newest trade, a batch at a time (`/api/films?action=reel`, see [api.md](api.md)).
The server reads the trades feed 30 trades a page and up to 12 pages a call. It trims each trade to what the film
draws (time, side, USD, SOL, price, tokens, wallet, MEV flag, transaction) and pages back with the feed's cursor.
Older pages never change, so the server keeps them for ten minutes; the newest page for five seconds.

The browser asks for batches and spools the reel as they land, so a film starts playing before it is complete. The
SDKs' `film()` reads the same batches until one of four things ends the film:

| Ends with | Meaning |
|---|---|
| `end` | the coin's first trade: the film is complete, opening scene included |
| `locked` | the Open plan's 24 hours ended; older scenes need the Director's cut |
| `capped` | the plan's trade cap: 6,000 trades on the Open plan, 30,000 on the Director's cut |
| no `next` | the feed has nothing older |

## How a trade becomes a cube

| Axis | What it shows |
|---|---|
| **x** | time, from the film's first trade on the left to its last on the right |
| **y** | price on a log scale. The range runs from the 1st to the 99th percentile of the film's prices, so one odd print cannot flatten the rest |
| **z** | the wallet. The 48 wallets that traded the most USD stand at the front, one layer each, the busiest first; the crowd stands behind them |
| **size** | the trade's USD, by cube root: `0.06 + 0.26 x cbrt(usd / largest trade)`, so a whale's buy is big without hiding everyone else |
| **colour** | cyan `#3f9bff` for a buy, red `#ff3b4e` for a sell. Trades of the [cast](cast.md) are lit in their role's colour (the dev lime), the crowd is dimmer |

A white line runs in front of the cubes: the median price of up to 240 slices of time. Trades routed through different
pools print a little apart; the median keeps the line on the coin, not on the routing.

## Watching it

- **Play** replays the coin from its first trade in the reel to its last, at **0.5x, 1x, 2x or 4x**.
- **Scrub** moves the playhead; the times at both ends and at the playhead are US Eastern.
- **Front to side** turns the camera from the flat chart everyone knows to the side, where the wallet layers show.
- **Glasses** renders the reel in red and cyan for real 3D glasses ([anaglyph.md](anaglyph.md)).
- Point at a cube to see its trade: time, side, size, price and the wallet. Every trade on the tape links to its
  transaction.

## Around the reel

- **The strip** over every film: price, 24 h change, market cap, 24 h volume, liquidity, holders, the bonding curve or
  when the coin graduated, age, the top 10 share, what the dev holds right now (read on chain), mint and freeze
  authority, the organic score, what bots and bundles hold. A figure the data does not carry is a dash.
- **The tape:** new trades join the film every 6 seconds, each with its wallet and, when it has one, its role.
- **Wallet layers:** the film's wallets front to back, each with what it bought, sold, netted and still holds.
- **Holders:** the largest holders with the wallet that funded each ([funders.md](funders.md)).
- **The ticket:** a quote with its price impact, then your wallet signs the swap. Pumvox never holds a key.

## In a terminal

`pumvox film <mint>` draws the same film with blocks: time left to right, price bottom to top on a log scale, cyan
where buys outweigh sells, red where sells do, a bigger block for more dollars, and one letter on each named wallet's
biggest trade (D dev, W whale, T sold the top, B bought the dip, + best exit, - worst exit, H never sold). In a
terminal it plays over eight seconds; `--static` prints the last frame.
