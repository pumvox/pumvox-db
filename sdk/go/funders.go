package pumvox

// Who funded the top holders: Pumvox reads the largest holders of a coin with the wallet that first sent each one SOL,
// leaves out the curve and pool accounts, takes the top 50 and groups holders that share a funder into clusters.

import (
	"math"
	"sort"
)

// PeopleLimit is how many holders PeopleOf and ClustersOf keep when the limit is zero.
const PeopleLimit = 50

// Cluster is holders that share a funder: its rank n (1 is the biggest share), the holders, how many and their
// summed share of supply in percent.
type Cluster struct {
	Funder  string   `json:"funder"`
	N       int      `json:"n"`
	Holders []Holder `json:"holders"`
	Size    int      `json:"size"`
	Pct     float64  `json:"pct"`
}

// PeopleOf is the holders a person could be behind: the top limit once the curve, pool and program accounts are left
// out. A limit of zero or less keeps PeopleLimit.
func PeopleOf(holders []Holder, limit int) []Holder {
	if limit <= 0 {
		limit = PeopleLimit
	}
	people := []Holder{}
	for _, h := range holders {
		if len(people) == limit {
			break
		}
		if !h.Pool {
			people = append(people, h)
		}
	}
	return people
}

// ClustersOf is holders that share a funder, biggest share first; equal shares keep the order their funder first
// appears. A shared funder can be one person or an exchange paying out a crowd. limit is as in PeopleOf.
func ClustersOf(holders []Holder, limit int) []Cluster {
	var funders []string
	by := map[string][]Holder{}
	for _, h := range PeopleOf(holders, limit) {
		if h.Funder == nil || *h.Funder == "" {
			continue
		}
		f := *h.Funder
		if _, ok := by[f]; !ok {
			funders = append(funders, f)
		}
		by[f] = append(by[f], h)
	}
	share := func(hs []Holder) float64 {
		t := 0.0
		for _, h := range hs {
			if h.Pct != nil && !math.IsNaN(*h.Pct) { // NaN counts as nothing, like `h.pct || 0`
				t += *h.Pct
			}
		}
		return t
	}
	clusters := []Cluster{}
	for _, f := range funders {
		if hs := by[f]; len(hs) > 1 {
			clusters = append(clusters, Cluster{Funder: f, Holders: hs, Size: len(hs), Pct: share(hs)})
		}
	}
	sort.SliceStable(clusters, func(i, j int) bool { return clusters[i].Pct > clusters[j].Pct })
	for i := range clusters {
		clusters[i].N = i + 1
	}
	return clusters
}
