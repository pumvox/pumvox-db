// Who funded the top holders of a coin, grouped into clusters, with the share each cluster holds.
//   cd sdk/typescript && npm install && npm run build && cd ../.. && node examples/funders_map.mjs <mint or ticker>
import { Pumvox, clustersOf, peopleOf } from "../sdk/typescript/dist/index.js";

const px = new Pumvox();
const mint = await px.resolve(process.argv[2] || "MARO");
const [coin, { holders }] = await Promise.all([px.coin(mint), px.holders(mint)]);
const people = peopleOf(holders), clusters = clustersOf(holders);
const short = (a) => `${a.slice(0, 4)}…${a.slice(-4)}`;

console.log(`${coin.symbol}: ${people.length} top holders once the curve and pools are left out, ${people.filter((h) => h.funder).length} with a known funder`);
if (!clusters.length) console.log("No two of them share a funder.");
for (const c of clusters) {
  console.log(`\ncluster ${c.n}: ${c.size} holders funded by ${short(c.funder)} hold ${c.pct.toFixed(2)}%`);
  for (const h of c.holders) console.log(`  ${short(h.address)}  ${(h.pct ?? 0).toFixed(2)}%`);
}
const shared = clusters.reduce((t, c) => t + c.pct, 0);
console.log(`\n${shared.toFixed(2)}% of the supply sits with holders that share a funder.`);
console.log("A shared funder can be one person, or an exchange paying out a crowd. Check the funder before you judge.");
