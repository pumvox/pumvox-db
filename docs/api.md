# The Pumvox API

Every page of Pumvox reads one public API. The SDKs in this repository wrap it; you can also call it with anything that
speaks HTTP.

- **Base:** `https://pumvox.fun/api`. The SDKs read `PUMVOX_API` to point somewhere else.
- **Reads need no account and no key.** One header matters, and only to the reel: a Pumvox key
  (`Authorization: Bearer vx_...`, or `x-pumvox-key: vx_...`) opens the Director's cut for a wallet that holds enough
  $VOX. See [director-cut.md](director-cut.md).
- **Answers are JSON.** Times are milliseconds since the epoch. Prices and sizes are USD unless a field says SOL. A field
  the source does not carry is `null`, never a guess.

## Errors

A failed call answers with a status and a plain sentence:

```json
{ "error": "That is not a Solana token address.", "code": null }
```

| Status | Code | Meaning |
|---|---|---|
| 400 | | the request is wrong; the sentence says how |
| 401 | `BAD_KEY` | a Pumvox key that is malformed, expired, made for another site or not signed by its wallet |
| 404 | `NOT_FOUND` | no coin with that address is trading |
| 429 | `RATE_LIMITED` | too many calls of one action from one address in a minute |
| 503 | `RPC`, `UPSTREAM` | a data source is not answering; the response carries `Retry-After: 15` |
| 504 | `TIMEOUT` | a data source took too long |

The SDKs retry twice on 429, 5xx and network errors, waiting for `Retry-After` when the server sends one.

## Limits and caching

Each action has its own limit per minute per IP address, and its own edge cache. The reel depends on who is calling,
so it is never cached for everyone.

| Action | Limit / min | Edge cache |
|---|---:|---:|
| `board` | 120 | 10 s |
| `coin` | 120 | 15 s |
| `holders` | 90 | 30 s |
| `reel` | 400 | private |
| `search` | 90 | 30 s |
| `quote` | 120 | 6 s |
| `holdings` | 90 | 8 s |
| `dev` | 90 | 30 s |
| `many` | 90 | 15 s |
| `sol` | 60 | 30 s |
| `license` `check` | 60 | private |

## GET /api/films

### `?action=board`

The four screens. Pump.fun coins only.

```json
{ "lists": { "now": [Coin], "premieres": [Coin], "soon": [Coin], "boxoffice": [Coin] }, "at": 1797250319232 }
```

| List | What it holds |
|---|---|
| `now` | Now showing: the pump.fun coins trading hardest this hour |
| `premieres` | Premieres: the newest pools |
| `soon` | Opening soon: coins on their bonding curve, closest to bonding first |
| `boxoffice` | Box office: the newest coins that bonded and still trade |

### `?action=coin&mint=<address>`

One coin in full: the figures the strip over every film prints.

| Field | |
|---|---|
| `mint`, `name`, `symbol`, `icon`, `decimals` | identity |
| `price`, `mcap`, `fdv`, `liquidity` | USD |
| `holders`, `supply`, `circ` | counts and token amounts |
| `launchpad`, `createdAt`, `dev` | where and when it was made, and the wallet that made it |
| `bonded`, `bondedAt`, `pool` | whether it left the curve, when, and its pool |
| `curve` | on the curve: `{ progress (percent), sol, emptied, mayhem }`; `null` once bonded |
| `change` | price change over `m5`, `h1`, `h6`, `h24` (percent) |
| `volume` | USD volume over `m5`, `h1`, `h24` |
| `traders24`, `holderChange24`, `flow1h` | activity: traders in 24 h, the holder count's change, the last hour's buys, sells and net buyers |
| `organic`, `organicLabel` | the source's organic trading score |
| `audit` | `mintOff`, `freezeOff` (authorities given up), `top10` (share of the ten largest holders), `devMints`, `devMigrations`, `botPct`, `bots`, `bundled`, `bundles`, `devFundedAt`, `iconReused` |

### `?action=holders&mint=<address>`

The largest holders (up to 60), each with the wallet that first funded it.

```json
{ "mint": "...", "holders": [{ "address": "...", "amount": 27620000, "pct": 2.82, "sol": 404.1,
  "tags": ["Influencer"], "categories": [], "funder": "74pj...", "fundedAt": 1797000000000, "pool": false }], "at": 0 }
```

