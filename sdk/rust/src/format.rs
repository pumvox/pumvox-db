//! Plain number formats for the CLI: USD with K/M/B, counts with commas, short addresses.
//!
//! The TypeScript CLI prints with JavaScript's own rules, so the primitives below follow them: `fixed` and `precision`
//! round the exact binary value half up like `toFixed` and `toPrecision`, `grouped` rounds the shortest decimal like
//! `toLocaleString("en-US")`, `number` writes what `String(v)` writes, and lengths and slices count UTF-16 units. Both
//! CLIs then print the same characters for the same answer.
use serde::Serialize;
use std::io;

/// USD with K, M and B, "—" when unknown.
pub fn usd(v: impl Into<Option<f64>>) -> String {
    let Some(v) = v.into().filter(|v| v.is_finite()) else { return "—".into() };
    let (a, sign) = (v.abs(), if v < 0.0 { "-" } else { "" });
    if a >= 1e9 {
        format!("{sign}${}B", fixed(a / 1e9, 2))
    } else if a >= 1e6 {
        format!("{sign}${}M", fixed(a / 1e6, 2))
    } else if a >= 1e3 {
        format!("{sign}${}K", fixed(a / 1e3, 1))
    } else if a >= 1.0 {
        format!("{sign}${}", fixed(a, 2))
    } else if a == 0.0 {
        "$0".into()
    } else {
        format!("{sign}${}", precision(a, 3))
    }
}

/// USD with a plus sign on gains.
pub fn signed(v: impl Into<Option<f64>>) -> String {
    match v.into().filter(|v| v.is_finite()) {
        Some(v) => format!("{}{}", if v > 0.0 { "+" } else { "" }, usd(v)),
        None => "—".into(),
    }
}

/// A percentage with a plus sign on rises, `digits` after the point.
pub fn pct(v: impl Into<Option<f64>>, digits: usize) -> String {
    match v.into().filter(|v| v.is_finite()) {
        Some(v) => format!("{}{}%", if v > 0.0 { "+" } else { "" }, fixed(v, digits)),
        None => "—".into(),
    }
}

/// A whole count with commas.
pub fn count(v: impl Into<Option<f64>>) -> String {
    match v.into().filter(|v| v.is_finite()) {
        Some(v) => grouped(round(v), 0),
        None => "—".into(),
    }
}

/// An address cut to its first and last four characters.
pub fn short(w: Option<&str>) -> String {
    match w {
        None | Some("") => "—".into(),
        Some(w) if js_len(w) > 12 => format!("{}…{}", js_slice(w, 0, Some(4)), js_slice(w, -4, None)),
        Some(w) => w.into(),
    }
}

/// "1 trade", "3,690 trades".
pub fn plural(n: f64, one: &str) -> String {
    plural_as(n, one, &format!("{one}s"))
}

/// `plural` for words that do not take an s.
pub fn plural_as(n: f64, one: &str, many: &str) -> String {
    format!("{} {}", count(n), if n == 1.0 { one } else { many })
}

/// Milliseconds since the epoch as "2026-12-13 16:40:00 UTC".
pub fn clock(ms: i64) -> String {
    let (days, rem) = (ms.div_euclid(86_400_000), ms.rem_euclid(86_400_000));
    let (y, m, d) = civil(days);
    let year = if (0..=9999).contains(&y) { format!("{y:04}") } else { format!("{}{:06}", if y < 0 { "-" } else { "+" }, y.abs()) };
    let iso = format!("{year}-{m:02}-{d:02}T{:02}:{:02}:{:02}", rem / 3_600_000, rem / 60_000 % 60, rem / 1000 % 60);
    format!("{} UTC", js_slice(&iso, 0, Some(19)).replace('T', " "))
}

// Days since 1970-01-01 to a calendar date (Howard Hinnant's civil_from_days).
fn civil(days: i64) -> (i64, u32, u32) {
    let z = days + 719_468;
    let era = z.div_euclid(146_097);
    let doe = z.rem_euclid(146_097);
    let yoe = (doe - doe / 1460 + doe / 36_524 - doe / 146_096) / 365;
    let doy = doe - (365 * yoe + yoe / 4 - yoe / 100);
    let mp = (5 * doy + 2) / 153;
    let d = (doy - (153 * mp + 2) / 5 + 1) as u32;
    let m = if mp < 10 { mp + 3 } else { mp - 9 } as u32;
    (yoe + era * 400 + i64::from(m <= 2), m, d)
}

