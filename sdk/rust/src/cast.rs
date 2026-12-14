//! The cast of a film, worked out from its trades alone. This is the same engine the site runs; spec/cast-vectors.json
//! holds its reference answers and every SDK in this repository is tested against them.
//!
//! ```text
//!   dev          the wallet that created the coin, with what it bought and sold in this film
//!   first        the first five wallets to buy in this film (the opening scene only when the film reaches the coin's start)
//!   whale        the wallet that bought the most USD
//!   top          the wallet that sold the most USD at prices within 10% of the film's highest price
//!   bottom       the wallet that bought the most USD at prices within 10% of the lowest price after that high, when that
//!                low sits more than 10% under the high
//!   winner/loser the best and worst result, sold USD minus bought USD, among wallets that bought and then sold every token
//!                they bought inside this film (a round trip, so the result needs no price)
//!   holder       the wallet with the biggest buy that never sold in this film
//!   bots         trades the feed flags as MEV, and the wallets behind them
//! ```
//!
//! Every number is "in this film": a wallet's trades outside it are not counted. Sums run in time order, as the site
//! adds them, so the answers match to the last bit.
use crate::types::Trade;
use serde::{Deserialize, Serialize};
use std::collections::HashMap;
use std::fmt;

/// One wallet's totals in this film. `tin` is the tokens it bought, `tokens` what its trades left it holding.
#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct WalletRow {
    pub w: String,
    pub bought: f64,
    pub sold: f64,
    pub buys: usize,
    pub sells: usize,
    pub first: i64,
    pub last: i64,
    pub tin: f64,
    pub tokens: f64,
    pub mev: usize,
}

/// The cast. It serialises with the same keys as the TypeScript engine, so it can be compared with the vectors.
#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct Cast {
    pub from: i64,
    pub to: i64,
    pub trades: usize,
    pub wallets: usize,
    pub from_start: bool,
    pub volume: Totals,
    pub counts: Counts,
    pub high: Option<f64>,
    pub low: Option<f64>,
    pub dev: Option<CastDev>,
    pub first: Vec<FirstBuy>,
    pub whale: Option<Whale>,
    pub top: Option<WalletUsd>,
    pub bottom: Option<WalletUsd>,
    pub winner: Option<Exit>,
    pub loser: Option<Exit>,
    pub holder: Option<WalletUsd>,
    pub bots: Bots,
}

/// USD bought and sold in this film.
#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct Totals {
    pub buy: f64,
    pub sell: f64,
}

/// Buys and sells in this film.
#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct Counts {
    pub buy: usize,
    pub sell: usize,
}

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct CastDev {
    pub w: String,
    pub bought: f64,
    pub sold: f64,
    pub buys: usize,
    pub sells: usize,
}

/// A wallet's first buy: when, how much and at what price.
#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct FirstBuy {
    pub w: String,
    pub t: i64,
    pub usd: f64,
    pub px: Option<f64>,
}

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct Whale {
    pub w: String,
    pub usd: f64,
    pub buys: usize,
}

/// A wallet and the USD behind its role.
#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct WalletUsd {
    pub w: String,
    pub usd: f64,
}

/// A round trip: what the wallet paid, what it sold for and the difference.
#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct Exit {
    pub w: String,
    pub pnl: f64,
    pub bought: f64,
    pub sold: f64,
}

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct Bots {
    pub trades: usize,
    pub wallets: usize,
}

#[derive(Debug, Clone, Copy, PartialEq, Eq, Hash, Serialize, Deserialize)]
#[serde(rename_all = "lowercase")]
pub enum Role {
    Dev,
    Top,
    Bottom,
    Whale,
    Winner,
    Loser,
    Holder,
    First,
}

impl Role {
    pub fn as_str(&self) -> &'static str {
        match self {
            Role::Dev => "dev",
            Role::Top => "top",
            Role::Bottom => "bottom",
            Role::Whale => "whale",
            Role::Winner => "winner",
            Role::Loser => "loser",
            Role::Holder => "holder",
            Role::First => "first",
        }
    }
}

impl fmt::Display for Role {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        f.pad(self.as_str())
    }
}

