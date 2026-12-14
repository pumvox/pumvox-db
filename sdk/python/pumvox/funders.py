# Who funded the top holders: Pumvox reads the largest holders of a coin with the wallet that first sent each one SOL,
# leaves out the curve and pool accounts, takes the top 50 and groups holders that share a funder into clusters.


def people_of(holders, limit=50):
    """The holders a person could be behind: the top `limit` once the curve, pool and program accounts are left out."""
    return [h for h in holders if not h.get("pool")][: int(limit)]


def _share(holders):
    # added in order like Array.prototype.reduce; sum() compensates rounding on newer Pythons and would drift
    t = 0
    for h in holders:
        t = t + (h.get("pct") or 0)
    return t


def clusters_of(holders, limit=50):
    """Holders that share a funder, biggest share first. A shared funder can be one person or an exchange paying out a
    crowd."""
    by = {}
    for h in people_of(holders, limit):
        if h.get("funder"):
            by.setdefault(h["funder"], []).append(h)
    groups = sorted(((f, hs) for f, hs in by.items() if len(hs) > 1), key=lambda g: _share(g[1]), reverse=True)
    return [{"funder": f, "n": i + 1, "holders": hs, "size": len(hs), "pct": _share(hs)} for i, (f, hs) in enumerate(groups)]
