# The cast of a film, worked out from its trades alone. This is the same engine the site runs; spec/cast-vectors.json
# holds its reference answers and every SDK in this repository is tested against them.
#
#   dev          the wallet that created the coin, with what it bought and sold in this film
#   first        the first five wallets to buy in this film (the opening scene only when the film reaches the coin's start)
#   whale        the wallet that bought the most USD
#   top          the wallet that sold the most USD at prices within 10% of the film's highest price
#   bottom       the wallet that bought the most USD at prices within 10% of the lowest price after that high, when that
#                low sits more than 10% under the high
#   winner/loser the best and worst result, sold USD minus bought USD, among wallets that bought and then sold every token
#                they bought inside this film (a round trip, so the result needs no price)
#   holder       the wallet with the biggest buy that never sold in this film
#   bots         trades the feed flags as MEV, and the wallets behind them
# Every number is "in this film": a wallet's trades outside it are not counted.
#
# Trades, rows and the cast are plain dicts with the TypeScript keys, so they round-trip through JSON unchanged.
from ._js import finite, number


def _amount(v):
    # Number(x.amt) || 0: an amount sent as a string still counts, anything unreadable is zero
    if isinstance(v, bool) or not isinstance(v, (int, float)):
        v = number(v)
    return v if v == v else 0


def _sorted(trades):
    # a stable sort, like Array.prototype.sort: trades at the same millisecond keep their order
    return sorted((x for x in trades if isinstance(x, dict) and finite(x.get("t"))), key=lambda x: x["t"])


def _best(rows, score):
    # the first row keeps its place on an equal score
    top = None
    for r in rows:
        if top is None or score(r) > score(top):
            top = r
    return top


def _total(trades):
    # added in order like Array.prototype.reduce; sum() compensates rounding on newer Pythons and would drift
    t = 0
    for x in trades:
        t = t + x["usd"]
    return t


def wallets_of(trades):
    """Every wallet's totals in this film, in the order each first appears."""
    by = {}
    for x in _sorted(trades):
        w = x.get("w")
        r = by.get(w)
        if r is None:
            r = by[w] = {"w": w, "bought": 0, "sold": 0, "buys": 0, "sells": 0, "first": x["t"], "last": x["t"],
                         "tin": 0, "tokens": 0, "mev": 0}
        amt = _amount(x.get("amt"))
        if x.get("buy"):
            r["bought"] += x["usd"]
            r["buys"] += 1
            r["tin"] += amt
            r["tokens"] += amt
        else:
            r["sold"] += x["usd"]
            r["sells"] += 1
            r["tokens"] -= amt
        if x.get("mev"):
            r["mev"] += 1
        r["last"] = x["t"]
    return list(by.values())


def cast_of(trades, dev=None, from_start=False):
    """The cast of a film. `trades` in any order; `dev` the creator's wallet; `from_start` whether the film reaches the
    first trade. None when there are no trades."""
    tr = _sorted(trades)
    if not tr:
        return None
    rows = wallets_of(tr)
    by = {r["w"]: r for r in rows}
    hi = lo = None
    i_hi = 0
    for i, x in enumerate(tr):
        p = x.get("px")
        if p is not None and (hi is None or p > hi):
            hi, i_hi = p, i
    for x in tr[i_hi:]:
        p = x.get("px")
        if p is not None and (lo is None or p < lo):
            lo = p

    def near(buy, target, tol):
        m = {}
        for x in tr:
            p = x.get("px")
            # the side must be a real boolean, as with ===; a zero target matches nothing, as x / 0 does in JavaScript
            if x.get("buy") is buy and p is not None and target is not None and target != 0 \
                    and abs(p - target) / target <= tol:
                m[x.get("w")] = m.get(x.get("w"), 0) + x["usd"]
        top = None
        for w, v in m.items():  # most USD first; the first wallet wins a tie, like a stable sort
            if top is None or v > top[1]:
                top = (w, v)
        return {"w": top[0], "usd": top[1]} if top else None

    firsts = []
    for x in tr:
        if x.get("buy") and not any(f["w"] == x.get("w") for f in firsts):
            firsts.append({"w": x.get("w"), "t": x["t"], "usd": x["usd"], "px": x.get("px")})
        if len(firsts) >= 5:
            break
    # a round trip closes to the token (sums of float amounts leave at most a millionth of the bag)
    exits = [r for r in rows if r["buys"] > 0 and r["sells"] > 0 and r["tin"] > 0
             and abs(r["tokens"]) <= r["tin"] * 1e-6]
    winner = _best(exits, lambda r: r["sold"] - r["bought"])
    loser = _best(exits, lambda r: -(r["sold"] - r["bought"]))
    holder = _best([r for r in rows if r["buys"] > 0 and r["sells"] == 0], lambda r: r["bought"])
    whale = _best([r for r in rows if r["buys"] > 0], lambda r: r["bought"])
    d = (by.get(dev) or {"w": dev, "bought": 0, "sold": 0, "buys": 0, "sells": 0}) if dev else None
    buys = [x for x in tr if x.get("buy")]
    sells = [x for x in tr if not x.get("buy")]
    return {
        "from": tr[0]["t"],
        "to": tr[-1]["t"],
        "trades": len(tr),
        "wallets": len(rows),
        "fromStart": from_start,
        "volume": {"buy": _total(buys), "sell": _total(sells)},
        "counts": {"buy": len(buys), "sell": len(sells)},
        "high": hi,
        "low": lo,
        "dev": {"w": d["w"], "bought": d["bought"], "sold": d["sold"], "buys": d["buys"], "sells": d["sells"]} if d else None,
        "first": firsts,
        "whale": {"w": whale["w"], "usd": whale["bought"], "buys": whale["buys"]} if whale else None,
        "top": near(False, hi, 0.1),
        "bottom": near(True, lo, 0.1) if lo is not None and lo < (hi if hi is not None else 0) * 0.9 else None,
        "winner": {"w": winner["w"], "pnl": winner["sold"] - winner["bought"], "bought": winner["bought"],
                   "sold": winner["sold"]} if winner and winner["sold"] - winner["bought"] > 0 else None,
        "loser": {"w": loser["w"], "pnl": loser["sold"] - loser["bought"], "bought": loser["bought"],
                  "sold": loser["sold"]} if loser and loser["sold"] - loser["bought"] < 0 else None,
        "holder": {"w": holder["w"], "usd": holder["bought"]} if holder else None,
        "bots": {"trades": sum(1 for x in tr if x.get("mev")), "wallets": sum(1 for r in rows if r["mev"] > 0)},
    }


def roles_of(cast):
    """The role of every wallet the cast names (a wallet keeps its first role in this order), for colouring its
    trades. A dict in that order."""
    m = {}
    if not cast:
        return m

    def put(w, role):
        if w and w not in m:
            m[w] = role

    for role in ("dev", "top", "bottom", "whale", "winner", "loser", "holder"):
        put((cast.get(role) or {}).get("w"), role)
    for f in cast.get("first") or []:
        put(f.get("w"), "first")
    return m


def result_of(row, price):
    """What a wallet came out with in this film: what it sold, plus what its trades left it holding at `price`, minus
    what it paid. The best and worst exit use round trips only, where the held part is zero."""
    if row["tokens"] > 0 and price is None:
        return None
    return row["sold"] + max(0, row["tokens"]) * (price if price is not None else 0) - row["bought"]