// Oldest first; a stable sort keeps trades with the same time in the order they came.
fn sorted(trades: &[Trade]) -> Vec<&Trade> {
    let mut tr: Vec<&Trade> = trades.iter().collect();
    tr.sort_by_key(|x| x.t);
    tr
}

fn rows_of(tr: &[&Trade]) -> Vec<WalletRow> {
    let mut rows: Vec<WalletRow> = Vec::new();
    let mut at: HashMap<&str, usize> = HashMap::new();
    for x in tr {
        let i = *at.entry(x.w.as_str()).or_insert_with(|| {
            rows.push(WalletRow { w: x.w.clone(), bought: 0.0, sold: 0.0, buys: 0, sells: 0, first: x.t, last: x.t, tin: 0.0, tokens: 0.0, mev: 0 });
            rows.len() - 1
        });
        let r = &mut rows[i];
        let amt = if x.amt.is_nan() { 0.0 } else { x.amt };
        if x.buy {
            r.bought += x.usd;
            r.buys += 1;
            r.tin += amt;
            r.tokens += amt;
        } else {
            r.sold += x.usd;
            r.sells += 1;
            r.tokens -= amt;
        }
        if x.mev {
            r.mev += 1;
        }
        r.last = x.t;
    }
    rows
}

/// Every wallet's totals in this film, in the order each first appears.
pub fn wallets_of(trades: &[Trade]) -> Vec<WalletRow> {
    rows_of(&sorted(trades))
}

// The row with the highest score; the first one keeps the place on a tie.
fn best<'a>(list: impl IntoIterator<Item = &'a WalletRow>, score: impl Fn(&WalletRow) -> f64) -> Option<&'a WalletRow> {
    let mut top: Option<&WalletRow> = None;
    for r in list {
        if top.map_or(true, |t| score(r) > score(t)) {
            top = Some(r);
        }
    }
    top
}

/// The cast of a film. `trades` in any order; `dev` the creator's wallet; `from_start` whether the film reaches the
/// first trade.
pub fn cast_of(trades: &[Trade], dev: Option<&str>, from_start: bool) -> Option<Cast> {
    let tr = sorted(trades);
    if tr.is_empty() {
        return None;
    }
    let rows = rows_of(&tr);
    let by: HashMap<&str, &WalletRow> = rows.iter().map(|r| (r.w.as_str(), r)).collect();
    let (mut hi, mut i_hi): (Option<f64>, usize) = (None, 0);
    for (i, x) in tr.iter().enumerate() {
        if let Some(p) = x.px {
            if hi.map_or(true, |h| p > h) {
                hi = Some(p);
                i_hi = i;
            }
        }
    }
    let mut lo: Option<f64> = None;
    for x in &tr[i_hi..] {
        if let Some(p) = x.px {
            if lo.map_or(true, |l| p < l) {
                lo = Some(p);
            }
        }
    }
    let near = |buy: bool, target: Option<f64>, tol: f64| -> Option<WalletUsd> {
        let target = target?;
        let mut m: Vec<(&str, f64)> = Vec::new();
        let mut at: HashMap<&str, usize> = HashMap::new();
        for x in &tr {
            let Some(px) = x.px else { continue };
            if x.buy == buy && (px - target).abs() / target <= tol {
                match at.get(x.w.as_str()) {
                    Some(&i) => m[i].1 += x.usd,
                    None => {
                        at.insert(&x.w, m.len());
                        m.push((&x.w, 0.0 + x.usd));
                    }
                }
            }
        }
        // a stable sort, biggest USD first: on a tie the wallet that got there first keeps the role
        m.sort_by(|a, b| b.1.total_cmp(&a.1));
        m.first().map(|(w, usd)| WalletUsd { w: w.to_string(), usd: *usd })
    };
    let mut first: Vec<FirstBuy> = Vec::new();
    for x in &tr {
        if x.buy && !first.iter().any(|f| f.w == x.w) {
            first.push(FirstBuy { w: x.w.clone(), t: x.t, usd: x.usd, px: x.px });
        }
        if first.len() >= 5 {
            break;
        }
    }
    // a round trip closes to the token (sums of float amounts leave at most a millionth of the bag)
    let exits: Vec<&WalletRow> = rows.iter().filter(|r| r.buys > 0 && r.sells > 0 && r.tin > 0.0 && r.tokens.abs() <= r.tin * 1e-6).collect();
    let winner = best(exits.iter().copied(), |r| r.sold - r.bought);
    let loser = best(exits.iter().copied(), |r| -(r.sold - r.bought));
    let holder = best(rows.iter().filter(|r| r.buys > 0 && r.sells == 0), |r| r.bought);
    let whale = best(rows.iter().filter(|r| r.buys > 0), |r| r.bought);
    let dev = dev.filter(|d| !d.is_empty()).map(|d| match by.get(d) {
        Some(r) => CastDev { w: r.w.clone(), bought: r.bought, sold: r.sold, buys: r.buys, sells: r.sells },
        None => CastDev { w: d.to_string(), bought: 0.0, sold: 0.0, buys: 0, sells: 0 },
    });
    let sum = |buy: bool| tr.iter().filter(|x| x.buy == buy).fold(0.0, |t, x| t + x.usd);
    let bottom = match lo {
        Some(l) if l < hi.unwrap_or(0.0) * 0.9 => near(true, Some(l), 0.1),
        _ => None,
    };
    Some(Cast {
        from: tr[0].t,
        to: tr[tr.len() - 1].t,
        trades: tr.len(),
        wallets: rows.len(),
        from_start,
        volume: Totals { buy: sum(true), sell: sum(false) },
        counts: Counts { buy: tr.iter().filter(|x| x.buy).count(), sell: tr.iter().filter(|x| !x.buy).count() },
        high: hi,
        low: lo,
        dev,
        first,
        whale: whale.map(|r| Whale { w: r.w.clone(), usd: r.bought, buys: r.buys }),
        top: near(false, hi, 0.1),
        bottom,
        winner: winner.filter(|r| r.sold - r.bought > 0.0).map(|r| Exit { w: r.w.clone(), pnl: r.sold - r.bought, bought: r.bought, sold: r.sold }),
        loser: loser.filter(|r| r.sold - r.bought < 0.0).map(|r| Exit { w: r.w.clone(), pnl: r.sold - r.bought, bought: r.bought, sold: r.sold }),
        holder: holder.map(|r| WalletUsd { w: r.w.clone(), usd: r.bought }),
        bots: Bots { trades: tr.iter().filter(|x| x.mev).count(), wallets: rows.iter().filter(|r| r.mev > 0).count() },
    })
}

