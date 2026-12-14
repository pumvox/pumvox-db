# A small client for the Pumvox API. Every call is a public read: no account, no key. A Pumvox key ("vx_...", made on
# Your seat by signing one message with a wallet) only matters for the reel, where it opens the Director's cut for a
# wallet that holds enough $VOX. Nothing here signs or sends a transaction.
import http.client
import json
import math
import os
import re
import time
import urllib.error
import urllib.request
from urllib.parse import quote_plus

from . import __version__
from ._js import number, string, truthy

DEFAULT_BASE = "https://pumvox.fun"
_MINT = re.compile(r"[1-9A-HJ-NP-Za-km-z]{32,44}")


def is_mint(v):
    return isinstance(v, str) and _MINT.fullmatch(v) is not None


class PumvoxError(Exception):
    def __init__(self, message, status, code=None):
        super().__init__(message)
        self.message = message
        self.status = status
        self.code = code


def _sleep(seconds):
    time.sleep(seconds)


def _encode(s):
    # the same bytes URLSearchParams writes: only letters, digits and * - . _ stay as they are
    return quote_plus(s, safe="*").replace("~", "%7E")


def _reason(e):
    return str(getattr(e, "reason", None) or e) or type(e).__name__


class Pumvox:
    def __init__(self, base=None, key=None, timeout=20, opener=None):
        """`base` defaults to PUMVOX_API or https://pumvox.fun, `key` to PUMVOX_KEY, `timeout` is in seconds.
        `opener` is called like urllib.request.urlopen(request, timeout=...); tests hand in a fake one."""
        self.base = (base if base is not None else os.environ.get("PUMVOX_API") or DEFAULT_BASE).rstrip("/")
        self.key = key if key is not None else os.environ.get("PUMVOX_KEY") or None
        self.timeout = timeout
        self._open = opener or urllib.request.urlopen

    def get(self, route, action, params=None):
        """GET /api/<route>?action=...; retries twice on 429, 5xx and network errors with a short wait."""
        query = {"action": action}
        for k, v in (params or {}).items():
            if v is not None and v != "":
                query[k] = string(v)
        url = "%s/api/%s?%s" % (self.base, route, "&".join(_encode(k) + "=" + _encode(v) for k, v in query.items()))
        headers = {"Accept": "application/json", "User-Agent": "pumvox-python/" + __version__}
        if self.key:
            headers["Authorization"] = "Bearer " + self.key
        attempt = 0
        while True:
            try:
                res = self._open(urllib.request.Request(url, headers=headers), timeout=self.timeout)
            except urllib.error.HTTPError as e:
                res = e  # an HTTP error still carries the API's answer
            except (OSError, http.client.HTTPException, ValueError) as e:
                if attempt < 2:
                    _sleep(0.8 * (attempt + 1))
                    attempt += 1
                    continue
                raise PumvoxError("Pumvox did not answer (%s)." % _reason(e), 0, "NETWORK") from None
            status = getattr(res, "status", None) or getattr(res, "code", None) or 0
            headers_in = getattr(res, "headers", None)
            retry_after = headers_in.get("Retry-After") if headers_in is not None else None
            try:
                body = json.loads(res.read())
            except Exception:
                body = None
            try:
                res.close()
            except Exception:
                pass
            if 200 <= status <= 299 and truthy(body):
                return body
            if (status == 429 or status >= 500) and attempt < 2:
                wait = number(retry_after) * 1000
                if not truthy(wait):
                    wait = 1500 * (attempt + 1)
                if not 1 <= wait <= 2147483647:  # what setTimeout does with a delay it cannot hold
                    wait = 1
                _sleep(wait / 1000)
                attempt += 1
                continue
            error = body.get("error") if isinstance(body, dict) else None
            code = body.get("code") if isinstance(body, dict) else None
            raise PumvoxError(string(error) if truthy(error) else "Pumvox answered %d." % status, status, code)

    def board(self):
        """The four screens: now showing, premieres, opening soon, box office."""
        return self.get("films", "board")

    def coin(self, mint):
        """One coin in full, with its vital signs."""
        return self.get("films", "coin", {"mint": mint})

    def holders(self, mint):
        """The largest holders, each with the wallet that first funded it."""
        return self.get("films", "holders", {"mint": mint})

    def dev(self, mint):
        """What the coin's creator wallet holds of it right now, read on chain."""
        return self.get("films", "dev", {"mint": mint})

    def search(self, q):
        """Coins by name, ticker or address."""
        return self.get("films", "search", {"q": q})

    def many(self, mints):
        """Up to 60 coins at once."""
        return self.get("films", "many", {"mints": ",".join(mints)})

    def sol(self):
        """SOL in USD."""
        return self.get("films", "sol")

    def holdings(self, wallet):
        """A wallet's SOL and tokens."""
        return self.get("films", "holdings", {"wallet": wallet})

    def quote(self, mint, side, amount):
        """A quote for a buy (SOL in) or a sell (tokens in). Nothing is signed."""
        params = {"mint": mint, "side": side}
        params["sol" if side == "buy" else "amount"] = amount
        return self.get("films", "quote", params)

    def license(self):
        """The contract, the plans and, with a key, who you are signed in as and what you hold."""
        return self.get("license", "check")

    def reel(self, mint, cursor=None, pages=8, count=0):
        """One batch of the reel, newest first. `count` is how many trades you already have, so the plan's cap holds."""
        params = {"mint": mint, "pages": pages, "count": count}
        if cursor:
            params["offset"] = cursor.get("offset")
            params["offsetTs"] = cursor.get("offsetTs")
        return self.get("films", "reel", params)

    def film(self, mint, pages=12, max_trades=None, on_batch=None):
        """The whole film your plan allows, oldest first: batches are read back until the coin's first trade, the Open
        plan's 24 hours or the plan's cap. `on_batch(batch, total)` sees each batch as it lands (the site spools the
        reel the same way). `max_trades` None means no limit."""
        newest_first = []
        cursor, batches, last = None, 0, None
        while True:
            b = self.reel(mint, cursor=cursor, pages=pages, count=len(newest_first))
            batches += 1
            last = b
            newest_first.extend(b.get("trades") or [])
            if on_batch:
                on_batch(b, len(newest_first))
            if (not truthy(b.get("next")) or b.get("locked") or b.get("end") or b.get("capped")
                    or (max_trades is not None and len(newest_first) >= max_trades)):
                break
            cursor = b["next"]
        if max_trades is not None and math.isfinite(max_trades):
            newest_first = newest_first[: int(max_trades)]
        plan = last.get("plan")
        return {
            "mint": mint,
            "trades": newest_first[::-1],
            "fromStart": bool(last.get("end") and not last.get("locked")),
            "locked": bool(last.get("locked")),
            "capped": bool(last.get("capped")),
            "plan": plan if plan is not None else "open",
            "preview": bool(last.get("preview")),
            "batches": batches,
        }

    def resolve(self, text):
        """A mint as it is, or the coin a search for `text` finds. Copycats share tickers, so an exact ticker match
        comes first, then a pump.fun coin, then the biggest market cap (the first result wins a tie)."""
        if is_mint(text):
            return text
        results = self.search(text).get("results") or []
        t = (text[1:] if text.startswith("$") else text).lower()
        exact = [c for c in results if string(c.get("symbol") or "").lower() == t]
        pool = exact or results
        pump = [c for c in pool if c.get("launchpad") == "pump.fun"]
        hit = max(pump or pool, key=lambda c: c.get("mcap") if c.get("mcap") is not None else 0, default=None)
        if not hit:
            raise PumvoxError('No coin matches "%s".' % text, 404, "NOT_FOUND")
        return hit["mint"]