/// What JavaScript's `String(v)` writes for a number.
pub fn number(v: f64) -> String {
    if v.is_nan() {
        return "NaN".into();
    }
    if v.is_infinite() {
        return if v > 0.0 { "Infinity" } else { "-Infinity" }.into();
    }
    if v == 0.0 {
        return "0".into();
    }
    let (digits, n) = shortest(v);
    let digits = String::from_utf8(digits).unwrap_or_default();
    let k = digits.len() as i64;
    let body = if k <= n && n <= 21 {
        format!("{digits}{}", "0".repeat((n - k) as usize))
    } else if 0 < n && n <= 21 {
        format!("{}.{}", &digits[..n as usize], &digits[n as usize..])
    } else if -6 < n && n <= 0 {
        format!("0.{}{digits}", "0".repeat(-n as usize))
    } else {
        let mut s = digits[..1].to_string();
        if k > 1 {
            s.push('.');
            s.push_str(&digits[1..]);
        }
        format!("{s}e{}{}", if n - 1 >= 0 { "+" } else { "-" }, (n - 1).abs())
    };
    format!("{}{body}", if v < 0.0 { "-" } else { "" })
}

/// JavaScript's `toFixed`: `digits` after the point, the exact value rounded half up.
pub fn fixed(v: f64, digits: usize) -> String {
    let digits = digits.min(100);
    if !v.is_finite() || v.abs() >= 1e21 {
        return number(v);
    }
    let (int, frac) = exact(v);
    let mut d: Vec<u8> = int.bytes().chain(frac.bytes().take(digits)).collect();
    if frac.as_bytes()[digits] >= b'5' {
        bump(&mut d);
    }
    let cut = d.len() - digits;
    let mut out = String::from(if v < 0.0 { "-" } else { "" });
    out.push_str(std::str::from_utf8(&d[..cut]).unwrap_or("0"));
    if digits > 0 {
        out.push('.');
        out.push_str(std::str::from_utf8(&d[cut..]).unwrap_or(""));
    }
    out
}

/// JavaScript's `toPrecision`: `p` significant digits, the exact value rounded half up.
pub fn precision(v: f64, p: usize) -> String {
    let p = p.max(1);
    if !v.is_finite() {
        return number(v);
    }
    if v == 0.0 {
        return if p > 1 { format!("0.{}", "0".repeat(p - 1)) } else { "0".into() };
    }
    let (int, frac) = exact(v);
    let all: Vec<u8> = int.bytes().chain(frac.bytes()).collect();
    let first = all.iter().position(|b| *b != b'0').unwrap_or(0);
    let mut e = int.len() as i64 - 1 - first as i64;
    let mut d: Vec<u8> = all[first..].iter().copied().chain(std::iter::repeat(b'0')).take(p).collect();
    if all.get(first + p).is_some_and(|b| *b >= b'5') && bump(&mut d) {
        d.pop();
        e += 1;
    }
    let digits = String::from_utf8(d).unwrap_or_default();
    let p = p as i64;
    let body = if e < -6 || e >= p {
        let mut s = digits[..1].to_string();
        if p > 1 {
            s.push('.');
            s.push_str(&digits[1..]);
        }
        format!("{s}e{}{}", if e >= 0 { "+" } else { "-" }, e.abs())
    } else if e == p - 1 {
        digits
    } else if e >= 0 {
        format!("{}.{}", &digits[..(e + 1) as usize], &digits[(e + 1) as usize..])
    } else {
        format!("0.{}{digits}", "0".repeat((-(e + 1)) as usize))
    };
    format!("{}{body}", if v < 0.0 { "-" } else { "" })
}

/// JavaScript's `toLocaleString("en-US", { maximumFractionDigits })`: commas, at most `max_fraction` digits after the
/// point and no trailing zeros. Intl rounds the shortest decimal form, half away from zero.
pub fn grouped(v: f64, max_fraction: usize) -> String {
    if v.is_nan() {
        return "NaN".into();
    }
    if v.is_infinite() {
        return if v > 0.0 { "∞" } else { "-∞" }.into();
    }
    let (digits, point) = shortest(v);
    let (mut int, mut frac): (Vec<u8>, Vec<u8>) = if point <= 0 {
        (vec![b'0'], std::iter::repeat(b'0').take(-point as usize).chain(digits).collect())
    } else if point as usize >= digits.len() {
        let zeros = point as usize - digits.len();
        (digits.into_iter().chain(std::iter::repeat(b'0').take(zeros)).collect(), vec![])
    } else {
        (digits[..point as usize].to_vec(), digits[point as usize..].to_vec())
    };
    if frac.len() > max_fraction {
        let up = frac[max_fraction] >= b'5';
        frac.truncate(max_fraction);
        if up {
            let mut all = int;
            all.extend_from_slice(&frac);
            bump(&mut all);
            frac = all.split_off(all.len() - max_fraction);
            int = all;
        }
    }
    while frac.last() == Some(&b'0') {
        frac.pop();
    }
    let mut out = String::from(if v.is_sign_negative() { "-" } else { "" });
    for (i, b) in int.iter().enumerate() {
        if i > 0 && (int.len() - i) % 3 == 0 {
            out.push(',');
        }
        out.push(*b as char);
    }
    if !frac.is_empty() {
        out.push('.');
        out.extend(frac.iter().map(|b| *b as char));
    }
    out
}

