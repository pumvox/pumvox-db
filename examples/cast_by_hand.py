"""The cast of a coin, worked out on your own machine from its real trades, with the engine the site runs.

    pip install ./sdk/python
    python examples/cast_by_hand.py <mint or ticker>
"""
import sys

from pumvox import Pumvox, cast_of, result_of, wallets_of

px = Pumvox()
mint = px.resolve(sys.argv[1] if len(sys.argv) > 1 else "MARO")
coin = px.coin(mint)
film = px.film(mint)
cast = cast_of(film["trades"], dev=coin.get("dev"), from_start=film["fromStart"])
if cast is None:
    sys.exit("No trades in this film yet.")

rows = {r["w"]: r for r in wallets_of(film["trades"])}
price = coin.get("price")


def money(v):
    return "-" if v is None else f"{'+' if v > 0 else '-' if v < 0 else ''}${abs(v):,.2f}"


def result(w):
    return money(result_of(rows[w], price)) if w in rows else "-"


span = "from its first trade" if film["fromStart"] else "the part of its life this plan covers"
print(f"{coin['symbol']}: {cast['trades']:,} trades from {cast['wallets']:,} wallets, {span}")
print(f"bought ${cast['volume']['buy']:,.0f} in {cast['counts']['buy']:,} buys, sold ${cast['volume']['sell']:,.0f} in {cast['counts']['sell']:,} sells\n")

named = [
    ("the dev", cast["dev"]),
    ("the whale", cast["whale"]),
    ("sold the top", cast["top"]),
    ("bought the dip", cast["bottom"]),
    ("never sold", cast["holder"]),
]
for role, who in named:
    if who:
        print(f"{role:<15} {who['w']}  {result(who['w'])}")
for role, who in (("best exit", cast["winner"]), ("worst exit", cast["loser"])):
    if who:
        print(f"{role:<15} {who['w']}  paid ${who['bought']:,.2f}, sold ${who['sold']:,.2f}, {money(who['pnl'])}")
for i, f in enumerate(cast["first"], 1):
    print(f"first in #{i:<6} {f['w']}  ${f['usd']:,.2f}")
print(f"\n{cast['bots']['trades']} trades from {cast['bots']['wallets']} wallets flagged as MEV")
