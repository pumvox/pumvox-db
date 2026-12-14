//! The film in a terminal: every trade drawn where the site puts its cube, time left to right and price bottom to top
//! (log scale), cyan where buys outweigh sells, red where sells do, a bigger block for a bigger trade. `frame_of` draws
//! the film up to a moment, so a loop of frames replays it the way the reel plays.
use crate::cast::Role;
use crate::format::{fixed, js_slice, pad_start, precision};
use crate::types::Trade;
use std::collections::HashMap;

/// The site's colours as RGB.
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub struct Colors {
    pub buy: [u8; 3],
    pub sell: [u8; 3],
    pub lime: [u8; 3],
    pub dim: [u8; 3],
}

pub const COLORS: Colors = Colors { buy: [63, 155, 255], sell: [255, 59, 78], lime: [95, 248, 80], dim: [160, 168, 233] };
const BLOCKS: [&str; 4] = ["·", "▪", "■", "█"];

fn mark(r: Role) -> Option<&'static str> {
    match r {
        Role::Dev => Some("D"),
        Role::Whale => Some("W"),
        Role::Top => Some("T"),
        Role::Bottom => Some("B"),
        Role::Winner => Some("+"),
        Role::Loser => Some("-"),
        Role::Holder => Some("H"),
        Role::First => None,
    }
}

/// How to draw a frame. The defaults are 72 by 16 cells, the whole film, in colour, with no roles marked.
#[derive(Debug, Clone)]
pub struct FrameOptions<'a> {
    pub width: usize,
    pub height: usize,
    /// Draw trades up to this time (ms); infinity draws the whole film.
    pub up_to: f64,
    pub color: bool,
    /// From `roles_of`: each named wallet gets its letter on its biggest trade.
    pub roles: &'a [(String, Role)],
}

impl Default for FrameOptions<'_> {
    fn default() -> Self {
        FrameOptions { width: 72, height: 16, up_to: f64::INFINITY, color: true, roles: &[] }
    }
}

/// `s` in a 24-bit terminal colour when `on`.
pub fn paint(rgb: [u8; 3], s: &str, on: bool) -> String {
    if on {
        format!("\x1b[38;2;{};{};{}m{s}\x1b[0m", rgb[0], rgb[1], rgb[2])
    } else {
        s.to_string()
    }
}

#[derive(Clone, Default)]
struct Cell {
    buy: f64,
    sell: f64,
    mark: &'static str,
}