/// JavaScript's `Math.round`: halves go up, toward positive infinity.
pub fn round(v: f64) -> f64 {
    if !v.is_finite() {
        return v;
    }
    if v < 0.0 && v >= -0.5 {
        return -0.0;
    }
    let f = v.floor();
    if v - f >= 0.5 {
        f + 1.0
    } else {
        f
    }
}

/// JavaScript's `Number(text)`: blank is 0, anything unreadable is NaN.
pub fn number_of(text: &str) -> f64 {
    let t = text.trim_matches(|c: char| c.is_whitespace() || c == '\u{feff}');
    if t.is_empty() {
        return 0.0;
    }
    let radix = |digits: &str, r: u32| {
        if digits.is_empty() {
            return f64::NAN;
        }
        digits.chars().try_fold(0f64, |n, c| c.to_digit(r).map(|d| n * f64::from(r) + f64::from(d))).unwrap_or(f64::NAN)
    };
    match t.get(..2) {
        Some("0x" | "0X") => return radix(&t[2..], 16),
        Some("0o" | "0O") => return radix(&t[2..], 8),
        Some("0b" | "0B") => return radix(&t[2..], 2),
        _ => {}
    }
    let body = t.strip_prefix(['+', '-']).unwrap_or(t);
    if body == "Infinity" {
        return if t.starts_with('-') { f64::NEG_INFINITY } else { f64::INFINITY };
    }
    // Rust also reads "inf" and "nan", which JavaScript does not
    if !body.bytes().all(|b| b.is_ascii_digit() || matches!(b, b'.' | b'e' | b'E' | b'+' | b'-')) {
        return f64::NAN;
    }
    t.parse().unwrap_or(f64::NAN)
}

/// A string's length in UTF-16 units, as JavaScript counts it.
pub fn js_len(s: &str) -> usize {
    s.encode_utf16().count()
}

/// JavaScript's `slice` in UTF-16 units: negative positions count from the end, and a cut through a surrogate pair
/// prints as U+FFFD, as Node writes it.
pub fn js_slice(s: &str, start: isize, end: Option<isize>) -> String {
    let u: Vec<u16> = s.encode_utf16().collect();
    let len = u.len() as isize;
    let at = |i: isize| (if i < 0 { (len + i).max(0) } else { i.min(len) }) as usize;
    let (a, b) = (at(start), end.map_or(u.len(), at));
    if a >= b {
        return String::new();
    }
    String::from_utf16_lossy(&u[a..b])
}

/// JavaScript's `padStart` with spaces.
pub fn pad_start(s: &str, n: usize) -> String {
    format!("{}{s}", " ".repeat(n.saturating_sub(js_len(s))))
}

/// JavaScript's `padEnd` with spaces.
pub fn pad_end(s: &str, n: usize) -> String {
    format!("{s}{}", " ".repeat(n.saturating_sub(js_len(s))))
}

/// `JSON.stringify(v, null, 2)`: two-space indents and numbers written the way JavaScript writes them (50, not 50.0).
pub fn json<T: Serialize + ?Sized>(v: &T) -> String {
    let mut buf = Vec::new();
    let mut ser = serde_json::Serializer::with_formatter(&mut buf, JsFormatter(serde_json::ser::PrettyFormatter::new()));
    match v.serialize(&mut ser) {
        Ok(()) => String::from_utf8(buf).unwrap_or_default(),
        Err(_) => "null".into(),
    }
}

struct JsFormatter<'a>(serde_json::ser::PrettyFormatter<'a>);

