//! A small client for the Pumvox API. Every call is a public read: no account, no key. A Pumvox key ("vx_...", made on
//! Your seat by signing one message with a wallet) only matters for the reel, where it opens the Director's cut for a
//! wallet that holds enough $VOX. Nothing here signs or sends a transaction.
use crate::format::{number, number_of};
use crate::types::{Board, Coin, CoinList, Cursor, DevHolding, Film, Holders, License, Quote, ReelBatch, SearchResults, Side, SolUsd, Trade};
use serde::de::DeserializeOwned;
use serde_json::{Map, Value};
use std::fmt;
use std::io::Read;
use std::time::Duration;

pub const DEFAULT_BASE: &str = "https://pumvox.fun";

/// A Solana address as the API reads one: 32 to 44 base58 characters.
pub fn is_mint(v: &str) -> bool {
    (32..=44).contains(&v.len()) && v.bytes().all(|b| matches!(b, b'1'..=b'9' | b'A'..=b'H' | b'J'..=b'N' | b'P'..=b'Z' | b'a'..=b'k' | b'm'..=b'z'))
}

/// What went wrong, in the API's own sentence. `status` is 0 when Pumvox did not answer at all; `code` is the API's
/// code (NOT_FOUND, RATE_LIMITED, ...) when it sent one.
#[derive(Debug, Clone, PartialEq)]
pub struct Error {
    pub message: String,
    pub status: u16,
    pub code: Option<String>,
}

impl Error {
    pub fn new(message: impl Into<String>, status: u16, code: Option<&str>) -> Self {
        Error { message: message.into(), status, code: code.map(Into::into) }
    }
}

impl fmt::Display for Error {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        f.write_str(&self.message)
    }
}

impl std::error::Error for Error {}

fn env(name: &str) -> Option<String> {
    std::env::var(name).ok().filter(|v| !v.is_empty())
}

#[derive(Clone)]
pub struct Client {
    /// API host; defaults to PUMVOX_API or https://pumvox.fun.
    pub base: String,
    /// A Pumvox key for the Director's cut; defaults to PUMVOX_KEY.
    pub key: Option<String>,
    agent: ureq::Agent,
}

// the key stays out of logs
impl fmt::Debug for Client {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        f.debug_struct("Client").field("base", &self.base).field("key", &self.key.as_ref().map(|_| "vx_...")).finish()
    }
}

impl Default for Client {
    fn default() -> Self {
        Client::new()
    }
}

impl Client {
    /// The host from PUMVOX_API (else https://pumvox.fun), the key from PUMVOX_KEY, 20 seconds a request.
    pub fn new() -> Self {
        Client::with(None, None, None)
    }

    /// Any of the three left as None falls back to the same defaults as `new`.
    pub fn with(base: Option<&str>, key: Option<&str>, timeout: Option<Duration>) -> Self {
        let base = base.map(String::from).or_else(|| env("PUMVOX_API")).unwrap_or_else(|| DEFAULT_BASE.into());
        let key = key.map(String::from).or_else(|| env("PUMVOX_KEY"));
        let agent = ureq::AgentBuilder::new().timeout(timeout.unwrap_or(Duration::from_millis(20_000))).build();
        Client { base: base.trim_end_matches('/').to_string(), key, agent }
    }

    /// GET /api/<route>?action=...; retries twice on 429, 5xx and network errors with a short wait.
    pub fn get<T: DeserializeOwned>(&self, route: &str, action: &str, params: &[(&str, String)]) -> Result<T, Error> {
        let url = format!("{}/api/{}?{}", self.base, route, query(action, params));
        let mut attempt = 0;
        loop {
            let mut req = self.agent.get(&url);
            for (k, v) in headers(self.key.as_deref()) {
                req = req.set(k, &v);
            }
            let step = match req.call() {
                Ok(res) | Err(ureq::Error::Status(_, res)) => {
                    let (status, wait) = (res.status(), res.header("retry-after").map(String::from));
                    let mut text = String::new();
                    let text = res.into_reader().take(64 << 20).read_to_string(&mut text).ok().map(|_| text);
                    verdict(status, text.as_deref(), wait.as_deref(), attempt)
                }
                Err(ureq::Error::Transport(_)) if attempt < 2 => Step::Retry(Duration::from_millis(800 * (attempt as u64 + 1))),
                Err(ureq::Error::Transport(t)) => Step::Fail(Error::new(format!("Pumvox did not answer ({}).", why(&t)), 0, Some("NETWORK"))),
            };
            match step {
                Step::Done(status, body) => {
                    return serde_json::from_value(body).map_err(|e| Error::new(format!("Pumvox answered in a shape this client does not read ({e})."), status, Some("SHAPE")))
                }
                Step::Retry(wait) => std::thread::sleep(wait),
                Step::Fail(e) => return Err(e),
            }
            attempt += 1;
        }
    }

