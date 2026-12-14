//! pumvox: the cinema in a terminal. Every command reads the public API; nothing signs or sends anything.
use pumvox::format::{clock, count, fixed, grouped, js_len, js_slice, json, number, number_of, pad_end, pad_start, pct, plural, round, short, signed, usd};
use pumvox::{
    cast_of, clusters_of, frame_of, paint, people_of, result_of, roles_of, wallets_of, Cast, Client, Cluster, Coin, DevHolding, Error, Film, FrameOptions, Holders, Role, Side, Trade, WalletRow,
    COLORS, TOP_HOLDERS,
};
use serde::Serialize;
use std::collections::HashMap;
use std::io::{self, IsTerminal, Write};
use std::process::{Command, Stdio};
use std::time::Duration;

const HELP: &str = "pumvox, a 3D cinema for pumpfun coins, in your terminal

  pumvox board                       the four screens: now showing, premieres, opening soon, box office
  pumvox coin <mint|ticker>          the coin's vital signs
  pumvox film <mint|ticker>          replay its real trades (--static, --seconds 8, --width 72, --height 16)
  pumvox cast <mint|ticker>          the cast, worked out from the trades
  pumvox funders <mint|ticker>       the top holders, who funded them and the clusters they form
  pumvox quote <mint> buy <sol>      a quote for a buy (or: sell <tokens>); nothing is signed
  pumvox search <text>               coins by name, ticker or address
  pumvox license                     the plans, the $VOX contract and, with a key, your plan

  --api <url>   another host (or PUMVOX_API)      --key <vx_...>   a Pumvox key (or PUMVOX_KEY)
  --json        the raw answer                    --no-color       plain text (--color forces colours)";

// flags that take the next argument as their value
const VALUED: [&str; 5] = ["api", "key", "seconds", "width", "height"];

struct Cli {
    flags: HashMap<String, Option<String>>,
    args: Vec<String>,
    color: bool,
}

impl Cli {
    fn parse(argv: &[String]) -> Cli {
        let (mut flags, mut args) = (HashMap::new(), Vec::new());
        let mut i = 0;
        while i < argv.len() {
            match argv[i].strip_prefix("--") {
                // flags that take a value are ignored without one, so a bare --key never sends "Bearer true"
                Some(k) if VALUED.contains(&k) => {
                    if let Some(v) = argv.get(i + 1).filter(|v| !v.starts_with("--")) {
                        flags.insert(k.to_string(), Some(v.clone()));
                        i += 1;
                    }
                }
                Some(k) => {
                    flags.insert(k.to_string(), None);
                }
                None => args.push(argv[i].clone()),
            }
            i += 1;
        }
        let no_color = std::env::var_os("NO_COLOR").is_some_and(|v| !v.is_empty());
        let color = flags.contains_key("color") || (!flags.contains_key("no-color") && !no_color && io::stdout().is_terminal());
        Cli { flags, args, color }
    }

    fn has(&self, k: &str) -> bool {
        self.flags.contains_key(k)
    }

    fn value(&self, k: &str) -> Option<&str> {
        self.flags.get(k).and_then(|v| v.as_deref())
    }

    // A positive number from a flag, else `d`.
    fn num(&self, k: &str, d: f64) -> f64 {
        let v = self.value(k).map_or(f64::NAN, number_of);
        if v.is_finite() && v > 0.0 {
            v
        } else {
            d
        }
    }

    // Whole cells for --width and --height, at least one.
    fn cells(&self, k: &str, d: f64) -> usize {
        self.num(k, d).floor().max(1.0) as usize
    }

    fn paint(&self, rgb: [u8; 3], s: &str) -> String {
        paint(rgb, s, self.color)
    }

    fn dim(&self, s: &str) -> String {
        self.paint(COLORS.dim, s)
    }

    fn lime(&self, s: &str) -> String {
        self.paint(COLORS.lime, s)
    }
}

// Raw text to stdout. A closed pipe (pumvox film --static | head) ends the run quietly.
fn emit(s: &str) {
    let mut out = io::stdout().lock();
    if let Err(e) = out.write_all(s.as_bytes()).and_then(|_| out.flush()) {
        std::process::exit(if e.kind() == io::ErrorKind::BrokenPipe { 0 } else { 1 });
    }
}

fn put(s: &str) {
    emit(&format!("{s}\n"));
}

