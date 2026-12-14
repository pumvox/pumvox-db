// Who funded the top holders: Pumvox reads the largest holders of a coin with the wallet that first sent each one SOL,
// leaves out the curve and pool accounts, takes the top 50 and groups holders that share a funder into clusters.
import type { Holder } from "./types.js";

export interface Cluster { funder: string; n: number; holders: Holder[]; size: number; pct: number }

/** The holders a person could be behind: the top `limit` once the curve, pool and program accounts are left out. */
export const peopleOf = (holders: Holder[], limit = 50) => holders.filter((h) => !h.pool).slice(0, limit);

/** Holders that share a funder, biggest share first. A shared funder can be one person or an exchange paying out a crowd. */
export function clustersOf(holders: Holder[], { limit = 50 }: { limit?: number } = {}): Cluster[] {
  const by = new Map<string, Holder[]>();
  for (const h of peopleOf(holders, limit)) if (h.funder) by.set(h.funder, [...(by.get(h.funder) || []), h]);
  const share = (hs: Holder[]) => hs.reduce((t, h) => t + (h.pct || 0), 0);
  return [...by.entries()]
    .filter(([, hs]) => hs.length > 1)
    .sort((a, b) => share(b[1]) - share(a[1]))
    .map(([funder, hs], i) => ({ funder, n: i + 1, holders: hs, size: hs.length, pct: share(hs) }));
}