/// The role of every wallet the cast names (a wallet keeps its first role in this order), for colouring its trades.
pub fn roles_of(cast: &Cast) -> Vec<(String, Role)> {
    fn set(m: &mut Vec<(String, Role)>, w: Option<&str>, r: Role) {
        if let Some(w) = w.filter(|w| !w.is_empty()) {
            if !m.iter().any(|(k, _)| k == w) {
                m.push((w.to_string(), r));
            }
        }
    }
    let mut m = Vec::new();
    set(&mut m, cast.dev.as_ref().map(|x| x.w.as_str()), Role::Dev);
    set(&mut m, cast.top.as_ref().map(|x| x.w.as_str()), Role::Top);
    set(&mut m, cast.bottom.as_ref().map(|x| x.w.as_str()), Role::Bottom);
    set(&mut m, cast.whale.as_ref().map(|x| x.w.as_str()), Role::Whale);
    set(&mut m, cast.winner.as_ref().map(|x| x.w.as_str()), Role::Winner);
    set(&mut m, cast.loser.as_ref().map(|x| x.w.as_str()), Role::Loser);
    set(&mut m, cast.holder.as_ref().map(|x| x.w.as_str()), Role::Holder);
    for f in &cast.first {
        set(&mut m, Some(&f.w), Role::First);
    }
    m
}

/// What a wallet came out with in this film: what it sold, plus what its trades left it holding at `price`, minus what
/// it paid. The best and worst exit use round trips only, where the held part is zero.
pub fn result_of(row: &WalletRow, price: Option<f64>) -> Option<f64> {
    if row.tokens > 0.0 && price.is_none() {
        return None;
    }
    let held = if row.tokens.is_nan() || row.tokens > 0.0 { row.tokens } else { 0.0 };
    Some(row.sold + held * price.unwrap_or(0.0) - row.bought)
}
