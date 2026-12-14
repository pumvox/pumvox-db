import { test } from "node:test";
import assert from "node:assert/strict";
import { clustersOf, peopleOf } from "../dist/index.js";

const h = (address, pct, funder, pool = false) => ({ address, amount: pct * 1e7, pct, sol: null, tags: [], categories: [], funder, fundedAt: null, pool });

test("pool accounts are left out and clusters need two holders", () => {
  const list = [h("curve", 30, null, true), h("a", 5, "F1"), h("b", 4, "F1"), h("c", 3, "F2"), h("d", 2, "F3"), h("e", 2, "F3"), h("f", 1, "F3")];
  assert.equal(peopleOf(list).length, 6);
  const c = clustersOf(list);
  assert.deepEqual(c.map((x) => [x.funder, x.size, Math.round(x.pct * 100) / 100, x.n]), [["F1", 2, 9, 1], ["F3", 3, 5, 2]]);
});

test("only the top 50 people count", () => {
  const list = Array.from({ length: 60 }, (_, i) => h(`w${i}`, 1, i >= 49 ? "LATE" : null));
  assert.equal(clustersOf(list).length, 0);
});
