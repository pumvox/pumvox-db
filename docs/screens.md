# The four screens

The home and every film page list tonight's films on four screens. They are pump.fun coins only, read live; the
answer is cached at the edge for 10 seconds, so everyone sees the same lists.

| Screen | What it shows | Order |
|---|---|---|
| **Now showing** | the coins trading hardest this hour | trending first |
| **Premieres** | the newest pools | newest first |
| **Opening soon** | coins still on their bonding curve and past 10% of it | closest to bonding first |
| **Box office** | coins that bonded and still trade | newest bonded first |

Each row shows the coin's picture, ticker, market cap, 24 h change and, on the curve, its progress. Pick one and its film
starts. A star keeps it in your watchlist, kept in your browser only, beside every film you open.

`pumvox board` prints the four screens in a terminal; `/api/films?action=board` answers the same lists.
