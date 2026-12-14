from pumvox import clusters_of, people_of


def h(address, pct, funder, pool=False):
    return {"address": address, "amount": pct * 1e7, "pct": pct, "sol": None, "tags": [], "categories": [],
            "funder": funder, "fundedAt": None, "pool": pool}


def test_pool_accounts_are_left_out_and_clusters_need_two_holders():
    holders = [h("curve", 30, None, True), h("a", 5, "F1"), h("b", 4, "F1"), h("c", 3, "F2"), h("d", 2, "F3"),
               h("e", 2, "F3"), h("f", 1, "F3")]
    assert len(people_of(holders)) == 6
    assert [(c["funder"], c["size"], round(c["pct"] * 100) / 100, c["n"]) for c in clusters_of(holders)] == [
        ("F1", 2, 9, 1), ("F3", 3, 5, 2)]


def test_only_the_top_50_people_count():
    holders = [h("w%d" % i, 1, "LATE" if i >= 49 else None) for i in range(60)]
    assert clusters_of(holders) == []