impl serde_json::ser::Formatter for JsFormatter<'_> {
    fn write_f64<W: ?Sized + io::Write>(&mut self, w: &mut W, v: f64) -> io::Result<()> {
        w.write_all(number(v).as_bytes())
    }
    fn write_f32<W: ?Sized + io::Write>(&mut self, w: &mut W, v: f32) -> io::Result<()> {
        w.write_all(number(f64::from(v)).as_bytes())
    }
    fn begin_array<W: ?Sized + io::Write>(&mut self, w: &mut W) -> io::Result<()> {
        self.0.begin_array(w)
    }
    fn end_array<W: ?Sized + io::Write>(&mut self, w: &mut W) -> io::Result<()> {
        self.0.end_array(w)
    }
    fn begin_array_value<W: ?Sized + io::Write>(&mut self, w: &mut W, first: bool) -> io::Result<()> {
        self.0.begin_array_value(w, first)
    }
    fn end_array_value<W: ?Sized + io::Write>(&mut self, w: &mut W) -> io::Result<()> {
        self.0.end_array_value(w)
    }
    fn begin_object<W: ?Sized + io::Write>(&mut self, w: &mut W) -> io::Result<()> {
        self.0.begin_object(w)
    }
    fn end_object<W: ?Sized + io::Write>(&mut self, w: &mut W) -> io::Result<()> {
        self.0.end_object(w)
    }
    fn begin_object_key<W: ?Sized + io::Write>(&mut self, w: &mut W, first: bool) -> io::Result<()> {
        self.0.begin_object_key(w, first)
    }
    fn begin_object_value<W: ?Sized + io::Write>(&mut self, w: &mut W) -> io::Result<()> {
        self.0.begin_object_value(w)
    }
    fn end_object_value<W: ?Sized + io::Write>(&mut self, w: &mut W) -> io::Result<()> {
        self.0.end_object_value(w)
    }
}

// The fewest digits that read back as |v|, and how many of them sit before the point. Rust's {:e} finds them, but when
// |v| lies exactly halfway between two such candidates it takes the upper one and JavaScript takes the even one. Such a
// tie needs 16 digits or more, or a subnormal.
fn shortest(v: f64) -> (Vec<u8>, i64) {
    let e = format!("{:e}", v.abs());
    let (mant, exp) = e.split_once('e').unwrap_or((&e, "0"));
    let mut digits: Vec<u8> = mant.bytes().filter(|b| *b != b'.').collect();
    let (n, k) = (exp.parse::<i64>().unwrap_or(0) + 1, digits.len());
    let odd = digits.last().is_some_and(|d| d % 2 == 1);
    if odd && (k >= 16 || v.abs() < f64::MIN_POSITIVE) {
        let (int, frac) = exact(v);
        let all: Vec<u8> = int.bytes().chain(frac.bytes()).collect();
        if let (Some(a), Some(b)) = (all.iter().position(|d| *d != b'0'), all.iter().rposition(|d| *d != b'0')) {
            let sig = &all[a..=b];
            let mut lower = digits.clone();
            lower[k - 1] -= 1;
            let reads_back = || format!("{}e{}", String::from_utf8_lossy(&lower), n - k as i64).parse::<f64>() == Ok(v.abs());
            if sig.len() == k + 1 && sig[k] == b'5' && sig[..k] == lower[..] && reads_back() {
                digits = lower;
            }
        }
    }
    (digits, n)
}

// The exact decimal digits of |v|, split at the point. Every double ends within 1,074 places, so 1,100 never rounds.
fn exact(v: f64) -> (String, String) {
    let s = format!("{:.1100}", v.abs());
    let (int, frac) = s.split_once('.').unwrap_or((&s, ""));
    (int.to_string(), frac.to_string())
}

// Adds one in the last place of a digit string; true when it carried into a new leading digit.
fn bump(d: &mut Vec<u8>) -> bool {
    for b in d.iter_mut().rev() {
        if *b == b'9' {
            *b = b'0';
        } else {
            *b += 1;
            return false;
        }
    }
    d.insert(0, b'1');
    true
}

#[cfg(test)]
mod tests {
    use super::*;

    // expected values printed by Node 26 for the same inputs
    #[test]
    fn usd_like_the_typescript_cli() {
        assert_eq!(usd(None), "—");
        assert_eq!(usd(0.0), "$0");
        assert_eq!(usd(1234.5), "$1.2K");
        assert_eq!(usd(2.5e9), "$2.50B");
        assert_eq!(usd(-811.84), "-$811.84");
        assert_eq!(usd(0.000012345), "$0.0000123");
        assert_eq!(usd(f64::NAN), "—");
        assert_eq!(signed(677.33), "+$677.33");
        assert_eq!(signed(-0.5), "-$0.500");
        assert_eq!(pct(12.25, 1), "+12.3%");
        assert_eq!(pct(-3.0, 1), "-3.0%");
    }

