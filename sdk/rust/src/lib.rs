//! Pumvox for Rust: read any pumpfun coin the way Pumvox films it. The client reads the four screens, a coin, its
//! holders and the reel of real trades; the cast engine names the wallets that moved it (the same engine the site runs,
//! tested against spec/cast-vectors.json); the funders module groups top holders by the wallet that funded them; and
//! `frame_of` draws the film in a terminal. Every call is a public read. Nothing here signs or sends a transaction.
//!
//! ```no_run
//! use pumvox::{cast_of, roles_of, Client};
//!
//! let px = Client::new();
//! let mint = px.resolve("GKfQYJPCF4a51QzHsvtBsyjisYtMRYQAbVvR9bnYpump")?;
//! let coin = px.coin(&mint)?;
//! let film = px.film(&mint, 12, None, |_, total| eprintln!("{total} trades"))?;
//! if let Some(cast) = cast_of(&film.trades, coin.dev.as_deref(), film.from_start) {
//!     for (wallet, role) in roles_of(&cast) {
//!         println!("{role:<7} {wallet}");
//!     }
//! }
//! # Ok::<(), pumvox::Error>(())
//! ```
pub mod cast;
pub mod client;
pub mod film;
pub mod format;
pub mod funders;
pub mod types;

pub use cast::{cast_of, result_of, roles_of, wallets_of, Bots, Cast, CastDev, Counts, Exit, FirstBuy, Role, Totals, WalletRow, WalletUsd, Whale};
pub use client::{is_mint, Client, Error, DEFAULT_BASE};
pub use film::{frame_of, paint, Colors, FrameOptions, COLORS};
pub use funders::{clusters_of, people_of, Cluster, TOP_HOLDERS};
pub use types::*;
