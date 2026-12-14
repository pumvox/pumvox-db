// The cast of a film, worked out from its trades alone. This is the same engine the site runs; spec/cast-vectors.json
// holds its reference answers and every SDK in this repository is tested against them.
//
//   dev          the wallet that created the coin, with what it bought and sold in this film
//   first        the first five wallets to buy in this film (the opening scene only when the film reaches the coin's start)
//   whale        the wallet that bought the most USD
//   top          the wallet that sold the most USD at prices within 10% of the film's highest price
//   bottom       the wallet that bought the most USD at prices within 10% of the lowest price after that high, when that
//                low sits more than 10% under the high
//   winner/loser the best and worst result, sold USD minus bought USD, among wallets that bought and then sold every token
//                they bought inside this film (a round trip, so the result needs no price)
//   holder       the wallet with the biggest buy that never sold in this film
//   bots         trades the feed flags as MEV, and the wallets behind them
// Every number is "in this film": a wallet's trades outside it are not counted.
import type { Trade } from "./types.js";

export interface WalletRow { w: string; bought: number; sold: number; buys: number; sells: number; first: number; last: number; tin: number; tokens: number; mev: number }
export interface Cast {
  from: number;
  to: number;
  trades: number;
  wallets: number;
  fromStart: boolean;
  volume: { buy: number; sell: number };
  counts: { buy: number; sell: number };
  high: number | null;
  low: number | null;
  dev: { w: string; bought: number; sold: number; buys: number; sells: number } | null;
  first: { w: string; t: number; usd: number; px: number | null }[];
  whale: { w: string; usd: number; buys: number } | null;
  top: { w: string; usd: number } | null;
  bottom: { w: string; usd: number } | null;
  winner: { w: string; pnl: number; bought: number; sold: number } | null;
  loser: { w: string; pnl: number; bought: number; sold: number } | null;
  holder: { w: string; usd: number } | null;
  bots: { trades: number; wallets: number };
}
export type Role = "dev" | "top" | "bottom" | "whale" | "winner" | "loser" | "holder" | "first";

/** Every wallet's totals in this film, in the order each first appears. */
export function walletsOf(trades: Trade[]): WalletRow[] {
  const by = new Map<string, WalletRow>();
  for (const x of sorted(trades)) {
    let r = by.get(x.w);
    if (!r) { r = { w: x.w, bought: 0, sold: 0, buys: 0, sells: 0, first: x.t, last: x.t, tin: 0, tokens: 0, mev: 0 }; by.set(x.w, r); }
    const amt = Number(x.amt) || 0;
    if (x.buy) { r.bought += x.usd; r.buys++; r.tin += amt; r.tokens += amt; } else { r.sold += x.usd; r.sells++; r.tokens -= amt; }
    if (x.mev) r.mev++;
    r.last = x.t;
  }
  return [...by.values()];
}

const sorted = (trades: Trade[]) => trades.filter((x) => x && Number.isFinite(x.t)).slice().sort((a, b) => a.t - b.t);
const best = <T>(list: T[], f: (v: T) => number): T | null => list.reduce<T | null>((a, b) => (a == null || f(b) > f(a) ? b : a), null);

