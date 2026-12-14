# The cast engine against the reference answers in spec/cast-vectors.json (the engine the site runs).
import json
import math
from pathlib import Path

import pytest

from pumvox import cast_of, result_of, roles_of, wallets_of

# three levels up from tests/: sdk/python/tests -> the repository root, like the TypeScript test's ../../../spec
VECTORS = json.loads((Path(__file__).resolve().parents[3] / "spec" / "cast-vectors.json").read_text(encoding="utf-8"))


def same(got, want, path="cast"):
    if isinstance(want, bool) or want is None or isinstance(want, str):
        assert got is want or (isinstance(want, str) and got == want), "%s: %r != %r" % (path, got, want)
    elif isinstance(want, (int, float)):
        assert isinstance(got, (int, float)) and not isinstance(got, bool), "%s: %r is not a number" % (path, got)
        assert math.isclose(got, want, rel_tol=1e-9), "%s: %r != %r" % (path, got, want)
    elif isinstance(want, list):
        assert isinstance(got, list) and len(got) == len(want), "%s: %r != %r" % (path, got, want)
        for i, (g, w) in enumerate(zip(got, want)):
            same(g, w, "%s[%d]" % (path, i))
    else:
        assert isinstance(got, dict) and set(got) == set(want), "%s: keys %r != %r" % (path, got, want)
        for k in want:
            same(got[k], want[k], "%s.%s" % (path, k))


@pytest.mark.parametrize("case", VECTORS["cases"], ids=[c["name"] for c in VECTORS["cases"]])
def test_cast_vector(case):
    options = case["options"]
    cast = cast_of(case["trades"], dev=options.get("dev"), from_start=options.get("fromStart", False))
    same(cast, case["cast"])
    # the same roles in the same order
    assert list(roles_of(cast).items()) == list(case["roles"].items())


def test_a_result_prices_what_is_still_held():
    trades = [
        {"t": 1, "buy": True, "usd": 10, "px": 1, "amt": 10, "w": "a", "mev": False},
        {"t": 2, "buy": False, "usd": 8, "px": 2, "amt": 4, "w": "a", "mev": False},
    ]
    row = wallets_of(trades)[0]
    assert row["tokens"] == 6
    assert result_of(row, 3) == 8 + 6 * 3 - 10
    assert result_of(row, None) is None


def test_ties_keep_the_first_wallet():
    # equal buys: the whale is the first to appear; equal sells near the high: the first seller is the top
    trades = [
        {"t": 1, "buy": True, "usd": 50, "px": 1.0, "amt": 50, "w": "early", "mev": False},
        {"t": 2, "buy": True, "usd": 50, "px": 1.0, "amt": 50, "w": "late", "mev": False},
        {"t": 3, "buy": False, "usd": 20, "px": 1.0, "amt": 20, "w": "late", "mev": False},
        {"t": 3, "buy": False, "usd": 20, "px": 1.0, "amt": 20, "w": "early", "mev": False},
    ]
    cast = cast_of(trades)
    assert cast["whale"]["w"] == "early"
    assert cast["top"] == {"w": "late", "usd": 20}
