//! The shapes the Pumvox API answers with. Every number the site prints comes from one of these. Field names follow the
//! API (camelCase on the wire); a field the answer leaves out takes its default and fields this crate does not know are
//! skipped, so a newer API does not break an older client.
use serde::{Deserialize, Serialize};
use serde_json::{Map, Value};

/// One coin as the cinema shows it. Prices and caps are USD; None means the source did not say.
#[derive(Debug, Clone, Default, PartialEq, Serialize, Deserialize)]
#[serde(default, rename_all = "camelCase")]
pub struct Coin {
    pub mint: String,
    pub name: String,
    pub symbol: String,
    pub icon: Option<String>,
    pub decimals: Option<u32>,
    pub price: Option<f64>,
    pub mcap: Option<f64>,
    pub fdv: Option<f64>,
    pub liquidity: Option<f64>,
    pub holders: Option<f64>,
    pub supply: Option<f64>,
    pub circ: Option<f64>,
    pub launchpad: Option<String>,
    pub created_at: Option<i64>,
    pub bonded: bool,
    pub bonded_at: Option<i64>,
    pub pool: Option<String>,
    /// The pump.fun bonding curve while the coin is on it: progress in percent, SOL in the curve.
    pub curve: Option<Curve>,
    pub change: Change,
    pub volume: Volume,
    pub traders24: Option<f64>,
    pub holder_change24: Option<f64>,
    pub flow1h: Option<Flow>,
    pub organic: Option<f64>,
    pub organic_label: Option<String>,
    pub audit: Audit,
    /// The wallet that created the coin, when the source names it.
    pub dev: Option<String>,
    /// The coin's own links, when it lists them.
    #[serde(skip_serializing_if = "Option::is_none")]
    pub socials: Option<Socials>,
    /// Whether the data source lists the coin as verified.
    #[serde(skip_serializing_if = "Option::is_none")]
    pub verified: Option<bool>,
    /// Anything else the coin carries, kept so `--json` prints the whole answer.
    #[serde(flatten)]
    pub extra: Map<String, Value>,
}

/// Links in the order the API sends them, so `--json` prints them the same way.
#[derive(Debug, Clone, Default, PartialEq, Serialize, Deserialize)]
#[serde(default)]
pub struct Socials {
    pub x: Option<String>,
    pub web: Option<String>,
    pub tg: Option<String>,
}

#[derive(Debug, Clone, Default, PartialEq, Serialize, Deserialize)]
#[serde(default)]
pub struct Curve {
    pub progress: f64,
    pub sol: Option<f64>,
    pub emptied: bool,
    pub mayhem: bool,
}

/// Price change in percent over 5 minutes, 1, 6 and 24 hours.
#[derive(Debug, Clone, Default, PartialEq, Serialize, Deserialize)]
#[serde(default)]
pub struct Change {
    pub m5: Option<f64>,
    pub h1: Option<f64>,
    pub h6: Option<f64>,
    pub h24: Option<f64>,
}

/// USD traded over 5 minutes, 1 and 24 hours.
#[derive(Debug, Clone, Default, PartialEq, Serialize, Deserialize)]
#[serde(default)]
pub struct Volume {
    pub m5: Option<f64>,
    pub h1: Option<f64>,
    pub h24: Option<f64>,
}

/// The last hour's buys, sells and traders.
#[derive(Debug, Clone, Default, PartialEq, Serialize, Deserialize)]
#[serde(default, rename_all = "camelCase")]
pub struct Flow {
    pub buys: Option<f64>,
    pub sells: Option<f64>,
    pub traders: Option<f64>,
    pub net_buyers: Option<f64>,
}

#[derive(Debug, Clone, Default, PartialEq, Serialize, Deserialize)]
#[serde(default, rename_all = "camelCase")]
pub struct Audit {
    pub mint_off: Option<bool>,
    pub freeze_off: Option<bool>,
    pub top10: Option<f64>,
    pub dev_mints: Option<f64>,
    pub dev_migrations: Option<f64>,
    pub bot_pct: Option<f64>,
    pub bots: Option<f64>,
    pub dev_funded_at: Option<i64>,
    pub icon_reused: bool,
    pub bundled: Option<f64>,
    pub bundles: Option<f64>,
}

/// The four screens: what trades hardest, the newest pools, the curves closest to bonding, the newest bonded coins.
#[derive(Debug, Clone, Default, PartialEq, Serialize, Deserialize)]
#[serde(default)]
pub struct Board {
    pub lists: Lists,
    pub at: i64,
}

#[derive(Debug, Clone, Default, PartialEq, Serialize, Deserialize)]
#[serde(default)]
pub struct Lists {
    pub now: Vec<Coin>,
    pub premieres: Vec<Coin>,
    pub soon: Vec<Coin>,
    pub boxoffice: Vec<Coin>,
}

/// One trade as the reel draws it. `t` is ms since the epoch, `usd` the trade's size, `px` the USD price per token.
#[derive(Debug, Clone, Default, PartialEq, Serialize, Deserialize)]
#[serde(default)]
pub struct Trade {
    pub t: i64,
    pub buy: bool,
    pub usd: f64,
    pub sol: Option<f64>,
    pub px: Option<f64>,
    pub amt: f64,
    pub w: String,
    pub mev: bool,
    pub cat: Vec<String>,
    pub sig: Option<String>,
}