/** The cast of a film. `trades` in any order; `dev` the creator's wallet; `fromStart` whether the film reaches the first trade. */
export function castOf(trades: Trade[], { dev = null, fromStart = false }: { dev?: string | null; fromStart?: boolean } = {}): Cast | null {
  const tr = sorted(trades);
  if (!tr.length) return null;
  const rows = walletsOf(tr), by = new Map(rows.map((r) => [r.w, r]));
  let hi: number | null = null, lo: number | null = null, iHi = 0;
  tr.forEach((x, i) => { if (x.px != null && (hi == null || x.px > hi)) { hi = x.px; iHi = i; } });
  for (let i = iHi; i < tr.length; i++) { const p = tr[i].px; if (p != null && (lo == null || p < lo)) lo = p; }
  const near = (side: "buy" | "sell", target: number | null, tol: number) => {
    const m = new Map<string, number>();
    for (const x of tr) if (x.buy === (side === "buy") && x.px != null && target != null && Math.abs(x.px - target) / target <= tol) m.set(x.w, (m.get(x.w) || 0) + x.usd);
    const top = [...m.entries()].sort((a, b) => b[1] - a[1])[0];
    return top ? { w: top[0], usd: top[1] } : null;
  };
  const firsts: Cast["first"] = [];
  for (const x of tr) { if (x.buy && !firsts.some((f) => f.w === x.w)) firsts.push({ w: x.w, t: x.t, usd: x.usd, px: x.px }); if (firsts.length >= 5) break; }
  // a round trip closes to the token (sums of float amounts leave at most a millionth of the bag)
  const exits = rows.filter((r) => r.buys > 0 && r.sells > 0 && r.tin > 0 && Math.abs(r.tokens) <= r.tin * 1e-6);
  const winner = best(exits, (r) => r.sold - r.bought), loser = best(exits, (r) => -(r.sold - r.bought));
  const holder = best(rows.filter((r) => r.buys > 0 && r.sells === 0), (r) => r.bought);
  const whale = best(rows.filter((r) => r.buys > 0), (r) => r.bought);
  const d = dev ? by.get(dev) || { w: dev, bought: 0, sold: 0, buys: 0, sells: 0 } : null;
  const buys = tr.filter((x) => x.buy), sells = tr.filter((x) => !x.buy);
  const high = hi as number | null, low = lo as number | null;
  return {
    from: tr[0].t, to: tr[tr.length - 1].t, trades: tr.length, wallets: rows.length, fromStart,
    volume: { buy: buys.reduce((t, x) => t + x.usd, 0), sell: sells.reduce((t, x) => t + x.usd, 0) }, counts: { buy: buys.length, sell: sells.length },
    high, low,
    dev: d && { w: d.w, bought: d.bought, sold: d.sold, buys: d.buys, sells: d.sells },
    first: firsts,
    whale: whale && { w: whale.w, usd: whale.bought, buys: whale.buys },
    top: near("sell", high, 0.1),
    bottom: low != null && low < (high ?? 0) * 0.9 ? near("buy", low, 0.1) : null,
    winner: winner && winner.sold - winner.bought > 0 ? { w: winner.w, pnl: winner.sold - winner.bought, bought: winner.bought, sold: winner.sold } : null,
    loser: loser && loser.sold - loser.bought < 0 ? { w: loser.w, pnl: loser.sold - loser.bought, bought: loser.bought, sold: loser.sold } : null,
    holder: holder && { w: holder.w, usd: holder.bought },
    bots: { trades: tr.filter((x) => x.mev).length, wallets: rows.filter((r) => r.mev > 0).length },
  };
}

/** The role of every wallet the cast names (a wallet keeps its first role in this order), for colouring its trades. */
export function rolesOf(cast: Cast | null): Map<string, Role> {
  const m = new Map<string, Role>();
  if (!cast) return m;
  const set = (w: string | undefined, r: Role) => { if (w && !m.has(w)) m.set(w, r); };
  set(cast.dev?.w, "dev"); set(cast.top?.w, "top"); set(cast.bottom?.w, "bottom"); set(cast.whale?.w, "whale");
  set(cast.winner?.w, "winner"); set(cast.loser?.w, "loser"); set(cast.holder?.w, "holder");
  for (const f of cast.first) set(f.w, "first");
  return m;
}

/**
 * What a wallet came out with in this film: what it sold, plus what its trades left it holding at `price`, minus what it
 * paid. The best and worst exit use round trips only, where the held part is zero.
 */
export function resultOf(row: WalletRow, price: number | null): number | null {
  if (row.tokens > 0 && price == null) return null;
  return row.sold + Math.max(0, row.tokens) * (price ?? 0) - row.bought;
}
