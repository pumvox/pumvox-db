# The funders

Who sent the first SOL to a coin's top holders often says more than the holders themselves. Pumvox shows it on every
coin, one tab under the film.

## The method

1. Read the coin's largest holders, up to 60, each with the wallet that first funded it (the first SOL it received) and
   when.
2. Leave out the accounts that are not people: the bonding curve, AMM pools, vaults and other program accounts.
3. Take the top **50** that are left.
4. Group holders that share a funder. A group of two or more is a **cluster**, and clusters are numbered by the share of
   supply they hold together, biggest first.

The tab prints each holder with its share, tokens, SOL, its funder and its cluster, and one line on top. On Inscribe at
7:24 AM ET on Dec 14 it read: "3 clusters: 5 holders from one funder hold 5.50%; 2 holders from one funder hold 2.12%;
2 holders from one funder hold 1.26%. The curve and pool accounts are left out."

## Reading a cluster

A shared funder can be one person behind many wallets. It can also be an exchange paying out a crowd of its users, or
a bot service funding its customers. The same funder showing up across many unrelated coins usually means the second.
Check the funder's history before you judge, the link is one click from the row.

## In code

```ts
import { Pumvox, clustersOf } from "@pumvox/sdk";
const { holders } = await new Pumvox().holders(mint);
for (const c of clustersOf(holders)) console.log(c.n, c.size, c.pct.toFixed(2), c.funder);
```

`pumvox funders <mint>` prints the same table and clusters in a terminal.
