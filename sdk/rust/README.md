# pumvox for Rust

Read any pump.fun coin the way Pumvox films it: the four screens, the reel of real trades, the cast worked out from
them and the funders behind the top holders. This crate is a port of the TypeScript SDK in `../typescript`. Its cast
engine is tested against the same reference answers, `spec/cast-vectors.json`, and gives the same answers.

Every call is a public read: no account, no key. A Pumvox key (`vx_...`, made on Your seat by signing one message
with a wallet) only matters for the reel, where it opens the Director's cut for a wallet that holds enough $VOX.
Nothing here signs or sends a transaction.

## The CLI

```sh
cargo run -- board                       # the four screens: now showing, premieres, opening soon, box office
cargo run -- coin <mint|ticker>          # the coin's vital signs
cargo run -- film <mint|ticker>          # replay its real trades (--static, --seconds 8, --width 72, --height 16)
cargo run -- cast <mint|ticker>          # the cast, worked out from the trades
cargo run -- funders <mint|ticker>       # the top holders, who funded them and the clusters they form
cargo run -- quote <mint> buy <sol>      # a quote for a buy (or: sell <tokens>); nothing is signed
cargo run -- search <text>               # coins by name, ticker or address
cargo run -- license                     # the plans, the $VOX contract and, with a key, your plan
```

`cargo install --path .` puts the same commands on your path as `pumvox`.

| Flag | What it does |
| --- | --- |
| `--api <url>` | another host (or `PUMVOX_API`) |
| `--key <vx_...>` | a Pumvox key (or `PUMVOX_KEY`) |
| `--json` | the raw answer |
| `--static` | `film` prints the last frame instead of playing |
| `--no-color` | plain text, also with `NO_COLOR` set or when the output is not a terminal |
| `--color` | colours even when the output is not a terminal |

The output matches the TypeScript CLI character for character, so either one can check the other.

## The library

```rust
use pumvox::{cast_of, roles_of, Client};

fn main() -> Result<(), pumvox::Error> {
    let px = Client::new(); // PUMVOX_API and PUMVOX_KEY when set
    let mint = px.resolve("GKfQYJPCF4a51QzHsvtBsyjisYtMRYQAbVvR9bnYpump")?;
    let coin = px.coin(&mint)?;
    // 12 feed pages a batch, no trade limit, a line for each batch as it lands
    let film = px.film(&mint, 12, None, |_, total| eprintln!("{total} trades"))?;
    if let Some(cast) = cast_of(&film.trades, coin.dev.as_deref(), film.from_start) {
        for (wallet, role) in roles_of(&cast) {
            println!("{role:<7} {wallet}");
        }
        if let Some(best) = &cast.winner {
            println!("best exit {} {}", best.w, pumvox::format::signed(best.pnl));
        }
    }
    Ok(())
}
```

`Client::with(base, key, timeout)` sets the host, the key and the per-request timeout (20 seconds by default). Calls
retry twice on 429, 5xx and network errors. A failed call returns `pumvox::Error` with the API's own sentence, its
HTTP status and its code (`NOT_FOUND`, `RATE_LIMITED`, ...).

| Module | What it holds |
| --- | --- |
| `client` | `board`, `coin`, `holders`, `dev`, `search`, `many`, `sol`, `holdings`, `quote`, `license`, `reel`, `film`, `resolve` |
| `cast` | `cast_of`, `roles_of`, `wallets_of`, `result_of` |
| `funders` | `people_of`, `clusters_of` |
| `film` | `frame_of`, the film as lines of terminal cells |
| `format` | the CLI's number formats, written with JavaScript's rounding |

## Tests

```sh
cargo test
```

The tests need no network. They check the cast engine against every case in `spec/cast-vectors.json`, and the
clusters, frames, formats and client logic against the TypeScript SDK's own answers.
