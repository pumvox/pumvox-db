# The client against a fake opener: the URLs it builds, the key header, retries, errors and paging a whole film.
import email.message
import io
import json
import urllib.error
from urllib.response import addinfourl

import pytest

import pumvox.client
from pumvox import Pumvox, PumvoxError

MINT = "So11111111111111111111111111111111111111112"


def headers(extra=None):
    m = email.message.Message()
    m["Content-Type"] = "application/json"
    for k, v in (extra or {}).items():
        m[k] = v
    return m


def reply(status, body, extra=None):
    return addinfourl(io.BytesIO(json.dumps(body).encode()), headers(extra), "https://example.test/", status)


@pytest.fixture
def waits(monkeypatch):
    seen = []
    monkeypatch.setattr(pumvox.client, "_sleep", seen.append)
    return seen


def test_builds_action_urls_and_sends_the_key_as_a_bearer_token():
    seen = []

    def opener(req, timeout):
        seen.append(req)
        return reply(200, {"results": []})

    Pumvox(base="https://example.test/", key="vx_abc", opener=opener).search("pump cat")
    assert seen[0].full_url == "https://example.test/api/films?action=search&q=pump+cat"
    assert seen[0].get_header("Authorization") == "Bearer vx_abc"


def test_the_host_and_key_come_from_the_environment(monkeypatch):
    monkeypatch.setenv("PUMVOX_API", "https://env.test//")
    monkeypatch.setenv("PUMVOX_KEY", "vx_env")
    px = Pumvox()
    assert (px.base, px.key) == ("https://env.test", "vx_env")
    monkeypatch.delenv("PUMVOX_API")
    monkeypatch.delenv("PUMVOX_KEY")
    assert (Pumvox().base, Pumvox().key) == ("https://pumvox.fun", None)


def test_a_quote_sends_sol_for_a_buy_and_amount_for_a_sell():
    urls = []

    def opener(req, timeout):
        urls.append(req.full_url)
        return reply(200, {})

    px = Pumvox(base="https://example.test", opener=opener)
    px.quote(MINT, "buy", 0.5)
    px.quote(MINT, "sell", 1000)
    assert "side=buy&sol=0.5" in urls[0]
    assert "side=sell&amount=1000" in urls[1]


def test_retries_a_429_and_then_answers(waits):
    calls = []

    def opener(req, timeout):
        calls.append(req)
        if len(calls) < 2:
            body = io.BytesIO(b'{"error": "Slow down", "code": "RATE_LIMITED"}')
            raise urllib.error.HTTPError(req.full_url, 429, "Too Many Requests", headers({"Retry-After": "0.01"}), body)
        return reply(200, {"usd": 140})

    assert Pumvox(base="https://example.test", opener=opener).sol() == {"usd": 140}
    assert len(calls) == 2
    assert waits == [0.01]


def test_a_4xx_becomes_a_pumvox_error_with_the_apis_sentence_and_code():
    px = Pumvox(base="https://example.test", opener=lambda req, timeout: reply(400, {"error": "That is not a Solana token address."}))
    with pytest.raises(PumvoxError) as e:
        px.coin("nope")
    assert (e.value.status, e.value.code) == (400, None)
    assert "Solana token address" in e.value.message
    px = Pumvox(base="https://example.test", opener=lambda req, timeout: reply(403, {"error": "Locked", "code": "LOCKED"}))
    with pytest.raises(PumvoxError) as e:
        px.coin(MINT)
    assert (e.value.status, e.value.code, str(e.value)) == (403, "LOCKED", "Locked")


def test_network_errors_are_retried_twice_then_reported(waits):
    def opener(req, timeout):
        raise urllib.error.URLError("connection refused")

    with pytest.raises(PumvoxError) as e:
        Pumvox(base="https://example.test", opener=opener).board()
    assert (e.value.status, e.value.code) == (0, "NETWORK")
    assert e.value.message == "Pumvox did not answer (connection refused)."
    assert waits == [0.8, 1.6]


