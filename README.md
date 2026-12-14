<p align="center"><img src="assets/hero.png" alt="Pumvox: every coin is a film, every wallet a role" width="100%"></p>

<h1 align="center"><img src="assets/logo.png" width="44" align="center"> Pumvox</h1>

<p align="center"><b>A 3D cinema for pump.fun coins.</b><br>Any coin's real trades replayed as voxels, the wallets that moved it named in its cast, and the funders behind its top holders one tab away.</p>

<p align="center">
  <a href="https://github.com/pumvox/pumvox-db/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/pumvox/pumvox-db/actions/workflows/ci.yml/badge.svg"></a>
  <a href="CHANGELOG.md"><img alt="Version 0.1.0" src="https://img.shields.io/badge/version-0.1.0-5ff850"></a>
  <a href="LICENSE"><img alt="License MIT" src="https://img.shields.io/badge/license-MIT-ff3b4e"></a>
  <img alt="Solana" src="https://img.shields.io/badge/Solana-pump.fun-3f9bff">
  <img alt="TypeScript" src="https://img.shields.io/badge/TypeScript-SDK-3178c6?logo=typescript&logoColor=white">
  <img alt="Python" src="https://img.shields.io/badge/Python-SDK-3776ab?logo=python&logoColor=white">
  <img alt="Go" src="https://img.shields.io/badge/Go-SDK-00add8?logo=go&logoColor=white">
  <img alt="Rust" src="https://img.shields.io/badge/Rust-SDK-b7410e?logo=rust&logoColor=white">
</p>

<p align="center">
  <a href="https://pumvox.fun">pumvox.fun</a> ·
  <a href="#01-the-film">The film</a> ·
  <a href="#02-the-cast">The cast</a> ·
  <a href="#03-the-funders">The funders</a> ·
  <a href="#04-four-screens">Screens</a> ·
  <a href="#05-3d-glasses">3D glasses</a> ·
  <a href="#06-the-way-in">The way in</a> ·
  <a href="#07-the-directors-cut">Director's cut</a> ·
  <a href="#08-in-your-terminal">Terminal</a> ·
  <a href="#the-sdks">SDKs</a> ·
  <a href="docs/api.md">API</a>
</p>

---

## What Pumvox is

A pump.fun chart shows you a price. It does not show you who moved it.

Pumvox replays any pump.fun coin from its real trades, every trade a cube in 3D, and names the wallets that played a
part: the dev, the first buyers, the whale, who sold near the top, who bought the dip, the best and the worst exit, the
biggest buyer who never sold. One tab down, it shows which wallet funded each of the top holders, and which of them
share a funder.

A film opens free, with no wallet. Paste a coin or pick one from tonight's four screens, press play and watch the crowd
move.

| | |
|---|---|
| **A film** | every trade of a coin, from its first, replayed at 0.5x, 1x, 2x or 4x |
| **A cube** | one trade: time across, price up (log), the wallet in depth, sized by its dollars, cyan for a buy, red for a sell |
| **The cast** | nine roles, worked out from the trades alone |
| **The funders** | the wallet that first sent SOL to each of the top 50 holders, and the clusters they form |
| **Four screens** | Now showing, Premieres, Opening soon, Box office |
| **The strip** | the coin's vital signs over every film, from market cap to what bundles hold |
| **The tape** | new trades every 6 seconds, each with its wallet and its role |
| **The ticket** | a quote with its price impact; your wallet signs; Pumvox never holds a key |
| **3D glasses** | red and cyan anaglyph for real 3D glasses, eye distance 1.5% to 6% |
| **Plans** | Open: the last 24 hours of any coin, up to 6,000 trades. Director's cut: back to the first trade, up to 30,000 trades, for 250,000 $VOX |
| **This repository** | SDKs and a CLI in TypeScript, Python, Go and Rust, the docs, and the cast engine's test vectors |

## Contents