    /// The four screens: now showing, premieres, opening soon, box office.
    pub fn board(&self) -> Result<Board, Error> {
        self.get("films", "board", &[])
    }

    /// One coin in full, with its vital signs.
    pub fn coin(&self, mint: &str) -> Result<Coin, Error> {
        self.get("films", "coin", &[("mint", mint.into())])
    }

    /// The largest holders, each with the wallet that first funded it.
    pub fn holders(&self, mint: &str) -> Result<Holders, Error> {
        self.get("films", "holders", &[("mint", mint.into())])
    }

    /// What the coin's creator wallet holds of it right now, read on chain.
    pub fn dev(&self, mint: &str) -> Result<DevHolding, Error> {
        self.get("films", "dev", &[("mint", mint.into())])
    }

    /// Coins by name, ticker or address.
    pub fn search(&self, q: &str) -> Result<SearchResults, Error> {
        self.get("films", "search", &[("q", q.into())])
    }

    /// Up to 60 coins at once.
    pub fn many(&self, mints: &[&str]) -> Result<CoinList, Error> {
        self.get("films", "many", &[("mints", mints.join(","))])
    }

    /// SOL in USD.
    pub fn sol(&self) -> Result<SolUsd, Error> {
        self.get("films", "sol", &[])
    }

    /// A wallet's SOL and tokens.
    pub fn holdings(&self, wallet: &str) -> Result<Map<String, Value>, Error> {
        self.get("films", "holdings", &[("wallet", wallet.into())])
    }

    /// A quote for a buy (`amount` SOL in) or a sell (`amount` tokens in). Nothing is signed.
    pub fn quote(&self, mint: &str, side: Side, amount: f64) -> Result<Quote, Error> {
        self.get("films", "quote", &quote_params(mint, side, amount))
    }

    /// The contract, the plans and, with a key, who you are signed in as and what you hold.
    pub fn license(&self) -> Result<License, Error> {
        self.get("license", "check", &[])
    }

    /// One batch of the reel, newest first. `count` is how many trades you already have, so the plan's cap holds.
    pub fn reel(&self, mint: &str, cursor: Option<&Cursor>, pages: u32, count: usize) -> Result<ReelBatch, Error> {
        let mut params = vec![("mint", mint.to_string()), ("pages", pages.to_string()), ("count", count.to_string())];
        if let Some(c) = cursor {
            params.push(("offset", c.offset.clone()));
            params.push(("offsetTs", c.offset_ts.clone()));
        }
        self.get("films", "reel", &params)
    }

    /// The whole film your plan allows, oldest first: batches are read back (`pages` feed pages each, the site uses 12)
    /// until the coin's first trade, the Open plan's 24 hours, the plan's cap or `max_trades`. `on_batch` sees each
    /// batch as it lands with the running total (the site spools the reel the same way).
    pub fn film(&self, mint: &str, pages: u32, max_trades: Option<usize>, on_batch: impl FnMut(&ReelBatch, usize)) -> Result<Film, Error> {
        spool(mint, max_trades, |cursor, count| self.reel(mint, cursor, pages, count), on_batch)
    }

