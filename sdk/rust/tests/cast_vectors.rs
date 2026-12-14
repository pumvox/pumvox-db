// The cast engine against the reference answers in spec/cast-vectors.json (the engine the site runs).
use pumvox::{cast_of, roles_of, Trade};
use serde::de::{Deserializer, MapAccess, Visitor};
use serde::Deserialize;
use serde_json::Value;
use std::fmt;

fn vectors() -> Vectors {
    let path = concat!(env!("CARGO_MANIFEST_DIR"), "/../../spec/cast-vectors.json");
    serde_json::from_str(&std::fs::read_to_string(path).expect("spec/cast-vectors.json is there")).expect("spec/cast-vectors.json reads")
}

#[derive(Deserialize)]
struct Vectors {
    cases: Vec<Case>,
}

#[derive(Deserialize)]
struct Case {
    name: String,
    options: Options,
    trades: Vec<Trade>,
    cast: Value,
    roles: Ordered,
}

#[derive(Deserialize, Default)]
#[serde(default, rename_all = "camelCase")]
struct Options {
    dev: Option<String>,
    from_start: bool,
}

// The roles object read in file order, so the test also checks that roles come in insertion order.
struct Ordered(Vec<(String, String)>);

impl<'de> Deserialize<'de> for Ordered {
    fn deserialize<D: Deserializer<'de>>(d: D) -> Result<Self, D::Error> {
        struct Pairs;
        impl<'de> Visitor<'de> for Pairs {
            type Value = Ordered;
            fn expecting(&self, f: &mut fmt::Formatter) -> fmt::Result {
                f.write_str("an object of wallet to role")
            }
            fn visit_map<A: MapAccess<'de>>(self, mut map: A) -> Result<Ordered, A::Error> {
                let mut out = Vec::new();
                while let Some(pair) = map.next_entry::<String, String>()? {
                    out.push(pair);
                }
                Ok(Ordered(out))
            }
        }
        d.deserialize_map(Pairs)
    }
}

// Numbers within a relative 1e-9, nulls equal only to nulls, and the same keys on both sides.
fn same(got: &Value, want: &Value, path: &str) {
    match (got, want) {
        (Value::Number(g), Value::Number(w)) => {
            let (g, w) = (g.as_f64().unwrap(), w.as_f64().unwrap());
            assert!((g - w).abs() <= 1e-9 * w.abs(), "{path}: {g} != {w}");
        }
        (Value::Object(g), Value::Object(w)) => {
            let (mut gk, mut wk): (Vec<&String>, Vec<&String>) = (g.keys().collect(), w.keys().collect());
            gk.sort();
            wk.sort();
            assert_eq!(gk, wk, "{path}: keys differ");
            for (k, v) in w {
                same(&g[k], v, &format!("{path}.{k}"));
            }
        }
        (Value::Array(g), Value::Array(w)) => {
            assert_eq!(g.len(), w.len(), "{path}: length differs");
            for (i, (a, b)) in g.iter().zip(w).enumerate() {
                same(a, b, &format!("{path}[{i}]"));
            }
        }
        _ => assert_eq!(got, want, "{path}"),
    }
}

#[test]
fn every_vector_gives_the_reference_cast_and_roles() {
    let vectors = vectors();
    assert!(!vectors.cases.is_empty());
    for c in &vectors.cases {
        let cast = cast_of(&c.trades, c.options.dev.as_deref(), c.options.from_start);
        same(&serde_json::to_value(&cast).unwrap(), &c.cast, &format!("{}: cast", c.name));
        let roles: Vec<(String, String)> = cast.as_ref().map(roles_of).unwrap_or_default().into_iter().map(|(w, r)| (w, r.to_string())).collect();
        assert_eq!(roles, c.roles.0, "{}: roles", c.name);
    }
}

#[test]
fn trade_order_does_not_change_the_cast() {
    let vectors = vectors();
    for c in vectors.cases.iter().filter(|c| !c.trades.is_empty()) {
        let mut reversed = c.trades.clone();
        reversed.reverse();
        let (a, b) = (cast_of(&c.trades, c.options.dev.as_deref(), c.options.from_start), cast_of(&reversed, c.options.dev.as_deref(), c.options.from_start));
        // trades that share a timestamp would swap places; the vectors have none
        assert_eq!(a, b, "{}", c.name);
    }
}