def test_film_pages_back_until_the_first_trade_and_returns_trades_oldest_first():
    batches = [
        {"trades": [{"t": 3, "buy": True, "usd": 1, "px": 1, "amt": 1, "w": "a", "mev": False}],
         "next": {"offset": "1000001", "offsetTs": "2026-12-13T00:00:02Z"}, "locked": False, "end": False,
         "capped": False, "plan": "director", "preview": True},
        {"trades": [{"t": 2, "buy": False, "usd": 1, "px": 1, "amt": 1, "w": "b", "mev": False},
                    {"t": 1, "buy": True, "usd": 1, "px": 1, "amt": 1, "w": "b", "mev": False}],
         "next": None, "locked": False, "end": True, "capped": False, "plan": "director", "preview": True},
    ]
    urls, seen = [], []

    def opener(req, timeout):
        urls.append(req.full_url)
        return reply(200, batches[len(urls) - 1])

    f = Pumvox(base="https://example.test", opener=opener).film(MINT, on_batch=lambda b, total: seen.append(total))
    assert [x["t"] for x in f["trades"]] == [1, 2, 3]
    assert (f["fromStart"], f["locked"], f["plan"], f["preview"], f["batches"]) == (True, False, "director", True, 2)
    assert seen == [1, 3]
    assert "count=1&offset=1000001&offsetTs=2026-12-13T00%3A00%3A02Z" in urls[1]


def test_resolve_prefers_the_exact_ticker_on_pumpfun_with_the_biggest_cap():
    results = [
        {"mint": "Copy1111111111111111111111111111111111111111", "symbol": "MAROX", "launchpad": "pump.fun", "mcap": 9e6},
        {"mint": "Copy2222222222222222222222222222222222222222", "symbol": "MARO", "launchpad": "pump.fun", "mcap": 900},
        {"mint": "Real3333333333333333333333333333333333333333", "symbol": "maro", "launchpad": "pump.fun", "mcap": 5500},
        {"mint": "Else4444444444444444444444444444444444444444", "symbol": "MARO", "launchpad": "other", "mcap": 1e7},
    ]
    px = Pumvox(base="https://example.test", opener=lambda req, timeout: reply(200, {"results": results}))
    assert px.resolve("$MARO") == "Real3333333333333333333333333333333333333333"
    assert px.resolve(MINT) == MINT


def test_resolve_falls_back_to_pumpfun_then_the_biggest_cap_and_the_first_on_a_tie():
    coins = [
        {"mint": "COPY", "symbol": "CATS", "launchpad": "pump.fun", "mcap": 9e6},
        {"mint": "OTHER", "symbol": "CAT", "launchpad": "bonk", "mcap": 5e6},
        {"mint": "SMALL", "symbol": "cat", "launchpad": "pump.fun", "mcap": 1e4},
        {"mint": "BIG", "symbol": "CAT", "launchpad": "pump.fun", "mcap": 2e5},
        {"mint": "UNPRICED", "symbol": "CAT", "launchpad": "pump.fun", "mcap": None},
    ]
    px = Pumvox(base="https://example.test", opener=lambda req, timeout: reply(200, {"results": coins}))
    assert px.resolve("$cat") == "BIG"
    assert px.resolve("dog") == "COPY"
    plain = [{"mint": "A", "symbol": "A", "mcap": None}, {"mint": "B", "symbol": "B", "mcap": 7},
             {"mint": "C", "symbol": "C", "mcap": 7}]
    px = Pumvox(base="https://example.test", opener=lambda req, timeout: reply(200, {"results": plain}))
    assert px.resolve("dog") == "B"
    empty = Pumvox(base="https://example.test", opener=lambda req, timeout: reply(200, {"results": []}))
    with pytest.raises(PumvoxError) as e:
        empty.resolve("nothing")
    assert (e.value.status, e.value.code) == (404, "NOT_FOUND")
