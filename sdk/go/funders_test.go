package pumvox

import (
	"encoding/json"
	"reflect"
	"testing"
)

// fundersCase is a holder list and what the TypeScript peopleOf and clustersOf return for it: pool accounts left out,
// a null funder, an empty funder, a null share, two clusters with equal shares and 60 people so the limit of 50 bites.
const fundersCase = `{"holders":[{"address":"POOL1","amount":1000,"pct":40,"sol":null,"tags":["Pump.fun AMM pool"],"categories":[],"funder":"F0","fundedAt":null,"pool":true},{"address":"A1","amount":1000,"pct":5,"sol":null,"tags":[],"categories":[],"funder":"FA","fundedAt":null,"pool":false},{"address":"B1","amount":1000,"pct":3,"sol":null,"tags":[],"categories":[],"funder":"FB","fundedAt":null,"pool":false},{"address":"A2","amount":1000,"pct":4,"sol":null,"tags":[],"categories":[],"funder":"FA","fundedAt":null,"pool":false},{"address":"C1","amount":1000,"pct":2,"sol":null,"tags":[],"categories":[],"funder":"FC","fundedAt":null,"pool":false},{"address":"B2","amount":1000,"pct":6,"sol":null,"tags":[],"categories":[],"funder":"FB","fundedAt":null,"pool":false},{"address":"N1","amount":1000,"pct":1,"sol":null,"tags":[],"categories":[],"funder":null,"fundedAt":null,"pool":false},{"address":"E1","amount":1000,"pct":1,"sol":null,"tags":[],"categories":[],"funder":"","fundedAt":null,"pool":false},{"address":"C2","amount":1000,"pct":null,"sol":null,"tags":[],"categories":[],"funder":"FC","fundedAt":null,"pool":false},{"address":"D1","amount":1000,"pct":2,"sol":null,"tags":[],"categories":[],"funder":"FD","fundedAt":null,"pool":false},{"address":"D2","amount":1000,"pct":0,"sol":null,"tags":[],"categories":[],"funder":"FD","fundedAt":null,"pool":false},{"address":"POOL2","amount":1000,"pct":9,"sol":null,"tags":["Pump.fun AMM pool"],"categories":[],"funder":"FA","fundedAt":null,"pool":true},{"address":"P0","amount":1000,"pct":0.1,"sol":null,"tags":[],"categories":[],"funder":"S0","fundedAt":null,"pool":false},{"address":"P1","amount":1000,"pct":0.1,"sol":null,"tags":[],"categories":[],"funder":"S1","fundedAt":null,"pool":false},{"address":"P2","amount":1000,"pct":0.1,"sol":null,"tags":[],"categories":[],"funder":"S2","fundedAt":null,"pool":false},{"address":"P3","amount":1000,"pct":0.1,"sol":null,"tags":[],"categories":[],"funder":"S3","fundedAt":null,"pool":false},{"address":"P4","amount":1000,"pct":0.1,"sol":null,"tags":[],"categories":[],"funder":"S4","fundedAt":null,"pool":false},{"address":"P5","amount":1000,"pct":0.1,"sol":null,"tags":[],"categories":[],"funder":"S5","fundedAt":null,"pool":false},{"address":"P6","amount":1000,"pct":0.1,"sol":null,"tags":[],"categories":[],"funder":"S6","fundedAt":null,"pool":false},{"address":"P7","amount":1000,"pct":0.1,"sol":null,"tags":[],"categories":[],"funder":"S7","fundedAt":null,"pool":false},{"address":"P8","amount":1000,"pct":0.1,"sol":null,"tags":[],"categories":[],"funder":"S8","fundedAt":null,"pool":false},{"address":"P9","amount":1000,"pct":0.1,"sol":null,"tags":[],"categories":[],"funder":"S9","fundedAt":null,"pool":false},{"address":"P10","amount":1000,"pct":0.1,"sol":null,"tags":[],"categories":[],"funder":"S10","fundedAt":null,"pool":false},{"address":"P11","amount":1000,"pct":0.1,"sol":null,"tags":[],"categories":[],"funder":"S11","fundedAt":null,"pool":false},{"address":"P12","amount":1000,"pct":0.1,"sol":null,"tags":[],"categories":[],"funder":"S12","fundedAt":null,"pool":false},{"address":"P13","amount":1000,"pct":0.1,"sol":null,"tags":[],"categories":[],"funder":"S13","fundedAt":null,"pool":false},{"address":"P14","amount":1000,"pct":0.1,"sol":null,"tags":[],"categories":[],"funder":"S14","fundedAt":null,"pool":false},{"address":"P15","amount":1000,"pct":0.1,"sol":null,"tags":[],"categories":[],"funder":"S15","fundedAt":null,"pool":false},{"address":"P16","amount":1000,"pct":0.1,"sol":null,"tags":[],"categories":[],"funder":"S16","fundedAt":null,"pool":false},{"address":"P17","amount":1000,"pct":0.1,"sol":null,"tags":[],"categories":[],"funder":"S17","fundedAt":null,"pool":false},{"address":"P18","amount":1000,"pct":0.1,"sol":null,"tags":[],"categories":[],"funder":"S18","fundedAt":null,"pool":false},{"address":"P19","amount":1000,"pct":0.1,"sol":null,"tags":[],"categories":[],"funder":"S19","fundedAt":null,"pool":false},{"address":"P20","amount":1000,"pct":0.1,"sol":null,"tags":[],"categories":[],"funder":"S20","fundedAt":null,"pool":false},{"address":"P21","amount":1000,"pct":0.1,"sol":null,"tags":[],"categories":[],"funder":"S21","fundedAt":null,"pool":false},{"address":"P22","amount":1000,"pct":0.1,"sol":null,"tags":[],"categories":[],"funder":"S22","fundedAt":null,"pool":false},{"address":"P23","amount":1000,"pct":0.1,"sol":null,"tags":[],"categories":[],"funder":"S23","fundedAt":null,"pool":false},{"address":"P24","amount":1000,"pct":0.1,"sol":null,"tags":[],"categories":[],"funder":"S24","fundedAt":null,"pool":false},{"address":"P25","amount":1000,"pct":0.1,"sol":null,"tags":[],"categories":[],"funder":"S25","fundedAt":null,"pool":false},{"address":"P26","amount":1000,"pct":0.1,"sol":null,"tags":[],"categories":[],"funder":"S26","fundedAt":null,"pool":false},{"address":"P27","amount":1000,"pct":0.1,"sol":null,"tags":[],"categories":[],"funder":"S27","fundedAt":null,"pool":false},{"address":"P28","amount":1000,"pct":0.1,"sol":null,"tags":[],"categories":[],"funder":"S28","fundedAt":null,"pool":false},{"address":"P29","amount":1000,"pct":0.1,"sol":null,"tags":[],"categories":[],"funder":"S29","fundedAt":null,"pool":false},{"address":"P30","amount":1000,"pct":0.1,"sol":null,"tags":[],"categories":[],"funder":"S30","fundedAt":null,"pool":false},{"address":"P31","amount":1000,"pct":0.1,"sol":null,"tags":[],"categories":[],"funder":"S31","fundedAt":null,"pool":false},{"address":"P32","amount":1000,"pct":0.1,"sol":null,"tags":[],"categories":[],"funder":"S32","fundedAt":null,"pool":false},{"address":"P33","amount":1000,"pct":0.1,"sol":null,"tags":[],"categories":[],"funder":"S33","fundedAt":null,"pool":false},{"address":"P34","amount":1000,"pct":0.1,"sol":null,"tags":[],"categories":[],"funder":"S34","fundedAt":null,"pool":false},{"address":"P35","amount":1000,"pct":0.1,"sol":null,"tags":[],"categories":[],"funder":"S35","fundedAt":null,"pool":false},{"address":"P36","amount":1000,"pct":0.1,"sol":null,"tags":[],"categories":[],"funder":"S36","fundedAt":null,"pool":false},{"address":"P37","amount":1000,"pct":0.1,"sol":null,"tags":[],"categories":[],"funder":"S37","fundedAt":null,"pool":false},{"address":"P38","amount":1000,"pct":0.1,"sol":null,"tags":[],"categories":[],"funder":"S38","fundedAt":null,"pool":false},{"address":"P39","amount":1000,"pct":0.1,"sol":null,"tags":[],"categories":[],"funder":"S39","fundedAt":null,"pool":false},{"address":"P40","amount":1000,"pct":0.1,"sol":null,"tags":[],"categories":[],"funder":"S40","fundedAt":null,"pool":false},{"address":"P41","amount":1000,"pct":0.1,"sol":null,"tags":[],"categories":[],"funder":"S41","fundedAt":null,"pool":false},{"address":"P42","amount":1000,"pct":0.1,"sol":null,"tags":[],"categories":[],"funder":"S42","fundedAt":null,"pool":false},{"address":"P43","amount":1000,"pct":0.1,"sol":null,"tags":[],"categories":[],"funder":"S43","fundedAt":null,"pool":false},{"address":"P44","amount":1000,"pct":0.1,"sol":null,"tags":[],"categories":[],"funder":"LATE","fundedAt":null,"pool":false},{"address":"P45","amount":1000,"pct":0.1,"sol":null,"tags":[],"categories":[],"funder":"LATE","fundedAt":null,"pool":false},{"address":"P46","amount":1000,"pct":0.1,"sol":null,"tags":[],"categories":[],"funder":"LATE","fundedAt":null,"pool":false},{"address":"P47","amount":1000,"pct":0.1,"sol":null,"tags":[],"categories":[],"funder":"LATE","fundedAt":null,"pool":false}],"people50":["A1","B1","A2","C1","B2","N1","E1","C2","D1","D2","P0","P1","P2","P3","P4","P5","P6","P7","P8","P9","P10","P11","P12","P13","P14","P15","P16","P17","P18","P19","P20","P21","P22","P23","P24","P25","P26","P27","P28","P29","P30","P31","P32","P33","P34","P35","P36","P37","P38","P39"],"people3":["A1","B1","A2"],"clusters50":[{"funder":"FA","n":1,"size":2,"pct":9,"holders":["A1","A2"]},{"funder":"FB","n":2,"size":2,"pct":9,"holders":["B1","B2"]},{"funder":"FC","n":3,"size":2,"pct":2,"holders":["C1","C2"]},{"funder":"FD","n":4,"size":2,"pct":2,"holders":["D1","D2"]}],"clusters60":[{"funder":"FA","n":1,"size":2,"pct":9,"holders":["A1","A2"]},{"funder":"FB","n":2,"size":2,"pct":9,"holders":["B1","B2"]},{"funder":"FC","n":3,"size":2,"pct":2,"holders":["C1","C2"]},{"funder":"FD","n":4,"size":2,"pct":2,"holders":["D1","D2"]},{"funder":"LATE","n":5,"size":4,"pct":0.4,"holders":["P44","P45","P46","P47"]}]}`

