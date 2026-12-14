// A small client for the Pumvox API. Every call is a public read: no account, no key. A Pumvox key ("vx_...", made on
// Your seat by signing one message with a wallet) only matters for the reel, where it opens the Director's cut for a
// wallet that holds enough $VOX. Nothing here signs or sends a transaction.
import type { Board, Coin, Cursor, DevHolding, Film, Holders, License, Quote, ReelBatch } from "./types.js";

export const DEFAULT_BASE = "https://pumvox.fun";
const MINT = /^[1-9A-HJ-NP-Za-km-z]{32,44}$/;
export const isMint = (v: string) => MINT.test(v);

export class PumvoxError extends Error {
  constructor(message: string, readonly status: number, readonly code: string | null = null) { super(message); this.name = "PumvoxError"; }
}

export interface PumvoxOptions {
  /** API host; defaults to PUMVOX_API or https://pumvox.fun. */
  base?: string;
  /** A Pumvox key for the Director's cut; defaults to PUMVOX_KEY. */
  key?: string;
  /** Per-request timeout in ms (default 20,000). */
  timeoutMs?: number;
  fetch?: typeof fetch;
}

const env = (name: string): string | undefined => {
  try { return (globalThis as { process?: { env?: Record<string, string | undefined> } }).process?.env?.[name] || undefined; } catch { return undefined; }
};
const sleep = (ms: number) => new Promise((r) => setTimeout(r, ms));

export class Pumvox {
  readonly base: string;
  readonly key: string | undefined;
  private readonly timeoutMs: number;
  private readonly doFetch: typeof fetch;

  constructor(o: PumvoxOptions = {}) {
    this.base = (o.base ?? env("PUMVOX_API") ?? DEFAULT_BASE).replace(/\/+$/, "");
    this.key = o.key ?? env("PUMVOX_KEY");
    this.timeoutMs = o.timeoutMs ?? 20000;
    this.doFetch = o.fetch ?? globalThis.fetch.bind(globalThis);
  }

  /** GET /api/<route>?action=...; retries twice on 429 and 5xx with a short wait. */
  async get<T>(route: string, action: string, params: Record<string, string | number | undefined | null> = {}): Promise<T> {
    const qs = new URLSearchParams({ action });
    for (const [k, v] of Object.entries(params)) if (v != null && v !== "") qs.set(k, String(v));
    const url = `${this.base}/api/${route}?${qs}`;
    const headers: Record<string, string> = { accept: "application/json" };
    if (this.key) headers.authorization = `Bearer ${this.key}`;
    for (let attempt = 0; ; attempt++) {
      const ctl = new AbortController(), timer = setTimeout(() => ctl.abort(), this.timeoutMs);
      let res: Response;
      try { res = await this.doFetch(url, { headers, signal: ctl.signal }); }
      catch (e) {
        clearTimeout(timer);
        if (attempt < 2) { await sleep(800 * (attempt + 1)); continue; }
        throw new PumvoxError(`Pumvox did not answer (${(e as Error).message}).`, 0, "NETWORK");
      }
      clearTimeout(timer);
      const body = await res.json().catch(() => null) as (T & { error?: string; code?: string }) | null;
      if (res.ok && body) return body as T;
      if ((res.status === 429 || res.status >= 500) && attempt < 2) { await sleep(Number(res.headers.get("retry-after")) * 1000 || 1500 * (attempt + 1)); continue; }
      throw new PumvoxError(body?.error || `Pumvox answered ${res.status}.`, res.status, body?.code ?? null);
    }
  }

  /** The four screens: now showing, premieres, opening soon, box office. */
  board() { return this.get<Board>("films", "board"); }
  /** One coin in full, with its vital signs. */
  coin(mint: string) { return this.get<Coin>("films", "coin", { mint }); }
  /** The largest holders, each with the wallet that first funded it. */
  holders(mint: string) { return this.get<Holders>("films", "holders", { mint }); }
  /** What the coin's creator wallet holds of it right now, read on chain. */
  dev(mint: string) { return this.get<DevHolding>("films", "dev", { mint }); }
  /** Coins by name, ticker or address. */
  search(q: string) { return this.get<{ results: Coin[] }>("films", "search", { q }); }
  /** Up to 60 coins at once. */
  many(mints: string[]) { return this.get<{ coins: Coin[] }>("films", "many", { mints: mints.join(",") }); }
  /** SOL in USD. */
  sol() { return this.get<{ usd: number | null }>("films", "sol"); }
  /** A wallet's SOL and tokens. */
  holdings(wallet: string) { return this.get<Record<string, unknown>>("films", "holdings", { wallet }); }
  /** A quote for a buy (SOL in) or a sell (tokens in). Nothing is signed. */
  quote(mint: string, side: "buy" | "sell", amount: number) {
    return this.get<Quote>("films", "quote", { mint, side, ...(side === "buy" ? { sol: amount } : { amount }) });
  }
  /** The contract, the plans and, with a key, who you are signed in as and what you hold. */
  license() { return this.get<License>("license", "check"); }

  /** One batch of the reel, newest first. `count` is how many trades you already have, so the plan's cap holds. */
  reel(mint: string, { cursor = null, pages = 8, count = 0 }: { cursor?: Cursor | null; pages?: number; count?: number } = {}) {
    return this.get<ReelBatch>("films", "reel", { mint, pages, count, ...(cursor ? { offset: cursor.offset, offsetTs: cursor.offsetTs } : {}) });
  }

  /**
   * The whole film your plan allows, oldest first: batches are read back until the coin's first trade, the Open plan's
   * 24 hours or the plan's cap. `onBatch` sees each batch as it lands (the site spools the reel the same way).
   */
  async film(mint: string, { pages = 12, maxTrades = Infinity, onBatch }: { pages?: number; maxTrades?: number; onBatch?: (b: ReelBatch, total: number) => void } = {}): Promise<Film> {
    const newestFirst: ReelBatch["trades"] = [];
    let cursor: Cursor | null = null, batches = 0, last: ReelBatch | null = null;
    for (;;) {
      const b: ReelBatch = await this.reel(mint, { cursor, pages, count: newestFirst.length });
      batches++; last = b;
      newestFirst.push(...b.trades);
      onBatch?.(b, newestFirst.length);
      if (!b.next || b.locked || b.end || b.capped || newestFirst.length >= maxTrades) break;
      cursor = b.next;
    }
    const trades = newestFirst.slice(0, Number.isFinite(maxTrades) ? maxTrades : undefined).reverse();
    return { mint, trades, fromStart: Boolean(last?.end && !last.locked), locked: Boolean(last?.locked), capped: Boolean(last?.capped), plan: last?.plan ?? "open", preview: Boolean(last?.preview), batches };
  }

  /**
   * A mint, or the coin a search for `text` means: an exact ticker match first (copycats share tickers), then a pump.fun
   * coin, then the biggest market cap. Pass the mint when it matters which coin you get.
   */
  async resolve(text: string): Promise<string> {
    if (isMint(text)) return text;
    const { results } = await this.search(text);
    const t = text.replace(/^\$/, "").toLowerCase();
    const exact = results.filter((c) => (c.symbol || "").toLowerCase() === t);
    const pool = exact.length ? exact : results;
    const pump = pool.filter((c) => c.launchpad === "pump.fun");
    const hit = (pump.length ? pump : pool).slice().sort((a, b) => (b.mcap ?? 0) - (a.mcap ?? 0))[0];
    if (!hit) throw new PumvoxError(`No coin matches "${text}".`, 404, "NOT_FOUND");
    return hit.mint;
  }
}
