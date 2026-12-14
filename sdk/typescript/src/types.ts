// The shapes the Pumvox API answers with. Every number the site prints comes from one of these.

/** One coin as the cinema shows it. Prices and caps are USD; null means the source did not say. */
export interface Coin {
  mint: string;
  name: string;
  symbol: string;
  icon: string | null;
  decimals: number | null;
  price: number | null;
  mcap: number | null;
  fdv: number | null;
  liquidity: number | null;
  holders: number | null;
  supply: number | null;
  circ: number | null;
  launchpad: string | null;
  createdAt: number | null;
  bonded: boolean;
  bondedAt: number | null;
  pool: string | null;
  /** The pump.fun bonding curve while the coin is on it: progress in percent, SOL in the curve. */
  curve: { progress: number; sol: number | null; emptied: boolean; mayhem: boolean } | null;
  change: { m5: number | null; h1: number | null; h6: number | null; h24: number | null };
  volume: { m5: number | null; h1: number | null; h24: number | null };
  traders24: number | null;
  holderChange24: number | null;
  flow1h: { buys: number | null; sells: number | null; traders: number | null; netBuyers: number | null } | null;
  organic: number | null;
  organicLabel: string | null;
  audit: {
    mintOff: boolean | null;
    freezeOff: boolean | null;
    top10: number | null;
    devMints: number | null;
    devMigrations: number | null;
    botPct: number | null;
    bots: number | null;
    devFundedAt: number | null;
    iconReused: boolean;
    bundled: number | null;
    bundles: number | null;
  };
  /** The wallet that created the coin, when the source names it. */
  dev?: string | null;
  [extra: string]: unknown;
}

/** The four screens: what trades hardest, the newest pools, the curves closest to bonding, the newest bonded coins. */
export interface Board {
  lists: { now: Coin[]; premieres: Coin[]; soon: Coin[]; boxoffice: Coin[] };
  at: number;
}

/** One trade as the reel draws it. `t` is ms since the epoch, `usd` the trade's size, `px` the USD price per token. */
export interface Trade {
  t: number;
  buy: boolean;
  usd: number;
  sol?: number | null;
  px: number | null;
  amt: number;
  w: string;
  mev: boolean;
  cat?: string[];
  sig?: string | null;
}

/** Where the next (older) batch of the reel starts. */
export interface Cursor { offset: string; offsetTs: string }

/** A batch of the reel, newest first. */
export interface ReelBatch {
  mint: string;
  trades: Trade[];
  next: Cursor | null;
  /** The Open plan's 24 hours ended inside this batch; older scenes need the Director's cut. */
  locked: boolean;
  /** The batch reached the coin's first trade. */
  end: boolean;
  /** The plan's trade cap was reached. */
  capped: boolean;
  plan: "open" | "director";
  cutoff: number | null;
  preview: boolean;
  at: number;
}

/** A whole film: every batch joined, oldest first. */
export interface Film {
  mint: string;
  trades: Trade[];
  /** True when the film reaches the coin's first trade (the opening scene). */
  fromStart: boolean;
  locked: boolean;
  capped: boolean;
  plan: "open" | "director";
  preview: boolean;
  batches: number;
}

export interface Holder {
  address: string;
  amount: number;
  pct: number | null;
  sol: number | null;
  tags: string[];
  categories: string[];
  /** The wallet that first sent SOL to this holder. */
  funder: string | null;
  fundedAt: number | null;
  /** The bonding curve, an AMM pool or another program account rather than a person. */
  pool: boolean;
}

export interface Holders { mint: string; holders: Holder[]; at: number }

export interface DevHolding { mint: string; dev: string | null; amount: number | null; pct: number | null; at?: number }

export interface Quote {
  side: "buy" | "sell";
  out: { amount: number; token: string; usd: number | null };
  inUsd: number | null;
  priceImpactPct: number | null;
  routes: string[];
  at: number;
}

export interface Plan { name: string; hours: number | null; trades: number }

export interface License {
  contract: string | null;
  live: boolean;
  ticker: string;
  directorMin: number;
  plans: { open: Plan; director: Plan };
  caller: { wallet: string | null; plan: "open" | "director"; preview: boolean; held: number | null; need: number; expiresAt: number | null };
  at: number;
}
