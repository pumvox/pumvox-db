# pumvox: the cinema in a terminal. Every command reads the public API; nothing signs or sends anything.
import os
import re
import sys
import threading
import time

from ._js import finite, fixed, grouped, head, js_round, number, pad_end, pad_start, string, stringify, units
from .cast import cast_of, result_of, roles_of, wallets_of
from .client import Pumvox, PumvoxError
from .film import COLORS, frame_of
from .format import clock, count, pct, plural, short, signed, usd
from .funders import clusters_of, people_of

HELP = """pumvox, a 3D cinema for pumpfun coins, in your terminal

  pumvox board                       the four screens: now showing, premieres, opening soon, box office
  pumvox coin <mint|ticker>          the coin's vital signs
  pumvox film <mint|ticker>          replay its real trades (--static, --seconds 8, --width 72, --height 16)
  pumvox cast <mint|ticker>          the cast, worked out from the trades
  pumvox funders <mint|ticker>       the top holders, who funded them and the clusters they form
  pumvox quote <mint> buy <sol>      a quote for a buy (or: sell <tokens>); nothing is signed
  pumvox search <text>               coins by name, ticker or address
  pumvox license                     the plans, the $VOX contract and, with a key, your plan

  --api <url>   another host (or PUMVOX_API)      --key <vx_...>   a Pumvox key (or PUMVOX_KEY)
  --json        the raw answer                    --no-color       plain text (--color forces colours)"""

_VALUED = ("api", "key", "seconds", "width", "height")
_ANSI = re.compile(r"\x1b\[[0-9;]*m")


def _tty(stream):
    try:
        return bool(stream and stream.isatty())
    except (AttributeError, ValueError):
        return False


def _columns():
    try:
        return os.get_terminal_size(sys.stdout.fileno()).columns if _tty(sys.stdout) else 0
    except (AttributeError, OSError, ValueError):
        return 0


def _parse(argv):
    flags, args = {}, []
    i = 0
    while i < len(argv):
        a = argv[i]
        if a.startswith("--"):
            k = a[2:]
            v = argv[i + 1] if i + 1 < len(argv) else None
            if v is not None and not v.startswith("--") and k in _VALUED:
                flags[k] = v
                i += 1
            else:
                flags[k] = True
        else:
            args.append(a)
        i += 1
    return flags, args


def pad(s, n):
    s = string(s)
    return head(s, n - 1) + "…" if units(s) > n else pad_end(s, n)


def padc(s, n):
    return s + " " * max(0, n - units(_ANSI.sub("", s)))


def _together(first, second):
    # Promise.all for two calls: `second` runs on a thread while `first` runs here, where it may draw progress
    box = {}

    def run():
        try:
            box["value"] = second()
        except BaseException as e:
            box["error"] = e

    thread = threading.Thread(target=run, daemon=True)
    thread.start()
    value = first()
    thread.join()
    if "error" in box:
        raise box["error"]
    return value, box["value"]


def _quiet(call, *args):
    try:
        return call(*args)
    except Exception:
        return None


def _plan_line(f):
    if f.get("fromStart"):
        return "from the first trade"
    if f.get("locked"):
        return "the last 24 hours (the Director's cut goes back to the first trade)"
    if f.get("capped"):
        return "the newest %s trades" % ("30,000" if f.get("plan") == "director" else "6,000")
    return "as far back as the feed goes"