/// Where the next (older) batch of the reel starts.
#[derive(Debug, Clone, Default, PartialEq, Serialize, Deserialize)]
#[serde(default, rename_all = "camelCase")]
pub struct Cursor {
    pub offset: String,
    pub offset_ts: String,
}

/// A batch of the reel, newest first.
#[derive(Debug, Clone, Default, PartialEq, Serialize, Deserialize)]
#[serde(default)]
pub struct ReelBatch {
    pub mint: String,
    pub trades: Vec<Trade>,
    pub next: Option<Cursor>,
    /// The Open plan's 24 hours ended inside this batch; older scenes need the Director's cut.
    pub locked: bool,
    /// The batch reached the coin's first trade.
    pub end: bool,
    /// The plan's trade cap was reached.
    pub capped: bool,
    /// "open" or "director".
    #[serde(default = "open_plan")]
    pub plan: String,
    pub cutoff: Option<i64>,
    pub preview: bool,
    pub at: i64,
}

fn open_plan() -> String {
    "open".into()
}

/// A whole film: every batch joined, oldest first.
#[derive(Debug, Clone, Default, PartialEq, Serialize, Deserialize)]
#[serde(default, rename_all = "camelCase")]
pub struct Film {
    pub mint: String,
    pub trades: Vec<Trade>,
    /// True when the film reaches the coin's first trade (the opening scene).
    pub from_start: bool,
    pub locked: bool,
    pub capped: bool,
    pub plan: String,
    pub preview: bool,
    pub batches: usize,
}

#[derive(Debug, Clone, Default, PartialEq, Serialize, Deserialize)]
#[serde(default, rename_all = "camelCase")]
pub struct Holder {
    pub address: String,
    pub amount: f64,
    pub pct: Option<f64>,
    pub sol: Option<f64>,
    pub tags: Vec<String>,
    pub categories: Vec<String>,
    /// The wallet that first sent SOL to this holder.
    pub funder: Option<String>,
    pub funded_at: Option<i64>,
    /// The bonding curve, an AMM pool or another program account rather than a person.
    pub pool: bool,
}

#[derive(Debug, Clone, Default, PartialEq, Serialize, Deserialize)]
#[serde(default)]
pub struct Holders {
    pub mint: String,
    pub holders: Vec<Holder>,
    pub at: i64,
}

/// What the coin's creator wallet holds of it.
#[derive(Debug, Clone, Default, PartialEq, Serialize, Deserialize)]
#[serde(default)]
pub struct DevHolding {
    pub mint: String,
    pub dev: Option<String>,
    pub amount: Option<f64>,
    pub pct: Option<f64>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub at: Option<i64>,
}

/// A buy (SOL in) or a sell (tokens in).
#[derive(Debug, Clone, Copy, Default, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "lowercase")]
pub enum Side {
    #[default]
    Buy,
    Sell,
}

impl Side {
    pub fn as_str(&self) -> &'static str {
        match self {
            Side::Buy => "buy",
            Side::Sell => "sell",
        }
    }
}

#[derive(Debug, Clone, Default, PartialEq, Serialize, Deserialize)]
#[serde(default, rename_all = "camelCase")]
pub struct Quote {
    pub side: Side,
    pub out: QuoteOut,
    pub in_usd: Option<f64>,
    pub price_impact_pct: Option<f64>,
    pub routes: Vec<String>,
    pub at: i64,
}

#[derive(Debug, Clone, Default, PartialEq, Serialize, Deserialize)]
#[serde(default)]
pub struct QuoteOut {
    pub amount: f64,
    pub token: String,
    pub usd: Option<f64>,
}

#[derive(Debug, Clone, Default, PartialEq, Serialize, Deserialize)]
#[serde(default)]
pub struct Plan {
    pub name: String,
    pub hours: Option<f64>,
    pub trades: f64,
}

#[derive(Debug, Clone, Default, PartialEq, Serialize, Deserialize)]
#[serde(default)]
pub struct Plans {
    pub open: Plan,
    pub director: Plan,
}

/// Who is calling: with a key, the signed-in wallet, its plan and what it holds.
#[derive(Debug, Clone, Default, PartialEq, Serialize, Deserialize)]
#[serde(default, rename_all = "camelCase")]
pub struct Caller {
    pub wallet: Option<String>,
    pub plan: String,
    pub preview: bool,
    pub held: Option<f64>,
    pub need: f64,
    pub expires_at: Option<i64>,
}

#[derive(Debug, Clone, Default, PartialEq, Serialize, Deserialize)]
#[serde(default, rename_all = "camelCase")]
pub struct License {
    pub contract: Option<String>,
    pub live: bool,
    pub ticker: String,
    pub director_min: f64,
    pub plans: Plans,
    pub caller: Caller,
    pub at: i64,
}

/// Coins by name, ticker or address.
#[derive(Debug, Clone, Default, PartialEq, Serialize, Deserialize)]
#[serde(default)]
pub struct SearchResults {
    pub results: Vec<Coin>,
}

/// Up to 60 coins at once.
#[derive(Debug, Clone, Default, PartialEq, Serialize, Deserialize)]
#[serde(default)]
pub struct CoinList {
    pub coins: Vec<Coin>,
}

/// SOL in USD.
#[derive(Debug, Clone, Default, PartialEq, Serialize, Deserialize)]
#[serde(default)]
pub struct SolUsd {
    pub usd: Option<f64>,
}
