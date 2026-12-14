# Plain number formats for the CLI: USD with K/M/B, counts with commas, short addresses.
from datetime import datetime, timedelta, timezone

from ._js import finite, fixed, grouped, js_round, precision

_EPOCH = datetime(1970, 1, 1, tzinfo=timezone.utc)


def usd(v):
    if v is None or not finite(v):
        return "—"
    a, sign = abs(v), "-" if v < 0 else ""
    if a >= 1e9:
        return "%s$%sB" % (sign, fixed(a / 1e9, 2))
    if a >= 1e6:
        return "%s$%sM" % (sign, fixed(a / 1e6, 2))
    if a >= 1e3:
        return "%s$%sK" % (sign, fixed(a / 1e3, 1))
    if a >= 1:
        return "%s$%s" % (sign, fixed(a, 2))
    if a == 0:
        return "$0"
    return "%s$%s" % (sign, precision(a, 3))


def signed(v):
    return "—" if v is None or not finite(v) else ("+" if v > 0 else "") + usd(v)


def pct(v, digits=1):
    return "—" if v is None or not finite(v) else ("+" if v > 0 else "") + fixed(v, digits) + "%"


def count(v):
    return "—" if v is None or not finite(v) else grouped(js_round(v))


def short(w):
    return "—" if not w else w[:4] + "…" + w[-4:] if len(w) > 12 else w


def plural(n, one, many=None):
    return "%s %s" % (count(n), one if n == 1 else many if many is not None else one + "s")


def clock(ms):
    d = _EPOCH + timedelta(milliseconds=int(ms))  # Date keeps whole milliseconds, cut toward zero
    return "%04d-%02d-%02d %02d:%02d:%02d UTC" % (d.year, d.month, d.day, d.hour, d.minute, d.second)