- [01 The film](#01-the-film) · [02 The cast](#02-the-cast) · [03 The funders](#03-the-funders) · [04 Four screens](#04-four-screens)
- [The strip over every film](#the-strip-over-every-film) · [The ticket](#the-ticket)
- [05 3D glasses](#05-3d-glasses) · [06 The way in](#06-the-way-in) · [07 The Director's cut](#07-the-directors-cut) · [08 In your terminal](#08-in-your-terminal)
- [The SDKs](#the-sdks) · [The API](#the-api) · [How it is built](#how-it-is-built) · [Repository layout](#repository-layout)
- [Safety](#safety) · [FAQ](#faq) · [Contributing](#contributing)

---

## 01 The film

<img src="assets/01-film.png" alt="The film: MARO's real trades as cubes" width="100%">

A film is a coin's real trades, every one of them. Nothing is sampled or smoothed: each cube is one trade that happened
on chain.

- **x** is time, from the film's first trade to its last.
- **y** is the price on a log scale, its range from the 1st to the 99th percentile of the film's prices, so one odd
  print cannot flatten the rest.
- **z** is the wallet: the 48 wallets that traded the most stand at the front, one layer each, the crowd behind them.
- **Size** is the trade's dollars, by cube root, so a whale's buy is big without hiding everyone else.
- **Colour:** cyan for a buy, red for a sell. The cast's trades light up in their role's colour.

A white line runs through the cubes: the median price of up to 240 slices of time. Play, scrub, turn the camera from
the front (the chart everyone knows) to the side (the wallet layers), or put the glasses on.

The film is read backwards from the newest trade, a batch at a time, and starts playing before it is complete. It ends
at the coin's first trade, at the Open plan's 24 hours, or at the plan's cap. [How a film is built](docs/film.md).

```
$ pumvox film GKfQYJPCF4a51QzHsvtBsyjisYtMRYQAbVvR9bnYpump --static   # MARO, Dec 14, 7:35 AM ET
MARO  3,711 trades · 795 wallets · from the first trade (preview)
2026-12-13 17:20:56 UTC → 2026-12-14 12:33:38 UTC
 $0.000055 │   -                                                            
           │   H                                                            
           │  ■█                                                            
           │  ■▪▪                                                           
           │ +W ▪                                                           
           │ ■▪ T·                                                          
           │·▪  ▪▪·                                                         
           │B▪  ···                                                         
           │▪·    ▪··    ·     ·                               ·           ·
           │■·     ·················· ···                     ·▪· ···   ····
           │D                           ··· ··  ·  · ·· ·  ····      ···   ·
$0.0000032 │·                                                               
  ■ buys  ■ sells  D dev  W whale  T sold the top  B bought the dip  + - best and worst exit  H never sold
```

## 02 The cast

<img src="assets/02-cast.png" alt="The cast: every role a figure as tall as its wallet's dollars" width="100%">

Every film comes with its cast, worked out from the trades in it and nothing else. The site and the four SDKs here run
the same engine, checked against the same [test vectors](spec/cast-vectors.json).

| Role | Rule |
|---|---|
| **The dev** | the wallet that created the coin, with what it bought and sold in the film |
| **First in** | the first five wallets to buy |
| **The whale** | the wallet that bought the most |
| **Sold the top** | the most dollars sold within 10% of the film's highest price |
| **Bought the dip** | the most dollars bought within 10% of the lowest price after that high |
| **Best exit** | the best round trip: bought, then sold everything it bought, inside the film |
| **Worst exit** | the worst round trip |
| **Never sold** | the biggest buyer that never sold |
| **Bots** | trades the feed flags as MEV, and the wallets behind them |

A round trip needs no price: what the wallet sold minus what it paid. Every other result counts what a wallet still
holds at today's price:

```
result = USD sold + tokens still held x today's price - USD paid
```

```
$ pumvox cast GKfQYJPCF4a51QzHsvtBsyjisYtMRYQAbVvR9bnYpump   # MARO, Dec 14, 7:35 AM ET
MARO  3,711 trades · 795 wallets · from the first trade (preview)
2026-12-13 17:20:56 UTC → 2026-12-14 12:33:38 UTC
  role            wallet      what it did in this film                size     result
  dev             CRch…wcpX   1 buy, 1 sell                        $658.92    +$90.55
  first buyer     CRch…wcpX   bought at 17:20:56 UTC               $284.19    +$90.55
                  8FhS…JZoj   bought at 17:20:56 UTC                $83.27    +$26.41
                  G2m2…FgNV   bought at 17:20:56 UTC                $87.48    +$25.01
  whale           AgmL…zN51   bought the most, 138 buys              $4.6K     -$1.2K
  sold the top    3wjy…vnmz   sold within 10% of the high          $318.85   +$206.73
  bought the dip  3Tre…gkLD   bought within 10% of the low         $147.26   +$162.99
  best exit       HMEe…4RWi   paid $255.73, sold it all            $933.07   +$677.33
  worst exit      4hbs…M8Ck   paid $926.01, sold it all            $114.17   -$811.84
  never sold      HEBo…Dz3P   the biggest buy that never sold      $358.11   -$302.01

  0 trades from 0 wallets flagged as MEV. Results: sold, plus what is held at $0.00000468, minus what was paid.
```

Every rule, the tie rules and a worked example: [docs/cast.md](docs/cast.md).

## 03 The funders

<img src="assets/03-funders.png" alt="The funders: the Holders tab with clusters tagged" width="100%">

For each of the top 50 holders, Pumvox shows the wallet that first sent it SOL. Holders that share a funder form a
cluster, numbered by the share they hold together. The bonding curve, pools and other program accounts are left out
first, so a cluster is people, not plumbing.

```
$ pumvox funders 7xTMhnKVyUBWQQbQRPBKiZNQ8NfpBwYCgSGiXD4Tpump   # Inscribe, Dec 14, 7:35 AM ET
50 holders, the curve and pool accounts left out
  BVu8…8hGK     2.87%  funded by BzyM…H5Rf   
  3eZi…kAAM     2.34%  funded by 3UnB…6AtW   
  EqiF…r1Zb     2.07%  funded by 5tzF…uAi9   cluster 1
  G1F1…a9LA     1.65%  funded by 7Qz6…VdHK   
  H5o7…M6HA     1.61%  funded by 2FgX…wEqv   
  9mNd…BRxj     1.57%  funded by 3LWS…3rf6   
  7JCH…o88v     1.56%  funded by 5tzF…uAi9   cluster 1
  2nzc…JBcK     1.55%  funded by 6LY1…zkzF   
  …
cluster 1  4 holders funded by 5tzF…uAi9 hold 4.96%

One funder can be one person behind many wallets, or an exchange paying out a crowd. Check before you judge.
```

A shared funder can be one person behind many wallets, or an exchange paying out a crowd. The same funder across many
unrelated coins usually means the second. [How funders are read](docs/funders.md).

## 04 Four screens

<img src="assets/04-screens.png" alt="Four screens: the board as a voxel skyline" width="100%">

| Screen | What it shows |
|---|---|
| **Now showing** | the pump.fun coins trading hardest this hour |
| **Premieres** | the newest pools |
| **Opening soon** | coins still on their bonding curve and past 10% of it, closest to bonding first |
| **Box office** | coins that bonded and still trade, newest first |

Pick one and its film starts. Star it and it waits in your watchlist, kept in your browser, beside every film you open.
[The screens](docs/screens.md).

## The strip over every film

Price, 24 h change, market cap, 24 h volume, liquidity, holders, the bonding curve or when the coin graduated, its age,
the top 10 share, what the dev holds right now (read on chain), mint and freeze authority, the organic score, and what
bots and bundles hold. A figure the data does not carry is a dash, never a guess.

```
$ pumvox coin GKfQYJPCF4a51QzHsvtBsyjisYtMRYQAbVvR9bnYpump   # MARO, Dec 14, 7:35 AM ET
MARO Marocoin  GKfQYJPCF4a51QzHsvtBsyjisYtMRYQAbVvR9bnYpump
$0.00000468 a token  made 2026-12-13 17:20:56 UTC on pump.fun
  Market cap        $4.4K
  Volume 24h        $138.5K
  Liquidity         $1.1K
  Holders           63
  Curve             bonded 2026-12-13 18:28:47 UTC
  Top 10            25.2%
  Dev holds         0.00%
  Mint authority    off
  Freeze authority  off
  Bots hold         25.3%
  Bundles hold      4.1%
  Change 24h        -11.6%
```

## The ticket

Buy or sell without leaving the film. The ticket quotes the swap with its price impact and the route, your wallet signs
it in your browser, and the page walks you through preparing, signing and landing. Keys and coins stay in your wallet
the whole time: Pumvox never holds a key, and its swap route answers only the Pumvox site itself.

## 05 3D glasses

<img src="assets/05-glasses.png" alt="3D glasses: the logo split into the red and cyan eyes" width="100%">

Each scene is rendered twice, one camera an eye, then folded into one picture: the left eye in red, the right eye in
green and blue. With a pair of red and cyan glasses on, the cubes come out of the screen. On the home's voxel world a
slider sets the distance between the eyes, from 1.5% to 6%. With the glasses off every edge keeps a thin red and cyan
split, like the lines in the logo. [How the stereo works](docs/anaglyph.md).

## 06 The way in

<img src="assets/06-door.png" alt="The way in: the shockwave opening the cinema, two of the four checks" width="100%">

The site opens with a short ritual, once a session:

1. **The sea.** The logo's neon zigzags roll as a swell and rise with the real load, each line waiting on the thing it
   reports: the voxel world, the pump.fun board, tonight's feature.
2. **The jolt.** At full the lines split wide, flash once and four bolts strike the water.
3. **The check.** One of four, never from the same family as the last visit: sell the top or buy the dip on a pixel
   candle tape, line up the red and cyan copies of a word with the 3D glasses slider, or select every buy among nine
   cubes.
4. **The shockwave.** A neon ring opens the cinema from the card outwards, the voxel world ripples under it and every
   panel takes a knock as it passes.

It guards nothing. Film links and the API skip it, and a browser a script drives walks straight in.
[The way in](docs/door.md).

## 07 The Director's cut

<img src="assets/07-cut.png" alt="The Director's cut: two plans" width="100%">

| Plan | Who | A film holds |
|---|---|---|
| **Open** | everyone | the last 24 hours of any coin, up to 6,000 trades: the whole life of most pump.fun coins |
| **Director's cut** | wallets holding 250,000 $VOX | every film back to its first trade, up to 30,000 trades |

The check stores nothing. Your wallet signs one message that moves nothing and says so; the key that carries it goes
with each reel call, and the server checks the signature, the site, the dates and your $VOX on chain every time.
**Your seat** also makes a 30 day key for an agent or a script: set it as `PUMVOX_KEY` and the SDKs read whole films.
[How the check works](docs/director-cut.md).

The $VOX contract goes up on the Pumvox X account first, pinned, and the site prints the same address in the footer of
every page. Any other address with the same ticker is not ours.

## 08 In your terminal

<img src="assets/08-terminal.png" alt="The pumvox CLI: a film drawn in blocks and the cast table" width="100%">

| Command | What it prints |
|---|---|
| `pumvox board` | the four screens |
| `pumvox coin <mint or ticker>` | the vital signs |
| `pumvox film <mint or ticker>` | the film, replayed in blocks over eight seconds (`--static` for the last frame) |
| `pumvox cast <mint or ticker>` | the cast table with every result |
| `pumvox funders <mint or ticker>` | the top holders, their funders and the clusters |
| `pumvox quote <mint> buy <sol>` | a quote for a buy, or `sell <tokens>`; nothing is signed |
| `pumvox search <text>` | coins by name, ticker or address |
| `pumvox license` | the plans, the contract and, with a key, your plan |

`--json` prints the raw answer, `--no-color` plain text, `--api` another host and `--key` a Pumvox key.

## The SDKs

Four SDKs, one shape. Each has a client for every public read, the cast engine, the funder clusters, the terminal film
and the same CLI. All four are tested against [spec/cast-vectors.json](spec/cast-vectors.json), so they give the site's
answers to the cent. They read `PUMVOX_API` (default `https://pumvox.fun`) and `PUMVOX_KEY`.

### TypeScript

```bash
cd sdk/typescript && npm install && npm run build
node dist/cli.js cast GKfQYJPCF4a51QzHsvtBsyjisYtMRYQAbVvR9bnYpump
```

```ts
import { Pumvox, castOf, clustersOf } from "@pumvox/sdk";

const px = new Pumvox();
const mint = "GKfQYJPCF4a51QzHsvtBsyjisYtMRYQAbVvR9bnYpump"; // MARO, or px.resolve("MARO")
const [coin, film] = await Promise.all([px.coin(mint), px.film(mint)]);
const cast = castOf(film.trades, { dev: coin.dev ?? null, fromStart: film.fromStart });
console.log(cast?.winner, cast?.loser);
console.log(clustersOf((await px.holders(mint)).holders));
```

### Python

```bash
pip install ./sdk/python
pumvox cast GKfQYJPCF4a51QzHsvtBsyjisYtMRYQAbVvR9bnYpump
```

```python
from pumvox import Pumvox, cast_of, clusters_of

px = Pumvox()
mint = "GKfQYJPCF4a51QzHsvtBsyjisYtMRYQAbVvR9bnYpump"  # MARO, or px.resolve("MARO")
coin, film = px.coin(mint), px.film(mint)
cast = cast_of(film["trades"], dev=coin.get("dev"), from_start=film["fromStart"])
print(cast["winner"], cast["loser"])
print(clusters_of(px.holders(mint)["holders"]))
```

### Go

```bash
cd sdk/go && go run ./cmd/pumvox cast GKfQYJPCF4a51QzHsvtBsyjisYtMRYQAbVvR9bnYpump
```

```go
ctx := context.Background()
c := pumvox.New()
mint := "GKfQYJPCF4a51QzHsvtBsyjisYtMRYQAbVvR9bnYpump" // MARO, or c.Resolve(ctx, "MARO")
film, _ := c.Film(ctx, mint, pumvox.FilmOptions{})
coin, _ := c.Coin(ctx, mint)
dev := ""
if coin.Dev != nil {
	dev = *coin.Dev
}
cast := pumvox.CastOf(film.Trades, dev, film.FromStart)
fmt.Println(cast.Winner, cast.Loser)
```

### Rust

```bash
cd sdk/rust && cargo run -- cast GKfQYJPCF4a51QzHsvtBsyjisYtMRYQAbVvR9bnYpump
```

```rust
let c = pumvox::Client::new();
let mint = "GKfQYJPCF4a51QzHsvtBsyjisYtMRYQAbVvR9bnYpump".to_string(); // MARO, or c.resolve("MARO")?
let film = c.film(&mint, 12, None, |_, _| {})?;
let coin = c.coin(&mint)?;
let cast = pumvox::cast_of(&film.trades, coin.dev.as_deref(), film.from_start);
println!("{:?}", cast.and_then(|c| c.winner));
```

### curl

```bash
curl -s "https://pumvox.fun/api/films?action=board" | jq '.lists.now[:3][] | {symbol, mcap}'
curl -s "https://pumvox.fun/api/films?action=holders&mint=<mint>" | jq '.holders[:5][] | {address, pct, funder}'
bash examples/curl.sh <mint>
```

More in [examples/](examples).

## The API

Every page of Pumvox reads one public API: `GET https://pumvox.fun/api/films?action=...`.

| Action | Params | What you get |
|---|---|---|
| `board` | | the four screens |
| `coin` | `mint` | one coin in full, with its vital signs |
| `holders` | `mint` | the largest holders, each with the wallet that funded it |
| `reel` | `mint`, `offset`, `offsetTs`, `pages`, `count` | a batch of real trades, newest first |
| `dev` | `mint` | what the creator's wallet holds of the coin right now |
| `search` | `q` | coins by name, ticker or address |
| `many` | `mints` | up to 60 coins at once |
| `quote` | `mint`, `side`, `sol` or `amount` | a swap quote, nothing signed |
| `holdings` | `wallet` | a wallet's SOL and tokens |
| `sol` | | SOL in USD |

Plus `GET /api/license?action=check` for the plans. Limits, caching, errors and every field: [docs/api.md](docs/api.md).

## How it is built

```mermaid
flowchart LR
  subgraph Browser
    UI["React 19 pages"] --> W3["Three.js voxel world and reel"]
    UI --> Wal["Your wallet"]
  end
  UI -- "GET /api/films, /api/license" --> F["Vercel functions"]
  UI -- "POST /api/swap, this site only" --> F
  F -- "board, coins, trades, holders, quotes" --> J["Jupiter data and Ultra APIs"]
  F -- "curves, balances, the dev's bag, $VOX held" --> R["Solana RPC"]
  Wal -- "signs swaps and the sign-in message" --> UI
```

- Vite and React 19, Three.js for the voxel world (10,816 voxels built from the logo's own pixels) and the reel.
- Plain Vercel functions: public GET reads with `?action=`, and POST routes that answer only the site.
- No database. The license is checked from a signed message and the chain on every call; the watchlist lives in your
  browser.
- Data from Jupiter's public data API and Solana itself. Pumvox is not affiliated with pump.fun or Jupiter.

[Architecture and caching](docs/architecture.md).

## Repository layout

```
assets/                the art in this README
docs/                  api, film, cast, funders, screens, anaglyph, door, director-cut, architecture
examples/              a curl tour, the cast by hand, a funder map, a board watcher
spec/cast-vectors.json the cast engine's reference answers
sdk/typescript/        @pumvox/sdk and the pumvox CLI
sdk/python/            pumvox for Python
sdk/go/                the Go module and cmd/pumvox
sdk/rust/              the pumvox crate and binary
```

## Safety

- Pumvox never holds a key that can move funds. The ticket builds a swap; your wallet signs it in your browser.
- The sign-in message signs no transaction and moves nothing, in its own words.
- Nothing about you is stored. Your watchlist stays in your browser.
- Everything in this repository only reads.

## FAQ

**Is it free?** Yes. Every film opens with no wallet and no account; the Open plan is the last 24 hours of any coin,
which for most pump.fun coins is their whole life.

**Where do the trades come from?** Jupiter's public trades feed for Solana, read a batch at a time. Every trade on the
tape links to its transaction, so any trade can be checked on chain.

**Why is a result different from my wallet's profit?** The cast counts only trades inside the film. Tokens a wallet got
before the film or by transfer are not in it.

**Does a shared funder mean a bundle?** Not on its own. It can be one person, or an exchange paying out its users.

**Can Pumvox trade for me?** No. It quotes; your wallet signs.

**Is Pumvox part of pump.fun?** No. It plays public trade data for coins launched there.

**Do I need $VOX?** No. $VOX opens the Director's cut, every film back to its first trade. Everything else is open to
everyone.

## Contributing

Issues and pull requests are welcome: [CONTRIBUTING.md](CONTRIBUTING.md). For anything that could touch a user's funds
or keys, [SECURITY.md](SECURITY.md). Releases: [CHANGELOG.md](CHANGELOG.md).

## License

MIT, see [LICENSE](LICENSE).
