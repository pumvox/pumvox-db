#!/usr/bin/env node
// pumvox: the cinema in a terminal. Every command reads the public API; nothing signs or sends anything.
import { Pumvox, PumvoxError } from "./client.js";
import { castOf, rolesOf, walletsOf, resultOf } from "./cast.js";
import { clustersOf, peopleOf } from "./funders.js";
import { frameOf, COLORS } from "./film.js";
import { usd, signed, pct, count, short, plural, clock } from "./format.js";
import type { Coin } from "./types.js";

const HELP = `pumvox, a 3D cinema for pumpfun coins, in your terminal

  pumvox board                       the four screens: now showing, premieres, opening soon, box office
  pumvox coin <mint|ticker>          the coin's vital signs
  pumvox film <mint|ticker>          replay its real trades (--static, --seconds 8, --width 72, --height 16)
  pumvox cast <mint|ticker>          the cast, worked out from the trades
  pumvox funders <mint|ticker>       the top holders, who funded them and the clusters they form
  pumvox quote <mint> buy <sol>      a quote for a buy (or: sell <tokens>); nothing is signed
  pumvox search <text>               coins by name, ticker or address
  pumvox license                     the plans, the $VOX contract and, with a key, your plan

  --api <url>   another host (or PUMVOX_API)      --key <vx_...>   a Pumvox key (or PUMVOX_KEY)
  --json        the raw answer                    --no-color       plain text (--color forces colours)`;

