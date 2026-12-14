# pumvox for Python

Read any pump.fun coin the way Pumvox films it: the four screens, the reel of real trades, the cast worked out from
them and the funders behind the top holders. This is a port of the TypeScript SDK in `sdk/typescript`. The cast engine
is tested against the same reference answers in `spec/cast-vectors.json`, and the CLI prints the same text.

Python 3.9 or newer, standard library only. Every call is a public read; nothing signs or sends a transaction.

## Install

From the root of this repository:

```sh
pip install ./sdk/python
```

## CLI

```sh
pumvox board                       # the four screens: now showing, premieres, opening soon, box office
pumvox coin <mint|ticker>          # the coin's vital signs
pumvox film <mint|ticker>          # replay its real trades (--static, --seconds 8, --width 72, --height 16)
pumvox cast <mint|ticker>          # the cast, worked out from the trades
pumvox funders <mint|ticker>       # the top holders, who funded them and the clusters they form
pumvox quote <mint> buy <sol>      # a quote for a buy (or: sell <tokens>); nothing is signed
pumvox search <text>               # coins by name, ticker or address
pumvox license                     # the plans, the $VOX contract and, with a key, your plan
```

Flags:

- `--api <url>` another host (or `PUMVOX_API`)
- `--key <vx_...>` a Pumvox key, which opens the Director's cut for a wallet that holds enough $VOX (or `PUMVOX_KEY`)
- `--json` the raw answer
- `--no-color` plain text, `--color` forces colours

Colour is off when `NO_COLOR` is set or the output is not a terminal. `python -m pumvox` runs the same CLI.

A ticker resolves to the coin whose ticker matches exactly, then to a pump.fun coin, then to the biggest market cap.
Pass the mint when you need one coin for certain.

## Library

```python
import sys

from pumvox import Pumvox, cast_of, clusters_of, frame_of, roles_of
from pumvox.format import signed

px = Pumvox()  # reads PUMVOX_API and PUMVOX_KEY; Pumvox(base=..., key=..., timeout=20) to set them here
mint = px.resolve(sys.argv[1])  # a mint, or a ticker
coin = px.coin(mint)
film = px.film(mint)  # every batch your plan allows, oldest first
cast = cast_of(film["trades"], dev=coin.get("dev"), from_start=film["fromStart"])

if cast and cast["winner"]:
    print("best exit", cast["winner"]["w"], signed(cast["winner"]["pnl"]))
print("\n".join(frame_of(film["trades"], width=60, height=12, roles=roles_of(cast))))

for cluster in clusters_of(px.holders(mint)["holders"]):
    print(cluster["n"], cluster["funder"], cluster["size"], cluster["pct"])
```

Answers are plain dicts with the API's own keys (`fromStart`, `offsetTs` and so on), so they round-trip through JSON
unchanged. Errors raise `PumvoxError` with `message`, `status` and the API's `code`; the client retries twice on 429,
5xx and network errors first.

## Tests

```sh
cd sdk/python
python -m pytest
```