fn out<T: Serialize + ?Sized>(v: &T) -> Result<(), Error> {
    put(&json(v));
    Ok(())
}

fn pad(s: &str, n: usize) -> String {
    if js_len(s) > n {
        js_slice(s, 0, Some(n as isize - 1)) + "…"
    } else {
        pad_end(s, n)
    }
}

// The text without its colour codes, for measuring.
fn strip(s: &str) -> String {
    let (mut out, mut rest) = (String::new(), s);
    while let Some(i) = rest.find("\x1b[") {
        out.push_str(&rest[..i]);
        let tail = &rest[i + 2..];
        let n = tail.bytes().take_while(|b| b.is_ascii_digit() || *b == b';').count();
        if tail.as_bytes().get(n) == Some(&b'm') {
            rest = &tail[n + 1..];
        } else {
            out.push_str("\x1b[");
            rest = tail;
        }
    }
    out.push_str(rest);
    out
}

fn padc(s: &str, n: usize) -> String {
    format!("{s}{}", " ".repeat(n.saturating_sub(js_len(&strip(s)))))
}

#[derive(Serialize)]
struct CoinJson<'a> {
    coin: &'a Coin,
    dev: &'a Option<DevHolding>,
}

#[derive(Serialize)]
struct FundersJson<'a> {
    #[serde(flatten)]
    holders: &'a Holders,
    clusters: &'a [Cluster],
}

#[derive(Serialize)]
struct CastJson<'a> {
    coin: CoinBrief<'a>,
    film: FilmBrief<'a>,
    cast: &'a Option<Cast>,
}

#[derive(Serialize)]
struct CoinBrief<'a> {
    mint: &'a str,
    symbol: &'a str,
    price: Option<f64>,
}

#[derive(Serialize)]
#[serde(rename_all = "camelCase")]
struct FilmBrief<'a> {
    mint: &'a str,
    trades: usize,
    from_start: bool,
    locked: bool,
    capped: bool,
    plan: &'a str,
    preview: bool,
    batches: usize,
}

fn vitals(c: &Coin, dev: Option<&DevHolding>) -> Vec<(&'static str, String)> {
    let a = &c.audit;
    let life = if c.bonded {
        format!("bonded{}", c.bonded_at.filter(|t| *t != 0).map(|t| format!(" {}", clock(t))).unwrap_or_default())
    } else if let Some(cv) = &c.curve {
        format!("curve {}%", number(cv.progress))
    } else {
        "—".into()
    };
    let share = |v: Option<f64>, d: usize| v.map_or("—".into(), |v| format!("{}%", fixed(v, d)));
    let off = |v: Option<bool>| match v {
        None => "—".to_string(),
        Some(true) => "off".into(),
        Some(false) => "ON".into(),
    };
    vec![
        ("Market cap", usd(c.mcap)),
        ("Volume 24h", usd(c.volume.h24)),
        ("Liquidity", usd(c.liquidity)),
        ("Holders", count(c.holders)),
        ("Curve", life),
        ("Top 10", share(a.top10, 1)),
        ("Dev holds", share(dev.and_then(|d| d.pct), 2)),
        ("Mint authority", off(a.mint_off)),
        ("Freeze authority", off(a.freeze_off)),
        ("Bots hold", share(a.bot_pct, 1)),
        ("Bundles hold", share(a.bundled, 1)),
        ("Change 24h", pct(c.change.h24, 1)),
    ]
}

fn film(cli: &Cli, px: &Client, mint: &str) -> Result<Film, Error> {
    let tty = io::stderr().is_terminal();
    let f = px.film(mint, 12, None, |_, total| {
        if tty {
            let _ = write!(io::stderr(), "\r{}", cli.dim(&format!("spooling {} trades…", count(total as f64))));
        }
    });
    if tty {
        let _ = write!(io::stderr(), "\r\x1b[K");
    }
    f
}

fn plan_line(f: &Film) -> String {
    if f.from_start {
        "from the first trade".into()
    } else if f.locked {
        "the last 24 hours (the Director's cut goes back to the first trade)".into()
    } else if f.capped {
        format!("the newest {} trades", if f.plan == "director" { "30,000" } else { "6,000" })
    } else {
        "as far back as the feed goes".into()
    }
}

