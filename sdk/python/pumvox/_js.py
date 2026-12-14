# JavaScript's rules for numbers and strings, so this SDK computes and prints exactly what the TypeScript one does:
# toFixed and toPrecision round the exact binary value with halves going up, String(n) and JSON.stringify print the
# shortest digits that read back as n, toLocaleString rounds those digits with halves away from zero, and string
# lengths count UTF-16 units.
import json
import math
import re
from decimal import ROUND_HALF_UP, Decimal, localcontext

_DECIMAL = re.compile(r"[+-]?(?:(?:\d+\.?\d*|\.\d+)(?:[eE][+-]?\d+)?|Infinity)", re.ASCII)
_RADIX = re.compile(r"0(?:[xX][0-9a-fA-F]+|[oO][0-7]+|[bB][01]+)")
_LONE = re.compile("[\ud800-\udfff]")


def finite(v):
    """Number.isFinite: a real number, never a bool or a numeric string."""
    if isinstance(v, bool) or not isinstance(v, (int, float)):
        return False
    try:
        return math.isfinite(v)
    except OverflowError:  # an int too big for a double, which JavaScript reads as Infinity
        return False


def truthy(v):
    """JavaScript truthiness: an empty object or list still counts, NaN does not."""
    if v is None or v is False:
        return False
    if isinstance(v, (int, float)):
        return v == v and v != 0
    if isinstance(v, str):
        return v != ""
    return True


def number(v):
    """Number(v) for what a CLI flag or the API can hand over: None reads as NaN, like undefined."""
    if v is None:
        return math.nan
    if isinstance(v, bool):
        return 1.0 if v else 0.0
    if isinstance(v, (int, float)):
        return float(v)
    s = str(v).strip()
    if not s:
        return 0.0
    if _DECIMAL.fullmatch(s):
        return float(s.replace("Infinity", "inf"))
    if _RADIX.fullmatch(s):
        return float(int(s, 0))
    return math.nan


def num_str(x):
    """String(x) for a number."""
    x = float(x)
    if x != x:
        return "NaN"
    if x == 0:
        return "0"
    if x < 0:
        return "-" + num_str(-x)
    if x == math.inf:
        return "Infinity"
    t = Decimal(repr(x)).normalize().as_tuple()
    digits = "".join(map(str, t.digits))
    k, n = len(digits), t.exponent + len(digits)
    if k <= n <= 21:
        return digits + "0" * (n - k)
    if 0 < n <= 21:
        return digits[:n] + "." + digits[n:]
    if -6 < n <= 0:
        return "0." + "0" * -n + digits
    e = n - 1
    mantissa = digits if k == 1 else digits[0] + "." + digits[1:]
    return mantissa + "e" + ("+" if e >= 0 else "-") + str(abs(e))


def string(v):
    """String(v), which is also what a template literal prints."""
    if v is None:
        return "null"
    if v is True:
        return "true"
    if v is False:
        return "false"
    if isinstance(v, (int, float)):
        return num_str(v)
    if isinstance(v, (list, tuple)):
        return ",".join("" if x is None else string(x) for x in v)
    return str(v)


def fixed(x, digits=0):
    """x.toFixed(digits)."""
    x = float(x)
    if x != x:
        return "NaN"
    if abs(x) >= 1e21:
        return num_str(x)
    sign = "-" if x < 0 else ""
    with localcontext() as ctx:
        ctx.prec = 400
        q = Decimal(abs(x)).quantize(Decimal(1).scaleb(-digits), rounding=ROUND_HALF_UP)
    return sign + format(q, "f")


def precision(x, p):
    """x.toPrecision(p)."""
    x = float(x)
    if x != x:
        return "NaN"
    sign = ""
    if x < 0:
        sign, x = "-", -x
    if x == math.inf:
        return sign + "Infinity"
    if x == 0:
        m, e = "0" * p, 0
    else:
        with localcontext() as ctx:
            ctx.prec = 400
            d = Decimal(x)
            e = d.adjusted()
            q = d.quantize(Decimal(1).scaleb(e - p + 1), rounding=ROUND_HALF_UP)
            if q.adjusted() > e:  # 9.99 became 10.0: the leading digit moved one place left
                e += 1
                q = d.quantize(Decimal(1).scaleb(e - p + 1), rounding=ROUND_HALF_UP)
        m = "".join(map(str, q.as_tuple().digits))
    if e < -6 or e >= p:
        mantissa = m if p == 1 else m[0] + "." + m[1:]
        return sign + mantissa + "e" + ("+" if e >= 0 else "-") + str(abs(e))
    if e == p - 1:
        return sign + m
    if e >= 0:
        return sign + m[: e + 1] + "." + m[e + 1 :]
    return sign + "0." + "0" * -(e + 1) + m


def js_round(x):
    """Math.round: halves go toward +Infinity and a zero keeps the sign of x."""
    if not finite(x):
        return x
    r = math.floor(x)
    if x - r >= 0.5:
        r += 1
    if r == 0 and (x < 0 or math.copysign(1.0, x) < 0):
        return -0.0
    return r


def grouped(x, max_fraction=3):
    """x.toLocaleString("en-US", { maximumFractionDigits }): commas every three digits, halves away from zero."""
    x = float(x)
    if x != x:
        return "NaN"
    sign = "-" if x < 0 or math.copysign(1.0, x) < 0 else ""
    if math.isinf(x):
        return sign + "∞"
    with localcontext() as ctx:
        ctx.prec = 400
        q = Decimal(repr(abs(x))).quantize(Decimal(1).scaleb(-max_fraction), rounding=ROUND_HALF_UP)
    whole, _, fraction = format(q, "f").partition(".")
    fraction = fraction.rstrip("0")
    return sign + "{:,}".format(int(whole)) + ("." + fraction if fraction else "")


def units(s):
    """s.length: characters outside the Basic Multilingual Plane count twice."""
    return len(s) + sum(1 for ch in s if ord(ch) > 0xFFFF)


def head(s, n):
    """s.slice(0, n) in UTF-16 units; a pair cut in half prints as U+FFFD, the way Node writes it."""
    out, used = [], 0
    for ch in s:
        w = 2 if ord(ch) > 0xFFFF else 1
        if used + w > n:
            if used < n:
                out.append("�")
            break
        out.append(ch)
        used += w
    return "".join(out)


def pad_end(s, n):
    return s + " " * max(0, n - units(s))


def pad_start(s, n):
    return " " * max(0, n - units(s)) + s


def stringify(v, indent=2):
    """JSON.stringify(v, null, indent)."""
    return _json(v, " " * indent, "")


def _json(v, step, at):
    if v is None or v is True or v is False:
        return string(v)
    if isinstance(v, (int, float)):
        return num_str(v) if finite(v) else "null"
    if isinstance(v, str):
        return _LONE.sub(lambda m: "\\u%04x" % ord(m.group()), json.dumps(v, ensure_ascii=False))
    inner = at + step
    # no indent writes everything on one line with no spaces, as JSON.stringify(v) does
    nl, colon = ("\n", ": ") if step else ("", ":")
    if isinstance(v, dict):
        if not v:
            return "{}"
        items = [inner + _json(str(k), step, inner) + colon + _json(x, step, inner) for k, x in v.items()]
        return "{" + nl + ("," + nl).join(items) + nl + at + "}"
    if isinstance(v, (list, tuple)):
        if not v:
            return "[]"
        return "[" + nl + ("," + nl).join(inner + _json(x, step, inner) for x in v) + nl + at + "]"
    raise TypeError("cannot write %s as JSON" % type(v).__name__)
