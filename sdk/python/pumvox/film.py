# The film in a terminal: every trade drawn where the site puts its cube, time left to right and price bottom to top
# (log scale), cyan where buys outweigh sells, red where sells do, a bigger block for a bigger trade. `frame_of` draws
# the film up to a moment, so a loop of frames replays it the way the reel plays.
import math

from ._js import finite, fixed, precision

COLORS = {"buy": (63, 155, 255), "sell": (255, 59, 78), "lime": (95, 248, 80), "dim": (160, 168, 233)}
BLOCKS = ("·", "▪", "■", "█")
MARK = {"dev": "D", "whale": "W", "top": "T", "bottom": "B", "winner": "+", "loser": "-", "holder": "H"}


def _paint(rgb, s, on):
    return "\x1b[38;2;%d;%d;%dm%s\x1b[0m" % (rgb[0], rgb[1], rgb[2], s) if on else s


def _axis(v):
    s = fixed(v, 2) if v >= 1 else precision(v, 2)
    return ("$" + s).rjust(10)[-10:]


def frame_of(trades, width=72, height=16, up_to=math.inf, color=True, roles=None):
    """The film up to time `up_to` (ms) as `height` lines of `width` cells, plus a price axis on the left. `roles` is
    the dict roles_of returns."""
    width, height = max(1, int(width)), max(1, int(height))
    tr = sorted((x for x in trades if isinstance(x, dict) and finite(x.get("t"))), key=lambda x: x["t"])
    priced = [x for x in tr if x.get("px") is not None and x["px"] > 0]
    if not priced:
        return ["(no priced trades in this film)"]
    t0 = tr[0]["t"]
    t1 = max(tr[-1]["t"], t0 + 1)
    lo, hi = math.inf, -math.inf
    for x in priced:
        lo, hi = min(lo, x["px"]), max(hi, x["px"])
    l0 = math.log(lo)
    l1 = l0 + 1e-9 if math.log(hi) == l0 else math.log(hi)
    cells = [[{"buy": 0, "sell": 0, "mark": ""} for _ in range(width)] for _ in range(height)]
    # each named wallet is marked once, on its biggest trade, so the letters stay sparse
    marks = {}
    if roles:
        top = {}
        for x in priced:
            r = roles.get(x.get("w"))
            if r and MARK.get(r):
                b = top.get(x.get("w"))
                if b is None or x["usd"] > b["usd"]:
                    top[x.get("w")] = x
        for w, x in top.items():
            marks[id(x)] = MARK[roles[w]]
    biggest = 0
    for x in priced:
        if x["t"] > up_to:
            break
        c = min(width - 1, math.floor((x["t"] - t0) / (t1 - t0) * width))
        r = height - 1 - min(height - 1, math.floor((math.log(x["px"]) - l0) / (l1 - l0) * (height - 1) + 0.5))
        cell = cells[r][c]
        if x.get("buy"):
            cell["buy"] += x["usd"]
        else:
            cell["sell"] += x["usd"]
        biggest = max(biggest, cell["buy"] + cell["sell"])
        mark = marks.get(id(x))
        if mark:
            cell["mark"] = mark
    lines = []
    for i, row in enumerate(cells):
        level = _axis(hi) if i == 0 else _axis(lo) if i == height - 1 else " " * 10
        body = []
        for cell in row:
            v = cell["buy"] + cell["sell"]
            if not v:
                body.append(" ")
                continue
            rgb = COLORS["buy"] if cell["buy"] >= cell["sell"] else COLORS["sell"]
            if cell["mark"]:
                body.append(_paint(COLORS["lime"], cell["mark"], color))
                continue
            k = min(len(BLOCKS) - 1, math.floor(math.sqrt(v / (biggest or 1)) * len(BLOCKS)))
            body.append(_paint(rgb, BLOCKS[k], color))
        lines.append(_paint(COLORS["dim"], level, color) + " │" + "".join(body))
    return lines