fn run(cli: &Cli) -> Result<(), Error> {
    let cmd = cli.args.first().map_or("", String::as_str);
    let rest = cli.args.get(1..).unwrap_or(&[]);
    if cmd.is_empty() || cmd == "help" || cli.has("help") {
        put(HELP);
        return Ok(());
    }
    let px = Client::with(cli.value("api"), cli.value("key"), None);
    let json = cli.has("json");

    if cmd == "board" {
        let b = px.board()?;
        if json {
            return out(&b);
        }
        for (title, list) in [("NOW SHOWING", &b.lists.now), ("PREMIERES", &b.lists.premieres), ("OPENING SOON", &b.lists.soon), ("BOX OFFICE", &b.lists.boxoffice)] {
            put(&cli.lime(title));
            for c in list.iter().take(6) {
                let life = match (&c.curve, c.bonded) {
                    (_, true) => "bonded".to_string(),
                    (Some(cv), false) => format!("curve {}%", number(cv.progress)),
                    (None, false) => String::new(),
                };
                put(&format!("  {} {}  {}  {}  {}", pad(&c.symbol, 12), pad_start(&usd(c.mcap), 9), pad_start(&pct(c.change.h24, 1), 9), cli.dim(&life), cli.dim(&c.mint)));
            }
            put("");
        }
        return Ok(());
    }

    if cmd == "search" {
        let r = px.search(&rest.join(" "))?;
        if json {
            return out(&r);
        }
        for c in r.results.iter().take(12) {
            put(&format!("{} {} {}  {}  {}", pad(&c.symbol, 12), pad(&c.name, 24), pad_start(&usd(c.mcap), 9), cli.dim(c.launchpad.as_deref().unwrap_or("")), cli.dim(&c.mint)));
        }
        return Ok(());
    }

    if cmd == "license" {
        let l = px.license()?;
        if json {
            return out(&l);
        }
        put(&format!("${} contract   {}", l.ticker, l.contract.clone().unwrap_or_else(|| cli.dim("posted at launch, on X and in the site footer"))));
        put(&format!("Open plan        the last {} hours of any coin, up to {} trades", l.plans.open.hours.map_or("null".into(), number), count(l.plans.open.trades)));
        put(&format!("Director's cut   every film back to its first trade, up to {} trades, for {} ${}", count(l.plans.director.trades), count(l.director_min), l.ticker));
        let you = if l.caller.preview {
            "the Director's cut, open to everyone as a preview until the contract is set"
        } else if l.caller.plan == "director" {
            "the Director's cut"
        } else {
            "the Open plan"
        };
        let who = l.caller.wallet.as_deref().filter(|w| !w.is_empty()).map(|w| format!(" ({}, holds {})", short(Some(w)), count(l.caller.held))).unwrap_or_default();
        put(&format!("You              {you}{who}"));
        return Ok(());
    }

    let Some(first) = rest.first().filter(|a| !a.is_empty()) else {
        return Err(Error::new(format!("Say which coin: pumvox {cmd} <mint or ticker>."), 400, None));
    };
    let mint = px.resolve(first)?;

    if cmd == "coin" {
        let (c, dev) = std::thread::scope(|s| {
            let dev = s.spawn(|| px.dev(&mint).ok());
            (px.coin(&mint), dev.join().ok().flatten())
        });
        let c = c?;
        if json {
            return out(&CoinJson { coin: &c, dev: &dev });
        }
        put(&format!("{} {}  {}", cli.lime(&c.symbol), c.name, cli.dim(&c.mint)));
        let on = c.launchpad.as_deref().filter(|l| !l.is_empty()).map(|l| format!(" on {l}")).unwrap_or_default();
        let made = format!("made {}{on}", c.created_at.filter(|t| *t != 0).map_or("—".into(), clock));
        put(&format!("{} a token  {}", usd(c.price), cli.dim(&made)));
        for (k, v) in vitals(&c, dev.as_ref()) {
            put(&format!("  {} {v}", pad(k, 17)));
        }
        return Ok(());
    }

    if cmd == "quote" {
        let side = if rest.get(1).map(String::as_str) == Some("sell") { Side::Sell } else { Side::Buy };
        let amount = rest.get(2).map_or(f64::NAN, |a| number_of(a));
        if !(amount > 0.0) {
            return Err(Error::new("Say how much: pumvox quote <mint> buy <sol> or sell <tokens>.", 400, None));
        }
        let q = px.quote(&mint, side, amount)?;
        if json {
            return out(&q);
        }
        let what = if side == Side::Buy { format!("{} SOL buys", number(amount)) } else { format!("{} tokens sell for", count(amount)) };
        put(&format!("{what} {} ({})", cli.lime(&format!("{} {}", grouped(q.out.amount, 6), q.out.token)), usd(q.out.usd)));
        let routes = q.routes.join(", ");
        let impact = q.price_impact_pct.map_or("—".into(), |p| format!("{}%", number(p)));
        put(&format!("  price impact {impact}   route {}", if routes.is_empty() { "—" } else { &routes }));
        put(&cli.dim("  a quote only: nothing is signed or sent"));
        return Ok(());
    }

    if cmd == "funders" {
        let h = px.holders(&mint)?;
        let clusters = clusters_of(&h.holders, TOP_HOLDERS);
        if json {
            return out(&FundersJson { holders: &h, clusters: &clusters });
        }
        let people = people_of(&h.holders, TOP_HOLDERS);
        let mut tag: HashMap<&str, usize> = HashMap::new();
        for c in &clusters {
            for x in &c.holders {
                tag.insert(&x.address, c.n);
            }
        }
        put(&cli.lime(&format!("{}, the curve and pool accounts left out", plural(people.len() as f64, "holder"))));
        for x in people.iter().take(25) {
            let share = x.pct.map_or("—".into(), |p| format!("{}%", fixed(p, 2)));
            let cluster = tag.get(x.address.as_str()).map(|n| cli.lime(&format!("cluster {n}"))).unwrap_or_default();
            put(&format!("  {} {}  funded by {} {cluster}", pad(&short(Some(&x.address)), 11), pad_start(&share, 7), pad(&short(x.funder.as_deref()), 11)));
        }
        put("");
        if clusters.is_empty() {
            put("No two of these holders share a funder.");
        }
        for c in clusters.iter().take(8) {
            put(&format!("{}  {} funded by {} hold {}%", cli.lime(&format!("cluster {}", c.n)), plural(c.size as f64, "holder"), short(Some(&c.funder)), fixed(c.pct, 2)));
        }
        put(&cli.dim("\nOne funder can be one person behind many wallets, or an exchange paying out a crowd. Check before you judge."));
        return Ok(());
    }

    if cmd == "cast" || cmd == "film" {
        let c = px.coin(&mint)?;
        let f = film(cli, &px, &mint)?;
        let cast = cast_of(&f.trades, c.dev.as_deref(), f.from_start);
        if json {
            let film = FilmBrief { mint: &f.mint, trades: f.trades.len(), from_start: f.from_start, locked: f.locked, capped: f.capped, plan: &f.plan, preview: f.preview, batches: f.batches };
            return out(&CastJson { coin: CoinBrief { mint: &c.mint, symbol: &c.symbol, price: c.price }, film, cast: &cast });
        }
        let Some(cast) = cast else {
            put("No trades in this film yet.");
            return Ok(());
        };
        let preview = if f.preview { cli.dim(" (preview)") } else { String::new() };
        put(&format!("{}  {} · {} · {}{preview}", cli.lime(&c.symbol), plural(cast.trades as f64, "trade"), plural(cast.wallets as f64, "wallet"), plan_line(&f)));
        put(&cli.dim(&format!("{} → {}", clock(cast.from), clock(cast.to))));
        if cmd == "film" {
            play(cli, &f.trades, &roles_of(&cast));
            return Ok(());
        }
        let rows = wallets_of(&f.trades);
        let by: HashMap<&str, &WalletRow> = rows.iter().map(|r| (r.w.as_str(), r)).collect();
        let res = |w: &str| by.get(w).map_or("—".to_string(), |r| signed(result_of(r, c.price)));
        let line = |role: &str, w: &str, what: &str, size: String, result: String| {
            put(&format!("  {} {} {} {}  {}", padc(&cli.lime(&pad(role, 15)), 15), pad(&short(Some(w)), 11), pad(what, 34), pad_start(&size, 9), pad_start(&result, 9)))
        };
        put(&cli.dim(&format!("  {} {} {} {}  {}", pad("role", 15), pad("wallet", 11), pad("what it did in this film", 34), pad_start("size", 9), pad_start("result", 9))));
        if let Some(d) = &cast.dev {
            let traded = d.buys > 0 || d.sells > 0;
            let what = if traded { format!("{}, {}", plural(d.buys as f64, "buy"), plural(d.sells as f64, "sell")) } else { "made the coin, no trade here".into() };
            line("dev", &d.w, &what, usd(d.bought + d.sold), if traded { res(&d.w) } else { "—".into() });
        }
        for (i, x) in cast.first.iter().take(3).enumerate() {
            let role = match (i, f.from_start) {
                (0, true) => "first buyer",
                (0, false) => "earliest here",
                _ => "",
            };
            line(role, &x.w, &format!("bought at {}", js_slice(&clock(x.t), 11, None)), usd(x.usd), res(&x.w));
        }
        if let Some(x) = &cast.whale {
            line("whale", &x.w, &format!("bought the most, {}", plural(x.buys as f64, "buy")), usd(x.usd), res(&x.w));
        }
        if let Some(x) = &cast.top {
            line("sold the top", &x.w, "sold within 10% of the high", usd(x.usd), res(&x.w));
        }
        if let Some(x) = &cast.bottom {
            line("bought the dip", &x.w, "bought within 10% of the low", usd(x.usd), res(&x.w));
        }
        if let Some(x) = &cast.winner {
            line("best exit", &x.w, &format!("paid {}, sold it all", usd(x.bought)), usd(x.sold), signed(x.pnl));
        }
        if let Some(x) = &cast.loser {
            line("worst exit", &x.w, &format!("paid {}, sold it all", usd(x.bought)), usd(x.sold), signed(x.pnl));
        }
        if let Some(x) = &cast.holder {
            line("never sold", &x.w, "the biggest buy that never sold", usd(x.usd), res(&x.w));
        }
        let bots = format!("\n  {} from {} flagged as MEV.", plural(cast.bots.trades as f64, "trade"), plural(cast.bots.wallets as f64, "wallet"));
        put(&cli.dim(&format!("{bots} Results: sold, plus what is held at {}, minus what was paid.", usd(c.price))));
        return Ok(());
    }

    Err(Error::new(format!("Unknown command \"{cmd}\". Run pumvox help."), 400, None))
}

