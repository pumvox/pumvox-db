// The client against a fake fetch: the URLs it builds, the key header, retries, errors and paging a whole film.
import { test } from "node:test";
import assert from "node:assert/strict";
import { Pumvox, PumvoxError } from "../dist/index.js";

const MINT = "So11111111111111111111111111111111111111112";
const reply = (status, body, headers = {}) => new Response(JSON.stringify(body), { status, headers: { "content-type": "application/json", ...headers } });

test("builds action URLs and sends the key as a bearer token", async () => {
  const seen = [];
  const px = new Pumvox({ base: "https://example.test/", key: "vx_abc", fetch: async (url, init) => { seen.push([url, init.headers]); return reply(200, { results: [] }); } });
  await px.search("pump cat");
  assert.equal(seen[0][0], "https://example.test/api/films?action=search&q=pump+cat");
  assert.equal(seen[0][1].authorization, "Bearer vx_abc");
});

test("a quote sends sol for a buy and amount for a sell", async () => {
  const urls = [];
  const px = new Pumvox({ base: "https://example.test", fetch: async (url) => { urls.push(url); return reply(200, {}); } });
  await px.quote(MINT, "buy", 0.5);
  await px.quote(MINT, "sell", 1000);
  assert.match(urls[0], /side=buy&sol=0\.5/);
  assert.match(urls[1], /side=sell&amount=1000/);
});

test("retries a 429 and then answers", async () => {
  let n = 0;
  const px = new Pumvox({ base: "https://example.test", fetch: async () => (++n < 2 ? reply(429, { error: "Slow down", code: "RATE_LIMITED" }, { "retry-after": "0.01" }) : reply(200, { usd: 140 })) });
  assert.deepEqual(await px.sol(), { usd: 140 });
  assert.equal(n, 2);
});

test("a 4xx becomes a PumvoxError with the API's sentence and code", async () => {
  const px = new Pumvox({ base: "https://example.test", fetch: async () => reply(400, { error: "That is not a Solana token address.", code: undefined }) });
  await assert.rejects(px.coin("nope"), (e) => e instanceof PumvoxError && e.status === 400 && /Solana token address/.test(e.message));
});

test("film pages back until the first trade and returns trades oldest first", async () => {
  const batches = [
    { trades: [{ t: 3, buy: true, usd: 1, px: 1, amt: 1, w: "a", mev: false }], next: { offset: "1000001", offsetTs: "2026-12-13T00:00:02Z" }, locked: false, end: false, capped: false, plan: "director", preview: true },
    { trades: [{ t: 2, buy: false, usd: 1, px: 1, amt: 1, w: "b", mev: false }, { t: 1, buy: true, usd: 1, px: 1, amt: 1, w: "b", mev: false }], next: null, locked: false, end: true, capped: false, plan: "director", preview: true },
  ];
  const urls = [];
  const px = new Pumvox({ base: "https://example.test", fetch: async (url) => { urls.push(url); return reply(200, batches[urls.length - 1]); } });
  const f = await px.film(MINT);
  assert.deepEqual(f.trades.map((x) => x.t), [1, 2, 3]);
  assert.equal(f.fromStart, true);
  assert.equal(f.batches, 2);
  assert.match(urls[1], /count=1&offset=1000001&offsetTs=2026-12-13T00%3A00%3A02Z/);
});

test("resolve prefers the exact ticker on pump.fun with the biggest cap", async () => {
  const results = [
    { mint: "Copy1111111111111111111111111111111111111111", symbol: "MAROX", launchpad: "pump.fun", mcap: 9e6 },
    { mint: "Copy2222222222222222222222222222222222222222", symbol: "MARO", launchpad: "pump.fun", mcap: 900 },
    { mint: "Real3333333333333333333333333333333333333333", symbol: "maro", launchpad: "pump.fun", mcap: 5500 },
    { mint: "Else4444444444444444444444444444444444444444", symbol: "MARO", launchpad: "other", mcap: 1e7 },
  ];
  const px = new Pumvox({ base: "https://example.test", fetch: async () => reply(200, { results }) });
  assert.equal(await px.resolve("$MARO"), "Real3333333333333333333333333333333333333333");
  assert.equal(await px.resolve(MINT), MINT);
});