const argv = process.argv.slice(2);
const flags = new Map<string, string | true>();
const args: string[] = [];
for (let i = 0; i < argv.length; i++) {
  const a = argv[i];
  if (a.startsWith("--")) {
    const k = a.slice(2), v = argv[i + 1];
    // flags that take a value are ignored without one, so a bare --key never sends "Bearer true"
    if (["api", "key", "seconds", "width", "height"].includes(k)) { if (v != null && !v.startsWith("--")) { flags.set(k, v); i++; } }
    else flags.set(k, true);
  }
  else args.push(a);
}
const color = flags.has("color") || (!flags.has("no-color") && !process.env.NO_COLOR && process.stdout.isTTY);
const paint = (rgb: readonly number[], s: string) => (color ? `\x1b[38;2;${rgb[0]};${rgb[1]};${rgb[2]}m${s}\x1b[0m` : s);
const dim = (s: string) => paint(COLORS.dim, s), lime = (s: string) => paint(COLORS.lime, s);
const px = new Pumvox({ base: flags.get("api") as string | undefined, key: flags.get("key") as string | undefined });
const json = flags.has("json");
const out = (v: unknown) => console.log(JSON.stringify(v, null, 2));
const num = (k: string, d: number) => { const v = Number(flags.get(k)); return Number.isFinite(v) && v > 0 ? v : d; };
const cells = (k: string, d: number) => Math.max(1, Math.floor(num(k, d)));
const pad = (s: string, n: number) => (s.length > n ? s.slice(0, n - 1) + "…" : s.padEnd(n));
const strip = (s: string) => s.replace(/\x1b\[[0-9;]*m/g, "");
const padc = (s: string, n: number) => s + " ".repeat(Math.max(0, n - strip(s).length));

function vitals(c: Coin, dev?: { pct: number | null } | null) {
  const a = c.audit || ({} as Coin["audit"]);
  const life = c.bonded ? `bonded${c.bondedAt ? " " + clock(c.bondedAt) : ""}` : c.curve ? `curve ${c.curve.progress}%` : "—";
  return [
    ["Market cap", usd(c.mcap)], ["Volume 24h", usd(c.volume?.h24)], ["Liquidity", usd(c.liquidity)], ["Holders", count(c.holders)],
    ["Curve", life], ["Top 10", a.top10 != null ? `${a.top10.toFixed(1)}%` : "—"], ["Dev holds", dev?.pct != null ? `${dev.pct.toFixed(2)}%` : "—"],
    ["Mint authority", a.mintOff == null ? "—" : a.mintOff ? "off" : "ON"], ["Freeze authority", a.freezeOff == null ? "—" : a.freezeOff ? "off" : "ON"],
    ["Bots hold", a.botPct != null ? `${a.botPct.toFixed(1)}%` : "—"], ["Bundles hold", a.bundled != null ? `${a.bundled.toFixed(1)}%` : "—"],
    ["Change 24h", pct(c.change?.h24)],
  ];
}

async function film(mint: string) {
  return px.film(mint, { onBatch: (_b, total) => { if (process.stderr.isTTY) process.stderr.write(`\r${dim(`spooling ${count(total)} trades…`)}`); } })
    .finally(() => { if (process.stderr.isTTY) process.stderr.write("\r\x1b[K"); });
}
const planLine = (f: { fromStart: boolean; locked: boolean; capped: boolean; plan: string; preview: boolean }) =>
  f.fromStart ? "from the first trade" : f.locked ? "the last 24 hours (the Director's cut goes back to the first trade)" : f.capped ? `the newest ${f.plan === "director" ? "30,000" : "6,000"} trades` : "as far back as the feed goes";

async function main() {
  const [cmd, ...rest] = args;
  if (!cmd || cmd === "help" || flags.has("help")) { console.log(HELP); return; }

  if (cmd === "board") {
    const b = await px.board();
    if (json) return out(b);
    const screens: [string, keyof typeof b.lists][] = [["NOW SHOWING", "now"], ["PREMIERES", "premieres"], ["OPENING SOON", "soon"], ["BOX OFFICE", "boxoffice"]];
    for (const [title, key] of screens) {
      console.log(lime(title));
      for (const c of b.lists[key].slice(0, 6)) console.log(`  ${pad(c.symbol, 12)} ${usd(c.mcap).padStart(9)}  ${pct(c.change?.h24).padStart(9)}  ${dim(c.bonded ? "bonded" : c.curve ? `curve ${c.curve.progress}%` : "")}  ${dim(c.mint)}`);
      console.log();
    }
    return;
  }

  if (cmd === "search") {
    const r = await px.search(rest.join(" "));
    if (json) return out(r);
    for (const c of r.results.slice(0, 12)) console.log(`${pad(c.symbol, 12)} ${pad(c.name, 24)} ${usd(c.mcap).padStart(9)}  ${dim(c.launchpad || "")}  ${dim(c.mint)}`);
    return;
  }

  if (cmd === "license") {
    const l = await px.license();
    if (json) return out(l);
    console.log(`$${l.ticker} contract   ${l.contract ?? dim("posted at launch, on X and in the site footer")}`);
    console.log(`Open plan        the last ${l.plans.open.hours} hours of any coin, up to ${count(l.plans.open.trades)} trades`);
    console.log(`Director's cut   every film back to its first trade, up to ${count(l.plans.director.trades)} trades, for ${count(l.directorMin)} $${l.ticker}`);
    console.log(`You              ${l.caller.preview ? "the Director's cut, open to everyone as a preview until the contract is set" : l.caller.plan === "director" ? "the Director's cut" : "the Open plan"}${l.caller.wallet ? ` (${short(l.caller.wallet)}, holds ${count(l.caller.held)})` : ""}`);
    return;
  }

  if (!rest[0]) throw new PumvoxError(`Say which coin: pumvox ${cmd} <mint or ticker>.`, 400);
  const mint = await px.resolve(rest[0]);

  if (cmd === "coin") {
    const [c, dev] = await Promise.all([px.coin(mint), px.dev(mint).catch(() => null)]);
    if (json) return out({ coin: c, dev });
    console.log(`${lime(c.symbol)} ${c.name}  ${dim(c.mint)}`);
    console.log(`${usd(c.price)} a token  ${dim(`made ${c.createdAt ? clock(c.createdAt) : "—"}${c.launchpad ? " on " + c.launchpad : ""}`)}`);
    for (const [k, v] of vitals(c, dev)) console.log(`  ${pad(k, 17)} ${v}`);
    return;
  }

  if (cmd === "quote") {
    const side = rest[1] === "sell" ? "sell" : "buy", amount = Number(rest[2]);
    if (!(amount > 0)) throw new PumvoxError("Say how much: pumvox quote <mint> buy <sol> or sell <tokens>.", 400);
    const q = await px.quote(mint, side, amount);
    if (json) return out(q);
    console.log(`${side === "buy" ? `${amount} SOL buys` : `${count(amount)} tokens sell for`} ${lime(`${q.out.amount.toLocaleString("en-US", { maximumFractionDigits: 6 })} ${q.out.token}`)} (${usd(q.out.usd)})`);
    console.log(`  price impact ${q.priceImpactPct != null ? q.priceImpactPct + "%" : "—"}   route ${q.routes.join(", ") || "—"}`);
    console.log(dim("  a quote only: nothing is signed or sent"));
    return;
  }

  if (cmd === "funders") {
    const h = await px.holders(mint);
    if (json) return out({ ...h, clusters: clustersOf(h.holders) });
    const people = peopleOf(h.holders), clusters = clustersOf(h.holders);
    const tagOf = new Map(clusters.flatMap((c) => c.holders.map((x) => [x.address, c.n] as const)));
    console.log(lime(`${plural(people.length, "holder")}, the curve and pool accounts left out`));
    for (const x of people.slice(0, 25)) console.log(`  ${pad(short(x.address), 11)} ${(x.pct != null ? x.pct.toFixed(2) + "%" : "—").padStart(7)}  funded by ${pad(short(x.funder), 11)} ${tagOf.has(x.address) ? lime(`cluster ${tagOf.get(x.address)}`) : ""}`);
    console.log();
    if (!clusters.length) console.log("No two of these holders share a funder.");
    for (const c of clusters.slice(0, 8)) console.log(`${lime(`cluster ${c.n}`)}  ${plural(c.size, "holder")} funded by ${short(c.funder)} hold ${c.pct.toFixed(2)}%`);
    console.log(dim("\nOne funder can be one person behind many wallets, or an exchange paying out a crowd. Check before you judge."));
    return;
  }

  if (cmd === "cast" || cmd === "film") {
    const [c, f] = await Promise.all([px.coin(mint), film(mint)]);
    const cast = castOf(f.trades, { dev: c.dev ?? null, fromStart: f.fromStart });
    if (json) return out({ coin: { mint: c.mint, symbol: c.symbol, price: c.price }, film: { ...f, trades: f.trades.length }, cast });
    if (!cast) { console.log("No trades in this film yet."); return; }
    console.log(`${lime(c.symbol)}  ${plural(cast.trades, "trade")} · ${plural(cast.wallets, "wallet")} · ${planLine(f)}${f.preview ? dim(" (preview)") : ""}`);
    console.log(dim(`${clock(cast.from)} → ${clock(cast.to)}`));
    if (cmd === "film") return play(f.trades, rolesOf(cast));
    const rows = new Map(walletsOf(f.trades).map((r) => [r.w, r]));
    const res = (w: string) => { const r = rows.get(w); return r ? signed(resultOf(r, c.price)) : "—"; };
    const line = (role: string, w: string | undefined, what: string, size: string, result: string) =>
      console.log(`  ${padc(lime(pad(role, 15)), 15)} ${pad(short(w), 11)} ${pad(what, 34)} ${size.padStart(9)}  ${result.padStart(9)}`);
    console.log(dim(`  ${pad("role", 15)} ${pad("wallet", 11)} ${pad("what it did in this film", 34)} ${"size".padStart(9)}  ${"result".padStart(9)}`));
    if (cast.dev) line("dev", cast.dev.w, cast.dev.buys || cast.dev.sells ? `${plural(cast.dev.buys, "buy")}, ${plural(cast.dev.sells, "sell")}` : "made the coin, no trade here", usd(cast.dev.bought + cast.dev.sold), cast.dev.buys || cast.dev.sells ? res(cast.dev.w) : "—");
    cast.first.slice(0, 3).forEach((x, i) => line(i === 0 ? (f.fromStart ? "first buyer" : "earliest here") : "", x.w, `bought at ${clock(x.t).slice(11)}`, usd(x.usd), res(x.w)));
    if (cast.whale) line("whale", cast.whale.w, `bought the most, ${plural(cast.whale.buys, "buy")}`, usd(cast.whale.usd), res(cast.whale.w));
    if (cast.top) line("sold the top", cast.top.w, "sold within 10% of the high", usd(cast.top.usd), res(cast.top.w));
    if (cast.bottom) line("bought the dip", cast.bottom.w, "bought within 10% of the low", usd(cast.bottom.usd), res(cast.bottom.w));
    if (cast.winner) line("best exit", cast.winner.w, `paid ${usd(cast.winner.bought)}, sold it all`, usd(cast.winner.sold), signed(cast.winner.pnl));
    if (cast.loser) line("worst exit", cast.loser.w, `paid ${usd(cast.loser.bought)}, sold it all`, usd(cast.loser.sold), signed(cast.loser.pnl));
    if (cast.holder) line("never sold", cast.holder.w, "the biggest buy that never sold", usd(cast.holder.usd), res(cast.holder.w));
    console.log(dim(`\n  ${plural(cast.bots.trades, "trade")} from ${plural(cast.bots.wallets, "wallet")} flagged as MEV. Results: sold, plus what is held at ${usd(c.price)}, minus what was paid.`));
    return;
  }

  throw new PumvoxError(`Unknown command "${cmd}". Run pumvox help.`, 400);
}

async function play(trades: Parameters<typeof frameOf>[0], roles: ReturnType<typeof rolesOf>) {
  const width = cells("width", Math.max(40, Math.min(110, (process.stdout.columns || 84) - 14))), height = cells("height", 16);
  const opts = { width, height, color: Boolean(color), roles };
  const legend = dim(`  ${paint(COLORS.buy, "■")} buys  ${paint(COLORS.sell, "■")} sells  ${lime("D")} dev  ${lime("W")} whale  ${lime("T")} sold the top  ${lime("B")} bought the dip  ${lime("+ -")} best and worst exit  ${lime("H")} never sold`);
  if (flags.has("static") || !process.stdout.isTTY) { console.log(frameOf(trades, opts).join("\n")); console.log(legend); return; }
  const t0 = trades[0].t, t1 = trades[trades.length - 1].t, frames = Math.round(num("seconds", 8) * 20);
  for (let i = 1; i <= frames; i++) {
    const lines = frameOf(trades, { ...opts, upTo: t0 + ((t1 - t0) * i) / frames });
    if (i > 1) process.stdout.write(`\x1b[${height}A`);
    process.stdout.write(lines.join("\n") + "\n");
    await new Promise((r) => setTimeout(r, 50));
  }
  console.log(legend);
}

main().catch((e) => {
  console.error(e instanceof PumvoxError ? e.message : String(e?.message || e));
  process.exit(1);
});
