# @pumvox/sdk

Read any pump.fun coin the way Pumvox films it: the four screens, the reel of real trades, the cast worked out from them
and the funders behind the top holders. No key, no wallet, nothing signed.

```bash
cd sdk/typescript && npm install && npm run build
node dist/cli.js board
node dist/cli.js film <mint or ticker>
node dist/cli.js cast <mint or ticker>
```

`npm link` puts `pumvox` on your path.

```ts
import { Pumvox, castOf, rolesOf, clustersOf, frameOf } from "@pumvox/sdk";

const px = new Pumvox();                       // PUMVOX_API, or https://pumvox.fun
const mint = await px.resolve("MARO");         // a mint, or the exact ticker with the biggest cap
const [coin, film] = await Promise.all([px.coin(mint), px.film(mint)]);

const cast = castOf(film.trades, { dev: coin.dev ?? null, fromStart: film.fromStart });
console.log(cast?.winner, cast?.loser, cast?.whale);

const { holders } = await px.holders(mint);
console.log(clustersOf(holders).map((c) => `${c.size} holders, ${c.pct.toFixed(2)}%`));

console.log(frameOf(film.trades, { width: 72, height: 14, roles: rolesOf(cast) }).join("\n"));
```

| | |
|---|---|
| `new Pumvox({ base, key, timeoutMs, fetch })` | `base` defaults to `PUMVOX_API` or https://pumvox.fun, `key` to `PUMVOX_KEY` |
| `board()`, `coin(mint)`, `holders(mint)`, `dev(mint)` | the screens, a coin, its holders with funders, the creator's bag |
| `search(q)`, `many(mints)`, `sol()`, `holdings(wallet)` | lookups |
| `quote(mint, "buy" \| "sell", amount)` | SOL in for a buy, tokens in for a sell; nothing signed |
| `reel(mint, { cursor, pages, count })` | one batch, newest first |
| `film(mint, { pages, maxTrades, onBatch })` | every batch your plan allows, oldest first |
| `license()` | the plans, the contract and, with a key, your plan |
| `castOf`, `rolesOf`, `walletsOf`, `resultOf` | the cast engine the site runs |
| `clustersOf`, `peopleOf` | funder clusters of the top 50 holders |
| `frameOf` | the film as terminal lines |

Node 18 or later. The tests run against [spec/cast-vectors.json](../../spec/cast-vectors.json): `npm test`.