    #[test]
    fn rounding_matches_javascript() {
        assert_eq!(fixed(0.5, 0), "1");
        assert_eq!(fixed(2.5, 0), "3");
        assert_eq!(fixed(0.125, 2), "0.13");
        assert_eq!(fixed(1.005, 2), "1.00");
        assert_eq!(fixed(0.015, 2), "0.01");
        assert_eq!(fixed(-0.001, 2), "-0.00");
        assert_eq!(fixed(1e21, 2), "1e+21");
        assert_eq!(precision(0.0000045, 2), "0.0000045");
        assert_eq!(precision(4.5e-7, 2), "4.5e-7");
        assert_eq!(precision(123.456, 2), "1.2e+2");
        assert_eq!(precision(9.96, 2), "10");
        assert_eq!(precision(0.25, 1), "0.3");
        assert_eq!(precision(0.35, 1), "0.3");
        assert_eq!(precision(0.000125, 2), "0.00013");
        assert_eq!(precision(-1.5, 1), "-2");
        assert_eq!(precision(0.0, 3), "0.00");
    }

    #[test]
    fn numbers_print_like_string_of_v() {
        assert_eq!(number(50.0), "50");
        assert_eq!(number(0.1 + 0.2), "0.30000000000000004");
        assert_eq!(number(1797180000000.0), "1797180000000");
        assert_eq!(number(1e21), "1e+21");
        assert_eq!(number(1e-7), "1e-7");
        assert_eq!(number(0.000015), "0.000015");
        assert_eq!(number(-0.0), "0");
        assert_eq!(number(1.7976931348623157e308), "1.7976931348623157e+308");
        // exactly halfway between two shortest forms: JavaScript keeps the even digit
        assert_eq!(number(694874979322776.25), "694874979322776.2");
        assert_eq!(number(-224795205984264.625), "-224795205984264.62");
        assert_eq!(grouped(694874979322776.25, 6), "694,874,979,322,776.2");
    }

    #[test]
    fn counts_group_like_en_us() {
        assert_eq!(count(3690.0), "3,690");
        assert_eq!(count(2.5), "3");
        assert_eq!(count(-2.5), "-2");
        assert_eq!(count(-0.2), "-0");
        assert_eq!(grouped(1.0000015, 6), "1.000002");
        assert_eq!(grouped(999999.9999995, 6), "1,000,000");
        assert_eq!(grouped(35123.456789123, 6), "35,123.456789");
        assert_eq!(grouped(2f64.powi(70), 0), "1,180,591,620,717,411,300,000");
        assert_eq!(plural(1.0, "trade"), "1 trade");
        assert_eq!(plural(3690.0, "trade"), "3,690 trades");
    }

    #[test]
    fn text_counts_utf16_units() {
        assert_eq!(short(Some("GKfQYJPCF4a51QzHsvtBsyjisYtMRYQAbVvR9bnYpump")), "GKfQ…pump");
        assert_eq!(short(Some("")), "—");
        assert_eq!(short(Some("abc")), "abc");
        assert_eq!(js_len("🐸PEPE"), 6);
        assert_eq!(js_slice("🐸PEPE", 0, Some(1)), "\u{fffd}");
        assert_eq!(pad_start("$0.010", 10), "    $0.010");
        assert_eq!(pad_end("🐸", 4), "🐸  ");
    }

    #[test]
    fn clock_reads_utc() {
        assert_eq!(clock(1797180000000), "2026-12-13 16:40:00 UTC");
        assert_eq!(clock(-1), "1969-12-31 23:59:59 UTC");
        assert_eq!(clock(951782400000), "2000-02-29 00:00:00 UTC");
    }

    #[test]
    fn number_of_reads_like_javascript() {
        assert_eq!(number_of(" 12 "), 12.0);
        assert_eq!(number_of(""), 0.0);
        assert_eq!(number_of("0x10"), 16.0);
        assert_eq!(number_of("0.01"), 0.01);
        assert!(number_of("inf").is_nan());
        assert!(number_of("12px").is_nan());
        assert_eq!(number_of("-Infinity"), f64::NEG_INFINITY);
    }

    #[test]
    fn json_writes_numbers_like_javascript() {
        let v = serde_json::json!({ "a": 50.0, "b": [], "c": { "d": null }, "e": 1e-7 });
        assert_eq!(json(&v), "{\n  \"a\": 50,\n  \"b\": [],\n  \"c\": {\n    \"d\": null\n  },\n  \"e\": 1e-7\n}");
    }
}