    /// A mint, or the coin a search for `text` means: an exact ticker match first (copycats share tickers), then a
    /// pump.fun coin, then the biggest market cap. Pass the mint when it matters which coin you get.
    pub fn resolve(&self, text: &str) -> Result<String, Error> {
        if is_mint(text) {
            return Ok(text.to_string());
        }
        let results = self.search(text)?.results;
        pick(&results, text).map(|c| c.mint.clone()).ok_or_else(|| Error::new(format!("No coin matches \"{text}\"."), 404, Some("NOT_FOUND")))
    }
}

// Exact tickers first, then pump.fun coins, then the biggest market cap; the stable sort keeps the API's order on a tie.
fn pick<'a>(results: &'a [Coin], text: &str) -> Option<&'a Coin> {
    let t = text.strip_prefix('$').unwrap_or(text).to_lowercase();
    let exact: Vec<&Coin> = results.iter().filter(|c| c.symbol.to_lowercase() == t).collect();
    let pool = if exact.is_empty() { results.iter().collect() } else { exact };
    let pump: Vec<&Coin> = pool.iter().copied().filter(|c| c.launchpad.as_deref() == Some("pump.fun")).collect();
    let mut list = if pump.is_empty() { pool } else { pump };
    list.sort_by(|a, b| b.mcap.unwrap_or(0.0).total_cmp(&a.mcap.unwrap_or(0.0)));
    list.first().copied()
}

// Joins batches newest first until the feed says stop, then turns the reel around.
fn spool(
    mint: &str,
    max_trades: Option<usize>,
    mut next: impl FnMut(Option<&Cursor>, usize) -> Result<ReelBatch, Error>,
    mut on_batch: impl FnMut(&ReelBatch, usize),
) -> Result<Film, Error> {
    let mut newest_first: Vec<Trade> = Vec::new();
    let (mut cursor, mut batches): (Option<Cursor>, usize) = (None, 0);
    let last = loop {
        let mut b = next(cursor.as_ref(), newest_first.len())?;
        batches += 1;
        on_batch(&b, newest_first.len() + b.trades.len());
        newest_first.append(&mut b.trades);
        if b.next.is_none() || b.locked || b.end || b.capped || max_trades.is_some_and(|m| newest_first.len() >= m) {
            break b;
        }
        cursor = b.next.take();
    };
    if let Some(m) = max_trades {
        newest_first.truncate(m);
    }
    newest_first.reverse();
    Ok(Film {
        mint: mint.to_string(),
        trades: newest_first,
        from_start: last.end && !last.locked,
        locked: last.locked,
        capped: last.capped,
        plan: last.plan,
        preview: last.preview,
        batches,
    })
}

fn quote_params(mint: &str, side: Side, amount: f64) -> Vec<(&'static str, String)> {
    let size = if side == Side::Buy { "sol" } else { "amount" };
    vec![("mint", mint.to_string()), ("side", side.as_str().to_string()), (size, number(amount))]
}

fn headers(key: Option<&str>) -> Vec<(&'static str, String)> {
    let mut h = vec![("accept", "application/json".to_string())];
    if let Some(k) = key.filter(|k| !k.is_empty()) {
        h.push(("authorization", format!("Bearer {k}")));
    }
    h
}

// The query string the way URLSearchParams writes it: action first, empty values left out, spaces as plus signs.
fn query(action: &str, params: &[(&str, String)]) -> String {
    let mut pairs: Vec<(&str, &str)> = vec![("action", action)];
    for (k, v) in params.iter().filter(|(_, v)| !v.is_empty()) {
        match pairs.iter_mut().find(|pair| pair.0 == *k) {
            Some(pair) => pair.1 = v.as_str(),
            None => pairs.push((*k, v.as_str())),
        }
    }
    pairs.iter().map(|(k, v)| format!("{}={}", form(k), form(v))).collect::<Vec<_>>().join("&")
}

fn form(s: &str) -> String {
    let mut out = String::new();
    for b in s.bytes() {
        match b {
            b'*' | b'-' | b'.' | b'_' | b'0'..=b'9' | b'A'..=b'Z' | b'a'..=b'z' => out.push(b as char),
            b' ' => out.push('+'),
            _ => out.push_str(&format!("%{b:02X}")),
        }
    }
    out
}

enum Step {
    Done(u16, Value),
    Retry(Duration),
    Fail(Error),
}