type clusterView struct {
	Funder  string   `json:"funder"`
	N       int      `json:"n"`
	Size    int      `json:"size"`
	Pct     float64  `json:"pct"`
	Holders []string `json:"holders"`
}

func viewOf(cs []Cluster) []clusterView {
	v := []clusterView{}
	for _, c := range cs {
		cv := clusterView{Funder: c.Funder, N: c.N, Size: c.Size, Pct: c.Pct, Holders: []string{}}
		for _, h := range c.Holders {
			cv.Holders = append(cv.Holders, h.Address)
		}
		v = append(v, cv)
	}
	return v
}

func addresses(hs []Holder) []string {
	a := []string{}
	for _, h := range hs {
		a = append(a, h.Address)
	}
	return a
}

func TestFunders(t *testing.T) {
	var c struct {
		Holders    []Holder      `json:"holders"`
		People50   []string      `json:"people50"`
		People3    []string      `json:"people3"`
		Clusters50 []clusterView `json:"clusters50"`
		Clusters60 []clusterView `json:"clusters60"`
	}
	if err := json.Unmarshal([]byte(fundersCase), &c); err != nil {
		t.Fatal(err)
	}
	if got := addresses(PeopleOf(c.Holders, 0)); !reflect.DeepEqual(got, c.People50) {
		t.Errorf("PeopleOf(holders, 0) = %v\nwant %v", got, c.People50)
	}
	if got := addresses(PeopleOf(c.Holders, 3)); !reflect.DeepEqual(got, c.People3) {
		t.Errorf("PeopleOf(holders, 3) = %v, want %v", got, c.People3)
	}
	if got := viewOf(ClustersOf(c.Holders, 0)); !reflect.DeepEqual(got, c.Clusters50) {
		t.Errorf("ClustersOf(holders, 0) = %+v\nwant %+v", got, c.Clusters50)
	}
	if got := viewOf(ClustersOf(c.Holders, 60)); !reflect.DeepEqual(got, c.Clusters60) {
		t.Errorf("ClustersOf(holders, 60) = %+v\nwant %+v", got, c.Clusters60)
	}
}

func TestFundersEmpty(t *testing.T) {
	// no shared funder is an empty list, which marshals as [] like the TypeScript array
	b, err := json.Marshal(ClustersOf([]Holder{{Address: "x"}}, 0))
	if err != nil || string(b) != "[]" {
		t.Errorf("ClustersOf with no clusters marshals as %s (%v), want []", b, err)
	}
}
