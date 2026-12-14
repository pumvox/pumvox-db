// The cast engine against the reference answers in spec/cast-vectors.json (the engine the site runs).
import { test } from "node:test";
import assert from "node:assert/strict";
import fs from "node:fs";
import { castOf, rolesOf } from "../dist/index.js";

const vectors = JSON.parse(fs.readFileSync(new URL("../../../spec/cast-vectors.json", import.meta.url), "utf8"));

function same(got, want, path = "cast") {
  if (want === null || typeof want !== "object") {
    if (typeof want === "number" && typeof got === "number") {
      const tol = 1e-9 * Math.max(1, Math.abs(want));
      assert.ok(Math.abs(got - want) <= tol, `${path}: ${got} != ${want}`);
    } else assert.equal(got, want, path);
    return;
  }
  assert.equal(Array.isArray(got), Array.isArray(want), `${path}: array mismatch`);
  const keys = new Set([...Object.keys(want), ...Object.keys(got ?? {})]);
  for (const k of keys) same(got?.[k], want[k], `${path}.${k}`);
}

for (const c of vectors.cases) {
  test(`cast vector: ${c.name}`, () => {
    const cast = castOf(c.trades, c.options);
    same(cast, c.cast);
    assert.deepEqual(Object.fromEntries(rolesOf(cast)), c.roles);
  });
}
