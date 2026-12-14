# How Pumvox is built

## The pieces

```mermaid
flowchart LR
  subgraph Browser
    UI["React 19 pages"] --> W3["Three.js voxel world and reel"]
    UI --> Wal["Your wallet"]
  end
  UI -- "GET /api/films, /api/license" --> F["Vercel functions"]
  UI -- "POST /api/swap (this site only)" --> F
  F -- "board, coins, trades, holders, quotes" --> J["Jupiter data and Ultra APIs"]
  F -- "curves, balances, the dev's bag, $VOX held" --> R["Solana RPC"]
  F -- "coin pictures" --> I["IPFS gateways"]
  Wal -- "signs swaps and the sign-in message" --> UI
```

- **Front end:** Vite and React 19. The home is one pixel screen over a Three.js voxel world (10,816 voxels built from
  the logo's own pixels); a film page is a terminal around the reel, in the logo's palette.
- **Server:** plain Vercel functions, two route shapes. GET routes take `?action=` and are public; POST routes take
  `{action}` and answer only the site's own origin.
- **Data:** coins, boards, trades and holders come from Jupiter's public data API, swaps from Jupiter Ultra, curves and
  balances from Solana itself. Pumvox is not affiliated with pump.fun or Jupiter.
- **No database.** The license is checked from a signed message and the chain on every call; the watchlist lives in
  your browser.

## Caching

| What | Kept for |
|---|---|
| the newest page of a coin's trades | 5 s |
| older pages of trades (they never change) | 10 min |
| a wallet's $VOX balance | 1 min |
| a coin's holders with funders | 30 s |
| quotes | 8 s |
| coin pictures | a week, at the edge |

Each GET action also has an edge cache and a per-IP limit, listed in [api.md](api.md).

## Safety

- Pumvox never holds a key that can move funds. The ticket builds a swap, your wallet signs it in your browser and the
  server only relays the signed transaction.
- The sign-in message signs no transaction and moves nothing; it says so in its own words.
- The swap route answers only the Pumvox site, so no other page can build transactions through it.
- The SDKs in this repository only read.