`pool` is true for the bonding curve, an AMM pool or another program account. Pumvox leaves those out before it counts
clusters. See [funders.md](funders.md).

### `?action=reel&mint=<address>[&offset=&offsetTs=][&pages=8][&count=0]`

A batch of the coin's real trades, newest first.

| Param | |
|---|---|
| `offset`, `offsetTs` | where the batch starts: the `next` cursor of the previous batch; leave both out for the newest trades |
| `pages` | how many pages of 30 trades to read, 1 to 12 (default 8) |
| `count` | how many trades you already hold, so the plan's cap holds across batches |

```json
{
  "mint": "...",
  "trades": [{ "t": 1797180056000, "buy": true, "usd": 284.19, "sol": 1.98, "px": 0.0000041, "amt": 69300000,
               "w": "CRch...", "mev": false, "cat": [], "sig": "5x..." }],
  "next": { "offset": "1797180056000123", "offsetTs": "2026-12-13T17:20:56.000Z" },
  "locked": false, "end": false, "capped": false, "plan": "director", "cutoff": null, "preview": true, "at": 0
}
```

| Field | |
|---|---|
| `t` | time, ms |
| `buy` | true for a buy, false for a sell |
| `usd`, `sol` | the trade's size |
| `px` | USD price per token, `null` when the source marks the print invalid |
| `amt` | tokens |
| `w` | the wallet that traded |
| `mev` | the source flags the trade as MEV |
| `cat` | the source's categories for the wallet |
| `sig` | the transaction signature |
| `next` | the cursor for the next (older) batch, `null` at the end |
| `locked` | the Open plan's 24 hours ended inside this batch |
| `end` | the batch reached the coin's first trade |
| `capped` | the plan's trade cap was reached |
| `plan`, `cutoff`, `preview` | the plan this call was served on, its time cutoff, and whether the Director's cut is a preview for everyone |

Read batches until `next` is `null` or one of `locked`, `end` or `capped` is true. Every SDK's `film()` does it for you.
See [film.md](film.md).

### `?action=dev&mint=<address>`

What the coin's creator wallet holds of it right now, read on chain.

```json
{ "mint": "...", "dev": "CRch...", "amount": 0, "pct": 0 }
```

### `?action=search&q=<text>`

Coins by name, ticker or address: `{ "results": [Coin] }`.

### `?action=many&mints=a,b,c`

Up to 60 coins at once, without curves (the watchlist): `{ "coins": [Coin] }`.

### `?action=quote&mint=<address>&side=buy&sol=<SOL>` or `&side=sell&amount=<tokens>`

A swap quote. Nothing is signed.

```json
{ "side": "buy", "out": { "amount": 971200, "token": "MARO", "usd": 5.66 }, "inUsd": 5.71,
  "priceImpactPct": 1.04, "routes": ["Pump.fun Amm"], "at": 0 }
```

A buy spends 0 to 100 SOL.

### `?action=holdings&wallet=<address>`

A wallet's SOL and tokens, for the ticket.

### `?action=sol`

SOL in USD: `{ "usd": 140.2 }`.

## GET /api/license?action=check

The contract, the plans and, with a key, who you are.

```json
{
  "contract": "...", "live": true, "ticker": "VOX", "directorMin": 250000,
  "plans": { "open": { "name": "Open", "hours": 24, "trades": 6000 },
             "director": { "name": "Director's cut", "hours": null, "trades": 30000 } },
  "caller": { "wallet": null, "plan": "open", "preview": false, "held": null, "need": 250000, "expiresAt": null }
}
```

## POST /api/swap

The ticket's two steps: an unsigned swap transaction for the visitor's wallet, then handing the signed transaction on to
land it. It answers only the Pumvox site itself (its origin is checked), so nothing else can build transactions through
it. The SDKs do not call it. Your wallet signs every swap in your browser; Pumvox never sees a key.

## GET /api/logo?cid=<ipfs cid>

A coin picture stored on IPFS, fetched by Pumvox from fixed public gateways raced against each other. The server only
builds gateway addresses from the content id, never from an address in the query. Cached at the edge for a week.