class _Cli:
    def __init__(self, flags, args):
        self.flags, self.args = flags, args
        self.color = "color" in flags or (
            "no-color" not in flags and not os.environ.get("NO_COLOR") and _tty(sys.stdout))
        api, key = flags.get("api"), flags.get("key")
        # a flag given without a value is True here; the client gets nothing for it
        self.px = Pumvox(base=api if isinstance(api, str) else None, key=key if isinstance(key, str) else None)
        self.json = "json" in flags

    def paint(self, rgb, s):
        s = string(s)
        return "\x1b[38;2;%d;%d;%dm%s\x1b[0m" % (rgb[0], rgb[1], rgb[2], s) if self.color else s

    def dim(self, s):
        return self.paint(COLORS["dim"], s)

    def lime(self, s):
        return self.paint(COLORS["lime"], s)

    def out(self, v):
        print(stringify(v))

    def num(self, k, d):
        v = number(self.flags.get(k))
        return v if finite(v) and v > 0 else d

    def vitals(self, c, dev):
        a = c.get("audit") or {}
        curve = c.get("curve")
        if c.get("bonded"):
            life = "bonded" + (" " + clock(c["bondedAt"]) if c.get("bondedAt") else "")
        else:
            life = "curve %s%%" % string(curve["progress"]) if curve else "—"
        dev_pct = dev.get("pct") if dev else None

        def share(v, digits):
            return fixed(v, digits) + "%" if v is not None else "—"

        def authority(off):
            return "—" if off is None else "off" if off else "ON"

        return [
            ("Market cap", usd(c.get("mcap"))), ("Volume 24h", usd((c.get("volume") or {}).get("h24"))),
            ("Liquidity", usd(c.get("liquidity"))), ("Holders", count(c.get("holders"))),
            ("Curve", life), ("Top 10", share(a.get("top10"), 1)), ("Dev holds", share(dev_pct, 2)),
            ("Mint authority", authority(a.get("mintOff"))), ("Freeze authority", authority(a.get("freezeOff"))),
            ("Bots hold", share(a.get("botPct"), 1)), ("Bundles hold", share(a.get("bundled"), 1)),
            ("Change 24h", pct((c.get("change") or {}).get("h24"))),
        ]

    def spool(self, mint):
        def show(_batch, total):
            if _tty(sys.stderr):
                sys.stderr.write("\r" + self.dim("spooling %s trades…" % count(total)))
                sys.stderr.flush()

        try:
            return self.px.film(mint, on_batch=show)
        finally:
            if _tty(sys.stderr):
                sys.stderr.write("\r\x1b[K")
                sys.stderr.flush()

    def run(self):
        cmd, rest = (self.args[0], self.args[1:]) if self.args else (None, [])
        if not cmd or cmd == "help" or "help" in self.flags:
            print(HELP)
            return
        px, dim, lime = self.px, self.dim, self.lime

        if cmd == "board":
            b = px.board()
            if self.json:
                return self.out(b)
            screens = [("NOW SHOWING", "now"), ("PREMIERES", "premieres"), ("OPENING SOON", "soon"),
                       ("BOX OFFICE", "boxoffice")]
            for title, key in screens:
                print(lime(title))
                for c in ((b.get("lists") or {}).get(key) or [])[:6]:
                    curve = c.get("curve")
                    life = "bonded" if c.get("bonded") else "curve %s%%" % string(curve["progress"]) if curve else ""
                    print("  %s %s  %s  %s  %s" % (pad(c.get("symbol"), 12), pad_start(usd(c.get("mcap")), 9),
                                                   pad_start(pct((c.get("change") or {}).get("h24")), 9), dim(life),
                                                   dim(c.get("mint"))))
                print()
            return

        if cmd == "search":
            r = px.search(" ".join(rest))
            if self.json:
                return self.out(r)
            for c in (r.get("results") or [])[:12]:
                print("%s %s %s  %s  %s" % (pad(c.get("symbol"), 12), pad(c.get("name"), 24),
                                            pad_start(usd(c.get("mcap")), 9), dim(c.get("launchpad") or ""),
                                            dim(c.get("mint"))))
            return

        if cmd == "license":
            lic = px.license()
            if self.json:
                return self.out(lic)
            ticker, plans, caller = string(lic.get("ticker")), lic["plans"], lic["caller"]
            contract = lic.get("contract")
            print("$%s contract   %s" % (ticker, string(contract) if contract is not None
                                        else dim("posted at launch, on X and in the site footer")))
            print("Open plan        the last %s hours of any coin, up to %s trades"
                  % (string(plans["open"].get("hours")), count(plans["open"].get("trades"))))
            print("Director's cut   every film back to its first trade, up to %s trades, for %s $%s"
                  % (count(plans["director"].get("trades")), count(lic.get("directorMin")), ticker))
            if caller.get("preview"):
                plan = "the Director's cut, open to everyone as a preview until the contract is set"
            else:
                plan = "the Director's cut" if caller.get("plan") == "director" else "the Open plan"
            wallet = " (%s, holds %s)" % (short(caller["wallet"]), count(caller.get("held"))) if caller.get("wallet") else ""
            print("You              %s%s" % (plan, wallet))
            return

        if not rest or not rest[0]:
            raise PumvoxError("Say which coin: pumvox %s <mint or ticker>." % cmd, 400)
        mint = px.resolve(rest[0])

        if cmd == "coin":
            c, dev = _together(lambda: px.coin(mint), lambda: _quiet(px.dev, mint))
            if self.json:
                return self.out({"coin": c, "dev": dev})
            print("%s %s  %s" % (lime(c.get("symbol")), string(c.get("name")), dim(c.get("mint"))))
            made = clock(c["createdAt"]) if c.get("createdAt") else "—"
            on = " on " + string(c["launchpad"]) if c.get("launchpad") else ""
            print("%s a token  %s" % (usd(c.get("price")), dim("made %s%s" % (made, on))))
            for k, v in self.vitals(c, dev):
                print("  %s %s" % (pad(k, 17), v))
            return

        if cmd == "quote":
            side = "sell" if len(rest) > 1 and rest[1] == "sell" else "buy"
            amount = number(rest[2] if len(rest) > 2 else None)
            if not amount > 0:
                raise PumvoxError("Say how much: pumvox quote <mint> buy <sol> or sell <tokens>.", 400)
            q = px.quote(mint, side, amount)
            if self.json:
                return self.out(q)
            o = q["out"]
            what = "%s SOL buys" % string(amount) if side == "buy" else "%s tokens sell for" % count(amount)
            got = lime("%s %s" % (grouped(o["amount"], 6), string(o.get("token"))))
            print("%s %s (%s)" % (what, got, usd(o.get("usd"))))
            impact = q.get("priceImpactPct")
            routes = ", ".join("" if x is None else string(x) for x in q.get("routes") or [])
            print("  price impact %s   route %s" % (string(impact) + "%" if impact is not None else "—", routes or "—"))
            print(dim("  a quote only: nothing is signed or sent"))
            return

        if cmd == "funders":
            h = px.holders(mint)
            holders = h.get("holders") or []
            if self.json:
                return self.out(dict(h, clusters=clusters_of(holders)))
            people, clusters = people_of(holders), clusters_of(holders)
            tag = {x.get("address"): c["n"] for c in clusters for x in c["holders"]}
            print(lime("%s, the curve and pool accounts left out" % plural(len(people), "holder")))
            for x in people[:25]:
                share = fixed(x["pct"], 2) + "%" if x.get("pct") is not None else "—"
                cluster = lime("cluster %d" % tag[x.get("address")]) if x.get("address") in tag else ""
                print("  %s %s  funded by %s %s" % (pad(short(x.get("address")), 11), pad_start(share, 7),
                                                    pad(short(x.get("funder")), 11), cluster))
            print()
            if not clusters:
                print("No two of these holders share a funder.")
            for c in clusters[:8]:
                print("%s  %s funded by %s hold %s%%" % (lime("cluster %d" % c["n"]), plural(c["size"], "holder"),
                                                         short(c["funder"]), fixed(c["pct"], 2)))
            print(dim("\nOne funder can be one person behind many wallets, or an exchange paying out a crowd. "
                      "Check before you judge."))
            return

        if cmd in ("cast", "film"):
            f, c = _together(lambda: self.spool(mint), lambda: px.coin(mint))
            price = c.get("price")
            cast = cast_of(f["trades"], dev=c.get("dev"), from_start=f["fromStart"])
            if self.json:
                return self.out({"coin": {"mint": c.get("mint"), "symbol": c.get("symbol"), "price": price},
                                 "film": dict(f, trades=len(f["trades"])), "cast": cast})
            if not cast:
                print("No trades in this film yet.")
                return
            print("%s  %s · %s · %s%s" % (lime(c.get("symbol")), plural(cast["trades"], "trade"),
                                          plural(cast["wallets"], "wallet"), _plan_line(f),
                                          dim(" (preview)") if f.get("preview") else ""))
            print(dim("%s → %s" % (clock(cast["from"]), clock(cast["to"]))))
            if cmd == "film":
                return self.play(f["trades"], roles_of(cast))
            rows = {r["w"]: r for r in wallets_of(f["trades"])}

            def res(w):
                r = rows.get(w)
                return signed(result_of(r, price)) if r else "—"

            def line(role, w, what, size, result):
                print("  %s %s %s %s  %s" % (padc(lime(pad(role, 15)), 15), pad(short(w), 11), pad(what, 34),
                                             pad_start(size, 9), pad_start(result, 9)))

            print(dim("  %s %s %s %s  %s" % (pad("role", 15), pad("wallet", 11), pad("what it did in this film", 34),
                                             pad_start("size", 9), pad_start("result", 9))))
            d = cast["dev"]
            if d:
                traded = d["buys"] or d["sells"]
                line("dev", d["w"],
                     "%s, %s" % (plural(d["buys"], "buy"), plural(d["sells"], "sell")) if traded
                     else "made the coin, no trade here",
                     usd(d["bought"] + d["sold"]), res(d["w"]) if traded else "—")
            for i, x in enumerate(cast["first"][:3]):
                role = ("first buyer" if f["fromStart"] else "earliest here") if i == 0 else ""
                line(role, x["w"], "bought at " + clock(x["t"])[11:], usd(x["usd"]), res(x["w"]))
            whale, top, bottom = cast["whale"], cast["top"], cast["bottom"]
            winner, loser, holder = cast["winner"], cast["loser"], cast["holder"]
            if whale:
                line("whale", whale["w"], "bought the most, " + plural(whale["buys"], "buy"), usd(whale["usd"]),
                     res(whale["w"]))
            if top:
                line("sold the top", top["w"], "sold within 10% of the high", usd(top["usd"]), res(top["w"]))
            if bottom:
                line("bought the dip", bottom["w"], "bought within 10% of the low", usd(bottom["usd"]), res(bottom["w"]))
            if winner:
                line("best exit", winner["w"], "paid %s, sold it all" % usd(winner["bought"]), usd(winner["sold"]),
                     signed(winner["pnl"]))
            if loser:
                line("worst exit", loser["w"], "paid %s, sold it all" % usd(loser["bought"]), usd(loser["sold"]),
                     signed(loser["pnl"]))
            if holder:
                line("never sold", holder["w"], "the biggest buy that never sold", usd(holder["usd"]), res(holder["w"]))
            bots = cast["bots"]
            print(dim("\n  %s from %s flagged as MEV. Results: sold, plus what is held at %s, minus what was paid."
                      % (plural(bots["trades"], "trade"), plural(bots["wallets"], "wallet"), usd(price))))
            return

        raise PumvoxError('Unknown command "%s". Run pumvox help.' % cmd, 400)

    def play(self, trades, roles):
        width = self.num("width", max(40, min(110, (_columns() or 84) - 14)))
        height = self.num("height", 16)
        opts = {"width": width, "height": height, "color": bool(self.color), "roles": roles}
        paint, lime = self.paint, self.lime
        legend = self.dim("  %s buys  %s sells  %s dev  %s whale  %s sold the top  %s bought the dip  %s best and "
                          "worst exit  %s never sold" % (paint(COLORS["buy"], "■"), paint(COLORS["sell"], "■"),
                                                         lime("D"), lime("W"), lime("T"), lime("B"), lime("+ -"),
                                                         lime("H")))
        if "static" in self.flags or not _tty(sys.stdout):
            print("\n".join(frame_of(trades, **opts)))
            print(legend)
            return
        t0, t1 = trades[0]["t"], trades[-1]["t"]
        frames = js_round(self.num("seconds", 8) * 20)
        for i in range(1, int(frames) + 1):
            lines = frame_of(trades, up_to=t0 + (t1 - t0) * i / frames, **opts)
            if i > 1:
                sys.stdout.write("\x1b[%dA" % max(1, int(height)))
            sys.stdout.write("\n".join(lines) + "\n")
            sys.stdout.flush()
            time.sleep(0.05)
        print(legend)


def main(argv=None):
    """The `pumvox` command. Returns the exit code."""
    for stream in (sys.stdout, sys.stderr):
        try:
            stream.reconfigure(encoding="utf-8")  # Node always writes UTF-8; a Windows pipe would not
        except (AttributeError, ValueError):
            pass
    flags, args = _parse(sys.argv[1:] if argv is None else list(argv))
    try:
        _Cli(flags, args).run()
        sys.stdout.flush()
        return 0
    except PumvoxError as e:
        print(e.message, file=sys.stderr)
        return 1
    except KeyboardInterrupt:
        return 130
    except BrokenPipeError:
        # the reader went away (pumvox board | head): stop quietly with 0, as the Node CLI does
        devnull = os.open(os.devnull, os.O_WRONLY)
        os.dup2(devnull, sys.stdout.fileno())
        return 0
    except Exception as e:
        print(str(e) or type(e).__name__, file=sys.stderr)
        return 1
