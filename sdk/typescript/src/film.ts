// The film in a terminal: every trade drawn where the site puts its cube, time left to right and price bottom to top
// (log scale), cyan where buys outweigh sells, red where sells do, a bigger block for a bigger trade. `frameOf` draws
// the film up to a moment, so a loop of frames replays it the way the reel plays.
import type { Trade } from "./types.js";
import type { Role } from "./cast.js";

export const COLORS = { buy: [63, 155, 255], sell: [255, 59, 78], lime: [95, 248, 80], dim: [160, 168, 233] } as const;
const BLOCKS = ["·", "▪", "■", "█"];
const MARK: Partial<Record<Role, string>> = { dev: "D", whale: "W", top: "T", bottom: "B", winner: "+", loser: "-", holder: "H" };

export interface FrameOptions { width?: number; height?: number; upTo?: number; color?: boolean; roles?: Map<string, Role> }

const paint = (rgb: readonly number[], s: string, on: boolean) => (on ? `\x1b[38;2;${rgb[0]};${rgb[1]};${rgb[2]}m${s}\x1b[0m` : s);

/** The film up to time `upTo` (ms) as `height` lines of `width` cells, plus a price axis on the left. */
export function frameOf(trades: Trade[], { width: w = 72, height: h = 16, upTo = Infinity, color = true, roles }: FrameOptions = {}): string[] {
  // whole cells only: a fractional or tiny size still draws
  const width = Math.max(1, Math.floor(w) || 1), height = Math.max(1, Math.floor(h) || 1);
  const tr = trades.filter((x) => x && Number.isFinite(x.t)).slice().sort((a, b) => a.t - b.t);
  const priced = tr.filter((x) => x.px != null && x.px > 0);
  if (!priced.length) return ["(no priced trades in this film)"];
  const t0 = tr[0].t, t1 = Math.max(tr[tr.length - 1].t, t0 + 1);
  let lo = Infinity, hi = -Infinity;
  for (const x of priced) { lo = Math.min(lo, x.px as number); hi = Math.max(hi, x.px as number); }
  const L0 = Math.log(lo), L1 = Math.log(hi) === L0 ? L0 + 1e-9 : Math.log(hi);
  const cells = Array.from({ length: height }, () => Array.from({ length: width }, () => ({ buy: 0, sell: 0, mark: "" })));
  // each named wallet is marked once, on its biggest trade, so the letters stay sparse
  const marks = new Map<Trade, string>();
  if (roles) {
    const top = new Map<string, Trade>();
    for (const x of priced) { const r = roles.get(x.w); if (r && MARK[r]) { const b = top.get(x.w); if (!b || x.usd > b.usd) top.set(x.w, x); } }
    for (const [w, x] of top) marks.set(x, MARK[roles.get(w) as Role] as string);
  }
  let biggest = 0;
  for (const x of priced) {
    if (x.t > upTo) break;
    const c = Math.min(width - 1, Math.floor(((x.t - t0) / (t1 - t0)) * width));
    const r = height - 1 - Math.min(height - 1, Math.floor(((Math.log(x.px as number) - L0) / (L1 - L0)) * (height - 1) + 0.5));
    const cell = cells[r][c];
    if (x.buy) cell.buy += x.usd; else cell.sell += x.usd;
    biggest = Math.max(biggest, cell.buy + cell.sell);
    const mark = marks.get(x);
    if (mark) cell.mark = mark;
  }
  const axis = (v: number) => {
    const s = v >= 1 ? v.toFixed(2) : v.toPrecision(2);
    return ("$" + s).padStart(10).slice(-10);
  };
  return cells.map((row, i) => {
    const level = i === 0 ? axis(hi) : i === height - 1 ? axis(lo) : " ".repeat(10);
    const body = row.map((cell) => {
      const v = cell.buy + cell.sell;
      if (!v) return " ";
      const rgb = cell.buy >= cell.sell ? COLORS.buy : COLORS.sell;
      if (cell.mark) return paint(COLORS.lime, cell.mark, color);
      const k = Math.min(BLOCKS.length - 1, Math.floor(Math.sqrt(v / (biggest || 1)) * BLOCKS.length));
      return paint(rgb, BLOCKS[k], color);
    }).join("");
    return `${paint(COLORS.dim, level, color)} │${body}`;
  });
}
