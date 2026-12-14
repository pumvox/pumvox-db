//! Who funded the top holders: Pumvox reads the largest holders of a coin with the wallet that first sent each one SOL,
//! leaves out the curve and pool accounts, takes the top 50 and groups holders that share a funder into clusters.
use crate::types::Holder;
use serde::{Deserialize, Serialize};
use std::collections::HashMap;

/// How many holders the site counts once the curve and pool accounts are left out.
pub const TOP_HOLDERS: usize = 50;

/// Holders that share one funder. `n` numbers the clusters from 1, biggest share first; `pct` is their share of supply.
#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct Cluster {
    pub funder: String,
    pub n: usize,
    pub holders: Vec<Holder>,
    pub size: usize,
    pub pct: f64,
}

/// The holders a person could be behind: the top `limit` once the curve, pool and program accounts are left out.
pub fn people_of(holders: &[Holder], limit: usize) -> Vec<&Holder> {
    holders.iter().filter(|h| !h.pool).take(limit).collect()
}

/// Holders that share a funder, biggest share first. A shared funder can be one person or an exchange paying out a
/// crowd.
pub fn clusters_of(holders: &[Holder], limit: usize) -> Vec<Cluster> {
    let mut by: Vec<(String, Vec<Holder>)> = Vec::new();
    let mut at: HashMap<&str, usize> = HashMap::new();
    for h in people_of(holders, limit) {
        let Some(f) = h.funder.as_deref().filter(|f| !f.is_empty()) else { continue };
        match at.get(f) {
            Some(&i) => by[i].1.push(h.clone()),
            None => {
                at.insert(f, by.len());
                by.push((f.to_string(), vec![h.clone()]));
            }
        }
    }
    let share = |hs: &[Holder]| hs.iter().fold(0.0, |t, h| t + h.pct.filter(|p| !p.is_nan()).unwrap_or(0.0));
    let mut list: Vec<(String, Vec<Holder>, f64)> = by
        .into_iter()
        .filter(|(_, hs)| hs.len() > 1)
        .map(|(f, hs)| {
            let s = share(&hs);
            (f, hs, s)
        })
        .collect();
    // stable: clusters with the same share keep the order their funders first appear in
    list.sort_by(|a, b| b.2.total_cmp(&a.2));
    list.into_iter().enumerate().map(|(i, (funder, holders, pct))| Cluster { funder, n: i + 1, size: holders.len(), holders, pct }).collect()
}

#[cfg(test)]
mod tests {
    use super::*;

    fn h(address: &str, pct: f64, funder: Option<&str>, pool: bool) -> Holder {
        Holder { address: address.into(), amount: pct * 1e7, pct: Some(pct), funder: funder.map(Into::into), pool, ..Default::default() }
    }

    #[test]
    fn pool_accounts_are_left_out_and_clusters_need_two_holders() {
        let list = vec![
            h("curve", 30.0, None, true),
            h("a", 5.0, Some("F1"), false),
            h("b", 4.0, Some("F1"), false),
            h("c", 3.0, Some("F2"), false),
            h("d", 2.0, Some("F3"), false),
            h("e", 2.0, Some("F3"), false),
            h("f", 1.0, Some("F3"), false),
        ];
        assert_eq!(people_of(&list, TOP_HOLDERS).len(), 6);
        let c = clusters_of(&list, TOP_HOLDERS);
        let got: Vec<(&str, usize, f64, usize)> = c.iter().map(|x| (x.funder.as_str(), x.size, (x.pct * 100.0).round() / 100.0, x.n)).collect();
        assert_eq!(got, vec![("F1", 2, 9.0, 1), ("F3", 3, 5.0, 2)]);
        let names: Vec<&str> = c[1].holders.iter().map(|x| x.address.as_str()).collect();
        assert_eq!(names, vec!["d", "e", "f"]);
    }

    #[test]
    fn only_the_top_50_people_count() {
        let list: Vec<Holder> = (0..60).map(|i| h(&format!("w{i}"), 1.0, if i >= 49 { Some("LATE") } else { None }, false)).collect();
        assert!(clusters_of(&list, TOP_HOLDERS).is_empty());
    }

    #[test]
    fn equal_shares_keep_first_appearance_order() {
        let list = vec![h("a", 1.0, Some("X"), false), h("b", 1.0, Some("Y"), false), h("c", 1.0, Some("Y"), false), h("d", 1.0, Some("X"), false)];
        let order: Vec<String> = clusters_of(&list, TOP_HOLDERS).into_iter().map(|c| c.funder).collect();
        assert_eq!(order, vec!["X", "Y"]);
    }
}