// What to do with one answer: hand it back, wait and ask again, or fail with the API's own sentence.
fn verdict(status: u16, text: Option<&str>, retry_after: Option<&str>, attempt: u32) -> Step {
    let body: Option<Value> = text.and_then(|t| serde_json::from_str(t).ok());
    if (200..300).contains(&status) {
        if let Some(b) = body.as_ref().filter(|b| truthy(b)) {
            return Step::Done(status, b.clone());
        }
    }
    if (status == 429 || status >= 500) && attempt < 2 {
        return Step::Retry(wait_after(retry_after, attempt));
    }
    let field = |k: &str| body.as_ref().and_then(|b| b.get(k)).filter(|v| !v.is_null());
    let message = field("error").and_then(Value::as_str).filter(|s| !s.is_empty()).map(String::from).unwrap_or_else(|| format!("Pumvox answered {status}."));
    let code = field("code").map(|v| v.as_str().map(String::from).unwrap_or_else(|| v.to_string()));
    Step::Fail(Error { message, status, code })
}

fn truthy(v: &Value) -> bool {
    match v {
        Value::Null => false,
        Value::Bool(b) => *b,
        Value::Number(n) => n.as_f64().is_some_and(|x| x != 0.0),
        Value::String(s) => !s.is_empty(),
        _ => true,
    }
}

// Retry-After in seconds when the API sends one, else 1.5 s, then 3 s. Like setTimeout, anything under 1 ms or over
// 2^31 - 1 ms runs after 1 ms.
fn wait_after(retry_after: Option<&str>, attempt: u32) -> Duration {
    let ms = retry_after.map_or(0.0, number_of) * 1000.0;
    let ms = if ms == 0.0 || ms.is_nan() { 1500.0 * f64::from(attempt + 1) } else { ms };
    Duration::from_secs_f64(if (1.0..=2_147_483_647.0).contains(&ms) { ms } else { 1.0 } / 1000.0)
}

// The transport error without the URL, which can carry a private host.
fn why(t: &ureq::Transport) -> String {
    let mut s = t.kind().to_string();
    if let Some(m) = t.message() {
        s = format!("{s}: {m}");
    }
    if let Some(src) = std::error::Error::source(t) {
        s = format!("{s}: {src}");
    }
    s
}

#[cfg(test)]
mod tests {
    use super::*;

    const MINT: &str = "So11111111111111111111111111111111111111112";

    #[test]
    fn builds_action_urls_and_sends_the_key_as_a_bearer_token() {
        let px = Client::with(Some("https://example.test/"), Some("vx_abc"), None);
        assert_eq!(px.base, "https://example.test");
        assert_eq!(query("search", &[("q", "pump cat".into())]), "action=search&q=pump+cat");
        assert_eq!(headers(px.key.as_deref())[1], ("authorization", "Bearer vx_abc".to_string()));
        assert_eq!(headers(Some("")).len(), 1);
        assert_eq!(query("reel", &[("mint", MINT.into()), ("pages", "8".into()), ("count", "1".into()), ("offset", "1000001".into()), ("offsetTs", "2026-12-13T00:00:02Z".into())]), format!("action=reel&mint={MINT}&pages=8&count=1&offset=1000001&offsetTs=2026-12-13T00%3A00%3A02Z"));
        assert_eq!(query("search", &[("q", String::new())]), "action=search");
    }

    #[test]
    fn a_quote_sends_sol_for_a_buy_and_amount_for_a_sell() {
        assert!(query("quote", &quote_params(MINT, Side::Buy, 0.5)).ends_with("side=buy&sol=0.5"));
        assert!(query("quote", &quote_params(MINT, Side::Sell, 1000.0)).ends_with("side=sell&amount=1000"));
    }