/// The film up to time `up_to` as `height` lines of `width` cells, plus a price axis on the left.
pub fn frame_of(trades: &[Trade], o: &FrameOptions) -> Vec<String> {
    // at least one cell each way: a zero size still draws
    let (width, height) = (o.width.max(1), o.height.max(1));
    let mut tr: Vec<&Trade> = trades.iter().collect();
    tr.sort_by_key(|x| x.t);
    let priced: Vec<&Trade> = tr.iter().copied().filter(|x| x.px.is_some_and(|p| p > 0.0)).collect();
    if priced.is_empty() {
        return vec!["(no priced trades in this film)".into()];
    }
    let (t0, t1) = (tr[0].t, tr[tr.len() - 1].t.max(tr[0].t + 1));
    let (mut lo, mut hi) = (f64::INFINITY, f64::NEG_INFINITY);
    for x in &priced {
        let p = x.px.unwrap_or(1.0);
        lo = lo.min(p);
        hi = hi.max(p);
    }
    let l0 = lo.ln();
    let l1 = if hi.ln() == l0 { l0 + 1e-9 } else { hi.ln() };
    let mut cells = vec![vec![Cell::default(); width]; height];
    // each named wallet is marked once, on its biggest trade, so the letters stay sparse
    let mut marks: HashMap<usize, &'static str> = HashMap::new();
    if !o.roles.is_empty() {
        let role = |w: &str| o.roles.iter().find(|(k, _)| k == w).map(|(_, r)| *r);
        let mut top: HashMap<&str, usize> = HashMap::new();
        for (i, x) in priced.iter().enumerate() {
            if role(&x.w).and_then(mark).is_some() {
                let b = top.get(x.w.as_str()).copied();
                if b.map_or(true, |b| x.usd > priced[b].usd) {
                    top.insert(&x.w, i);
                }
            }
        }
        for (w, i) in top {
            if let Some(m) = role(w).and_then(mark) {
                marks.insert(i, m);
            }
        }
    }
    let mut biggest = 0f64;
    for (i, x) in priced.iter().enumerate() {
        if x.t as f64 > o.up_to {
            break;
        }
        let px = x.px.unwrap_or(1.0);
        let c = ((((x.t - t0) as f64) / ((t1 - t0) as f64)) * width as f64).floor().min((width - 1) as f64) as usize;
        let k = (((px.ln() - l0) / (l1 - l0)) * (height - 1) as f64 + 0.5).floor();
        let r = height - 1 - k.min((height - 1) as f64) as usize;
        let cell = &mut cells[r][c];
        if x.buy {
            cell.buy += x.usd;
        } else {
            cell.sell += x.usd;
        }
        biggest = biggest.max(cell.buy + cell.sell);
        if let Some(m) = marks.get(&i) {
            cell.mark = m;
        }
    }
    let axis = |v: f64| {
        let s = if v >= 1.0 { fixed(v, 2) } else { precision(v, 2) };
        js_slice(&pad_start(&format!("${s}"), 10), -10, None)
    };
    let scale = if biggest == 0.0 || biggest.is_nan() { 1.0 } else { biggest };
    cells
        .iter()
        .enumerate()
        .map(|(i, row)| {
            let level = if i == 0 {
                axis(hi)
            } else if i == height - 1 {
                axis(lo)
            } else {
                " ".repeat(10)
            };
            let body: String = row
                .iter()
                .map(|cell| {
                    let v = cell.buy + cell.sell;
                    if v == 0.0 || v.is_nan() {
                        return " ".to_string();
                    }
                    let rgb = if cell.buy >= cell.sell { COLORS.buy } else { COLORS.sell };
                    if !cell.mark.is_empty() {
                        return paint(COLORS.lime, cell.mark, o.color);
                    }
                    let k = ((v / scale).sqrt() * BLOCKS.len() as f64).floor().min((BLOCKS.len() - 1) as f64);
                    paint(rgb, BLOCKS[k as usize], o.color)
                })
                .collect();
            format!("{} │{body}", paint(COLORS.dim, &level, o.color))
        })
        .collect()
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::cast::{cast_of, roles_of};

    fn trades() -> Vec<Trade> {
        let t = |t: i64, buy: bool, usd: f64, px: f64, amt: f64, w: &str| Trade { t, buy, usd, px: Some(px), amt, w: w.into(), ..Default::default() };
        vec![t(0, true, 10.0, 0.001, 10000.0, "dev"), t(10, true, 50.0, 0.004, 12500.0, "whale"), t(20, false, 40.0, 0.01, 4000.0, "dev"), t(30, false, 5.0, 0.002, 2500.0, "x")]
    }

    #[test]
    fn draws_height_lines_of_width_cells_with_the_price_axis() {
        let lines = frame_of(&trades(), &FrameOptions { width: 20, height: 6, color: false, ..Default::default() });
        assert_eq!(lines.len(), 6);
        assert!(lines[0].contains("$0.010 │"), "{}", lines[0]);
        assert!(lines[5].starts_with("   $0.0010 │"), "{}", lines[5]);
        for l in &lines {
            assert_eq!(l.split('│').nth(1).unwrap().chars().count(), 20);
        }
    }

    #[test]
    fn a_frame_stops_at_up_to_and_marks_each_role_once() {
        let cast = cast_of(&trades(), Some("dev"), false).unwrap();
        let early = frame_of(&trades(), &FrameOptions { width: 20, height: 6, color: false, up_to: 5.0, ..Default::default() }).join("\n");
        assert_eq!(early.chars().filter(|c| "■█▪·DW".contains(*c)).count(), 1);
        let roles = roles_of(&cast);
        let all = frame_of(&trades(), &FrameOptions { width: 20, height: 6, color: false, roles: &roles, ..Default::default() }).join("\n");
        assert_eq!(all.matches('D').count(), 1);
        assert_eq!(all.matches('W').count(), 1);
    }

    #[test]
    fn the_same_frame_as_the_typescript_engine() {
        // frameOf(trades, { width: 20, height: 6, color: false, roles }) from the TypeScript SDK
        let cast = cast_of(&trades(), Some("dev"), false).unwrap();
        let roles = roles_of(&cast);
        let lines = frame_of(&trades(), &FrameOptions { width: 20, height: 6, color: false, roles: &roles, ..Default::default() });
        let want = [
            "    $0.010 │             D      ",
            "           │                    ",
            "           │      W             ",
            "           │                   ▪",
            "           │                    ",
            "   $0.0010 │▪                   ",
        ];
        assert_eq!(lines, want);
        let early = frame_of(&trades(), &FrameOptions { width: 20, height: 6, color: false, up_to: 5.0, ..Default::default() });
        assert_eq!(early[5], "   $0.0010 │█                   ");
    }

    #[test]
    fn colour_codes_appear_only_when_asked() {
        assert!(frame_of(&trades(), &FrameOptions { width: 10, height: 4, ..Default::default() }).join("").contains("\x1b[38;2;63;155;255m"));
        assert!(!frame_of(&trades(), &FrameOptions { width: 10, height: 4, color: false, ..Default::default() }).join("").contains('\x1b'));
    }

    #[test]
    fn a_small_size_draws_whole_cells() {
        // frameOf with width 0 / height 0, and with 7 by 3, from the TypeScript SDK
        let none = frame_of(&trades(), &FrameOptions { width: 0, height: 0, color: false, ..Default::default() });
        assert_eq!(none, vec!["    $0.010 │█"]);
        let small = frame_of(&trades(), &FrameOptions { width: 7, height: 3, color: false, ..Default::default() });
        assert_eq!(small, vec!["    $0.010 │    █  ", "           │  █   ▪", "   $0.0010 │▪      "]);
    }

    #[test]
    fn a_film_without_prices_says_so() {
        let mut tr = trades();
        tr.iter_mut().for_each(|x| x.px = None);
        assert_eq!(frame_of(&tr, &FrameOptions::default()), vec!["(no priced trades in this film)"]);
    }
}