// The terminal's width, as Node reads process.stdout.columns; stty answers for the terminal on /dev/tty.
fn columns() -> Option<u16> {
    let tty = std::fs::File::open("/dev/tty").ok()?;
    let out = Command::new("stty").arg("size").stdin(tty).stderr(Stdio::null()).output().ok()?;
    String::from_utf8(out.stdout).ok()?.split_whitespace().nth(1)?.parse().ok()
}

fn play(cli: &Cli, trades: &[Trade], roles: &[(String, Role)]) {
    let tty = io::stdout().is_terminal();
    let cols = if tty { columns().unwrap_or(0) } else { 0 };
    let cols = if cols == 0 { 84.0 } else { f64::from(cols) };
    let (width, height) = (cli.cells("width", 40f64.max(110f64.min(cols - 14.0))), cli.cells("height", 16.0));
    let opts = FrameOptions { width, height, up_to: f64::INFINITY, color: cli.color, roles };
    let legend = cli.dim(&format!(
        "  {} buys  {} sells  {} dev  {} whale  {} sold the top  {} bought the dip  {} best and worst exit  {} never sold",
        cli.paint(COLORS.buy, "■"),
        cli.paint(COLORS.sell, "■"),
        cli.lime("D"),
        cli.lime("W"),
        cli.lime("T"),
        cli.lime("B"),
        cli.lime("+ -"),
        cli.lime("H")
    ));
    if cli.has("static") || !tty {
        put(&frame_of(trades, &opts).join("\n"));
        put(&legend);
        return;
    }
    let (t0, t1) = (trades[0].t as f64, trades[trades.len() - 1].t as f64);
    let frames = round(cli.num("seconds", 8.0) * 20.0) as i64;
    for i in 1..=frames {
        let lines = frame_of(trades, &FrameOptions { up_to: t0 + ((t1 - t0) * i as f64) / frames as f64, ..opts.clone() });
        if i > 1 {
            emit(&format!("\x1b[{height}A"));
        }
        emit(&(lines.join("\n") + "\n"));
        std::thread::sleep(Duration::from_millis(50));
    }
    put(&legend);
}

fn main() {
    let argv: Vec<String> = std::env::args_os().skip(1).map(|a| a.to_string_lossy().into_owned()).collect();
    if let Err(e) = run(&Cli::parse(&argv)) {
        let _ = writeln!(io::stderr(), "{}", e.message);
        std::process::exit(1);
    }
}