    #[test]
    fn retries_a_429_and_then_answers() {
        let busy = r#"{"error":"Slow down","code":"RATE_LIMITED"}"#;
        assert!(matches!(verdict(429, Some(busy), Some("0.01"), 0), Step::Retry(d) if d == Duration::from_millis(10)));
        assert!(matches!(verdict(503, None, None, 1), Step::Retry(d) if d == Duration::from_millis(3000)));
        assert!(matches!(verdict(200, Some(r#"{"usd":140}"#), None, 1), Step::Done(200, v) if v["usd"] == 140));
        match verdict(429, Some(busy), None, 2) {
            Step::Fail(e) => assert_eq!((e.message.as_str(), e.status, e.code.as_deref()), ("Slow down", 429, Some("RATE_LIMITED"))),
            _ => panic!("a third 429 should fail"),
        }
    }

    #[test]
    fn a_4xx_becomes_an_error_with_the_apis_sentence_and_code() {
        match verdict(400, Some(r#"{"error":"That is not a Solana token address.","code":"INVALID_INPUT"}"#), None, 0) {
            Step::Fail(e) => {
                assert_eq!(e.status, 400);
                assert_eq!(e.code.as_deref(), Some("INVALID_INPUT"));
                assert_eq!(e.to_string(), "That is not a Solana token address.");
            }
            _ => panic!("a 400 should fail"),
        }
        assert!(matches!(verdict(200, Some("null"), None, 0), Step::Fail(e) if e.message == "Pumvox answered 200."));
        assert!(matches!(verdict(502, Some("<html>"), None, 2), Step::Fail(e) if e.message == "Pumvox answered 502." && e.code.is_none()));
    }

    #[test]
    fn film_pages_back_until_the_first_trade_and_returns_trades_oldest_first() {
        let trade = |t: i64, buy: bool, w: &str| Trade { t, buy, usd: 1.0, px: Some(1.0), amt: 1.0, w: w.into(), ..Default::default() };
        let mut batches = vec![
            ReelBatch { trades: vec![trade(3, true, "a")], next: Some(Cursor { offset: "1000001".into(), offset_ts: "2026-12-13T00:00:02Z".into() }), plan: "director".into(), preview: true, ..Default::default() },
            ReelBatch { trades: vec![trade(2, false, "b"), trade(1, true, "b")], end: true, plan: "director".into(), preview: true, ..Default::default() },
        ]
        .into_iter();
        let (mut asked, mut seen) = (vec![], vec![]);
        let f = spool(
            MINT,
            None,
            |cursor, count| {
                asked.push((cursor.map(|c| c.offset.clone()), count));
                Ok(batches.next().unwrap())
            },
            |_, total| seen.push(total),
        )
        .unwrap();
        assert_eq!(f.trades.iter().map(|x| x.t).collect::<Vec<_>>(), vec![1, 2, 3]);
        assert!(f.from_start);
        assert_eq!(f.batches, 2);
        assert_eq!((f.plan.as_str(), f.preview), ("director", true));
        assert_eq!(asked, vec![(None, 0), (Some("1000001".to_string()), 1)]);
        assert_eq!(seen, vec![1, 3]);
    }

    #[test]
    fn resolve_prefers_the_exact_ticker_then_pump_fun_then_the_biggest_cap() {
        let coin = |mint: &str, symbol: &str, pad: Option<&str>, mcap: Option<f64>| Coin { mint: mint.into(), symbol: symbol.into(), launchpad: pad.map(Into::into), mcap, ..Default::default() };
        let results = vec![
            coin("copy", "CATX", Some("pump.fun"), Some(9e6)),
            coin("small", "CAT", Some("pump.fun"), Some(1e4)),
            coin("other", "CAT", Some("bonk"), Some(5e6)),
            coin("big", "cat", Some("pump.fun"), Some(2e5)),
            coin("tie", "CAT", Some("pump.fun"), Some(2e5)),
        ];
        assert_eq!(pick(&results, "$cat").map(|c| c.mint.as_str()), Some("big"));
        assert_eq!(pick(&results, "kitty").map(|c| c.mint.as_str()), Some("copy"));
        assert_eq!(pick(&[coin("x", "X", None, None), coin("y", "X", None, Some(1.0))], "x").map(|c| c.mint.as_str()), Some("y"));
        assert!(pick(&[], "cat").is_none());
        assert!(is_mint(MINT));
        assert!(!is_mint("So11111111111111111111111111111111111111110"));
    }
}
