# The cast

Every film comes with its cast: the wallets that played a part, worked out from the trades in the film and nothing
else. The site and every SDK in this repository run the same engine, and [spec/cast-vectors.json](../spec/cast-vectors.json)
holds its reference answers.

## The roles

| Role | Who | Rule |
|---|---|---|
| **The dev** | the wallet that created the coin | named by the coin's data, with what it bought and sold in this film. On the film page its result is what it holds of the coin right now, read on chain |
| **First in** | the first five wallets to buy | in time order. Only the opening scene when the film reaches the coin's first trade |
| **The whale** | the wallet that bought the most | the biggest total USD bought |
| **Sold the top** | the biggest seller near the high | the most USD sold at prices within 10% of the film's highest price |
| **Bought the dip** | the biggest buyer near the low | the most USD bought at prices within 10% of the lowest price after that high. Named only when that low sits more than 10% under the high |
| **Best exit** | the best round trip | among wallets that bought and then sold everything they bought inside the film, the highest sold minus bought, when it is positive |
| **Worst exit** | the worst round trip | the same wallets, the lowest sold minus bought, when it is negative |
| **Never sold** | the biggest holder by buying | the biggest total bought by a wallet that never sold in the film |
| **Bots** | MEV | the trades the feed flags as MEV, and the wallets behind them |

A wallet can fit more than one rule. It keeps the first role in this order: dev, sold the top, bought the dip, whale,
best exit, worst exit, never sold, first in.

## Round trips

A best or worst exit must be a round trip: at least one buy, at least one sell, and the tokens it sold equal the tokens
it bought inside the film. Sums of float amounts can leave dust, so the bag counts as closed when what is left is at most
a millionth of what it bought:

```
round trip  =  buys > 0  and  sells > 0  and  |bought tokens - sold tokens| <= bought tokens x 1e-6
```

A round trip's result needs no price: it is what the wallet sold minus what it paid. A wallet that sold tokens it got
before the film or by transfer, or still holds part of its bag, is not an exit.

## Results

Every other row shows what a wallet came out with in this film:

```
result  =  USD sold  +  tokens still held (by its trades in the film) x today's price  -  USD paid
```

Everything is "in this film": a wallet's trades outside the film are not counted, and the page says so.

## Ties

The engine is deterministic. Wallets are kept in the order they first appear. A rule that picks the biggest keeps the
first wallet when two are equal, and near the high or low the biggest total wins, the first on a tie. Ports must keep
these rules to match the vectors.

## A worked example

The `pump-and-dump` vector, 18 trades:

| | |
|---|---|
| The dev | `dev`: 1 buy of $50, 1 sell of $70 |
| First in | `dev`, `A`, `B`, `WHALE`, `C` |
| The whale | `WHALE`, $400 in one buy |
| Sold the top | `D`, $150 sold at 0.000049, within 10% of the high 0.00005 |
| Bought the dip | `F`, $40 at 0.0000082, within 10% of the low 0.000008 after the high |
| Best exit | `B`: paid $30, sold it all for $125, **+$95** |
| Worst exit | `WHALE`: paid $400, sold it all for $300, **-$100** |
| Never sold | `F`, $40 |
| Bots | 2 trades from 1 wallet (`C`) |

`A` sold 1,800,000 of the 1,818,181.8 tokens it bought, so it is not an exit. `E` sold part of its bag, so it is not an
exit and did not never sell.

## In code

```ts
import { castOf, rolesOf } from "@pumvox/sdk";
const cast = castOf(film.trades, { dev: coin.dev, fromStart: film.fromStart });
const roles = rolesOf(cast); // Map<wallet, role>
```

```python
from pumvox import cast_of, roles_of
cast = cast_of(film["trades"], dev=coin.get("dev"), from_start=film["fromStart"])
```
