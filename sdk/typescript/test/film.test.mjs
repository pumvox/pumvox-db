import { test } from "node:test";
import assert from "node:assert/strict";
import { frameOf, castOf, rolesOf } from "../dist/index.js";

const trades = [
  { t: 0, buy: true, usd: 10, px: 0.001, amt: 10000, w: "dev", mev: false },
  { t: 10, buy: true, usd: 50, px: 0.004, amt: 12500, w: "whale", mev: false },
  { t: 20, buy: false, usd: 40, px: 0.01, amt: 4000, w: "dev", mev: false },
  { t: 30, buy: false, usd: 5, px: 0.002, amt: 2500, w: "x", mev: false },
];

test("draws height lines of width cells with the price axis", () => {
  const lines = frameOf(trades, { width: 20, height: 6, color: false });
  assert.equal(lines.length, 6);
  assert.match(lines[0], /\$0\.010 │/);
  for (const l of lines) assert.equal(l.split("│")[1].length, 20);
});

test("a frame stops at upTo and marks each role once", () => {
  const cast = castOf(trades, { dev: "dev" });
  const early = frameOf(trades, { width: 20, height: 6, color: false, upTo: 5 }).join("\n");
  assert.equal((early.match(/[■█▪·DW]/g) || []).length, 1);
  const all = frameOf(trades, { width: 20, height: 6, color: false, roles: rolesOf(cast) }).join("\n");
  assert.equal((all.match(/D/g) || []).length, 1);
});

test("colour codes appear only when asked", () => {
  assert.match(frameOf(trades, { width: 10, height: 4 }).join(""), /\x1b\[38;2;63;155;255m/);
  assert.doesNotMatch(frameOf(trades, { width: 10, height: 4, color: false }).join(""), /\x1b\[/);
});

test("a fractional size draws whole cells", () => {
  const lines = frameOf(trades, { width: 7.5, height: 3.9, color: false });
  assert.equal(lines.length, 3);
  assert.equal(lines[0].split("│")[1].length, 7);
});
