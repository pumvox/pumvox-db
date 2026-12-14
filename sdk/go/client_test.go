package pumvox

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"
)

// waits records the pauses between attempts instead of sleeping, so the retry rules are checked without slow tests.
func waits(t *testing.T) *[]time.Duration {
	t.Helper()
	var got []time.Duration
	old := wait
	wait = func(ctx context.Context, d time.Duration) error {
		got = append(got, d)
		return ctx.Err()
	}
	t.Cleanup(func() { wait = old })
	return &got
}

// api is a test server that records each request and answers with the handler.
type api struct {
	*httptest.Server
	mu   sync.Mutex
	reqs []*http.Request
}

func serve(t *testing.T, h func(w http.ResponseWriter, r *http.Request, n int)) *api {
	t.Helper()
	a := &api{}
	a.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		a.mu.Lock()
		a.reqs = append(a.reqs, r.Clone(context.Background()))
		n := len(a.reqs)
		a.mu.Unlock()
		h(w, r, n)
	}))
	t.Cleanup(a.Close)
	return a
}

// req is the i-th request as it arrived.
func (a *api) req(i int) *http.Request {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.reqs[i]
}

func (a *api) count() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return len(a.reqs)
}

func reply(w http.ResponseWriter, status int, body string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	fmt.Fprint(w, body)
}

func TestGetSendsKeyAndQuery(t *testing.T) {
	srv := serve(t, func(w http.ResponseWriter, r *http.Request, _ int) {
		reply(w, 200, `{"mint":"M1","name":"Maro","symbol":"MARO","icon":null,"price":0.00012,"mcap":120000,"holders":512,`+
			`"createdAt":1797180000000,"bonded":true,"curve":null,"change":{"m5":null,"h1":1.5,"h6":null,"h24":-12.25},`+
			`"volume":{"m5":null,"h1":null,"h24":45000},"audit":{"mintOff":true,"freezeOff":null,"top10":18.5,"iconReused":false},`+
			`"dev":"D1","socials":{"x":null}}`)
	})
	c, err := New(WithBase(srv.URL+"//"), WithKey("vx_test")).Coin(context.Background(), "M1")
	if err != nil {
		t.Fatal(err)
	}
	r := srv.req(0)
	if r.URL.Path != "/api/films" || r.URL.Query().Get("action") != "coin" || r.URL.Query().Get("mint") != "M1" {
		t.Errorf("request %s, want /api/films?action=coin&mint=M1", r.URL)
	}
	if got := r.Header.Get("Authorization"); got != "Bearer vx_test" {
		t.Errorf("Authorization %q, want Bearer vx_test", got)
	}
	if got := r.Header.Get("Accept"); got != "application/json" {
		t.Errorf("Accept %q", got)
	}
	if c.Symbol != "MARO" || *c.Price != 0.00012 || c.Icon != nil || c.Change.M5 != nil || *c.Change.H24 != -12.25 ||
		*c.Audit.MintOff != true || c.Audit.FreezeOff != nil || *c.CreatedAt != 1797180000000 || *c.Dev != "D1" {
		t.Errorf("decoded coin %+v", c)
	}
}

func TestEnvAndOptions(t *testing.T) {
	srv := serve(t, func(w http.ResponseWriter, r *http.Request, _ int) { reply(w, 200, `{"usd":182.5}`) })
	t.Setenv("PUMVOX_API", srv.URL+"/")
	t.Setenv("PUMVOX_KEY", "vx_env")
	px := New()
	if px.Base() != srv.URL || px.Key() != "vx_env" {
		t.Fatalf("New() read base %q key %q from the environment", px.Base(), px.Key())
	}
	usd, err := px.Sol(context.Background())
	if err != nil || usd == nil || *usd != 182.5 {
		t.Fatalf("Sol = %v, %v", usd, err)
	}
	if got := srv.req(0).Header.Get("Authorization"); got != "Bearer vx_env" {
		t.Errorf("Authorization %q, want the PUMVOX_KEY", got)
	}
	// an empty key replaces PUMVOX_KEY and sends none; an empty base keeps the environment's
	if _, err := New(WithKey(""), WithBase("")).Sol(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := srv.req(1).Header.Get("Authorization"); got != "" {
		t.Errorf("Authorization %q, want none", got)
	}
	t.Setenv("PUMVOX_API", "")
	if got := New().Base(); got != DefaultBase {
		t.Errorf("default base %q", got)
	}
}

func TestRetries(t *testing.T) {
	got := waits(t)
	srv := serve(t, func(w http.ResponseWriter, r *http.Request, n int) {
		switch n {
		case 1:
			reply(w, 503, `{"error":"busy"}`)
		case 2:
			w.Header().Set("Retry-After", "2")
			reply(w, 429, `{"error":"Slow down a little and try again in a minute.","code":"RATE_LIMITED"}`)
		default:
			reply(w, 200, `{"lists":{"now":[],"premieres":[],"soon":[],"boxoffice":[]},"at":1}`)
		}
	})
	b, err := New(WithBase(srv.URL)).Board(context.Background())
	if err != nil || b.At != 1 {
		t.Fatalf("Board = %v, %v", b, err)
	}
	if want := []time.Duration{1500 * time.Millisecond, 2 * time.Second}; !reflect.DeepEqual(*got, want) {
		t.Errorf("waits %v, want %v (1.5 s, then the Retry-After)", *got, want)
	}
}

func TestGivesUpAfterThreeAttempts(t *testing.T) {
	got := waits(t)
	srv := serve(t, func(w http.ResponseWriter, r *http.Request, _ int) {
		reply(w, 500, `{"error":"The cinema could not read that right now.","code":"UPSTREAM"}`)
	})
	_, err := New(WithBase(srv.URL)).Board(context.Background())
	var e *Error
	if !errors.As(err, &e) || e.Status != 500 || e.Code != "UPSTREAM" || e.Message != "The cinema could not read that right now." {
		t.Fatalf("err %#v", err)
	}
	if srv.count() != 3 || len(*got) != 2 || (*got)[0] != 1500*time.Millisecond || (*got)[1] != 3*time.Second {
		t.Errorf("%d attempts, waits %v; want 3 attempts after 1.5 s and 3 s", srv.count(), *got)
	}
}

func TestErrors(t *testing.T) {
	waits(t)
	cases := []struct {
		status        int
		body          string
		message, code string
	}{
		{404, `{"error":"No coin with that address is trading.","code":"NOT_FOUND"}`, "No coin with that address is trading.", "NOT_FOUND"},
		{400, `not json`, "Pumvox answered 400.", ""},
		{200, `<html>`, "Pumvox answered 200.", ""},
		{200, `null`, "Pumvox answered 200.", ""},
		{403, `{"code":"ORIGIN_REJECTED"}`, "Pumvox answered 403.", "ORIGIN_REJECTED"},
	}
	for _, c := range cases {
		srv := serve(t, func(w http.ResponseWriter, r *http.Request, _ int) { reply(w, c.status, c.body) })
		_, err := New(WithBase(srv.URL)).Coin(context.Background(), "M1")
		var e *Error
		if !errors.As(err, &e) || e.Message != c.message || e.Status != c.status || e.Code != c.code {
			t.Errorf("%d %s: err %#v, want %q %q", c.status, c.body, err, c.message, c.code)
		}
		if srv.count() != 1 {
			t.Errorf("%d %s: %d attempts, want 1 (only 429 and 5xx are retried)", c.status, c.body, srv.count())
		}
	}
	// an answer that does not fit the types says so instead of failing silently
	srv := serve(t, func(w http.ResponseWriter, r *http.Request, _ int) { reply(w, 200, `{"mint":5}`) })
	_, err := New(WithBase(srv.URL)).Coin(context.Background(), "M1")
	var e *Error
	if !errors.As(err, &e) || e.Code != "DECODE" || e.Status != 200 {
		t.Errorf("a wrong shape: err %#v", err)
	}
}

func TestNetworkErrors(t *testing.T) {
	got := waits(t)
	srv := serve(t, func(w http.ResponseWriter, r *http.Request, _ int) {})
	base := srv.URL
	srv.Close()
	_, err := New(WithBase(base)).Board(context.Background())
	var e *Error
	if !errors.As(err, &e) || e.Code != "NETWORK" || e.Status != 0 || !strings.HasPrefix(e.Message, "Pumvox did not answer (") {
		t.Fatalf("err %#v", err)
	}
	if want := []time.Duration{800 * time.Millisecond, 1600 * time.Millisecond}; !reflect.DeepEqual(*got, want) {
		t.Errorf("waits %v, want %v", *got, want)
	}

	// a slow answer is cut at the timeout and counts as no answer
	slow := serve(t, func(w http.ResponseWriter, r *http.Request, _ int) {
		select {
		case <-r.Context().Done():
		case <-time.After(2 * time.Second):
		}
	})
	_, err = New(WithBase(slow.URL), WithTimeout(20*time.Millisecond)).Board(context.Background())
	if !errors.As(err, &e) || e.Code != "NETWORK" || !errors.Is(err, context.DeadlineExceeded) || slow.count() != 3 {
		t.Errorf("timeout: err %#v after %d attempts", err, slow.count())
	}

	// a cancelled context stops at once, without more attempts
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	before := slow.count()
	_, err = New(WithBase(slow.URL)).Board(ctx)
	if !errors.Is(err, context.Canceled) || slow.count()-before > 1 {
		t.Errorf("cancelled: err %#v after %d attempts", err, slow.count()-before)
	}
}

func TestRoutesAndParams(t *testing.T) {
	srv := serve(t, func(w http.ResponseWriter, r *http.Request, _ int) {
		switch r.URL.Query().Get("action") {
		case "check":
			reply(w, 200, `{"contract":null,"live":false,"ticker":"VOX","directorMin":250000,"plans":{"open":{"name":"Open","hours":24,"trades":6000},"director":{"name":"Director's cut","hours":null,"trades":30000}},"caller":{"wallet":null,"plan":"director","preview":true,"held":null,"need":250000,"expiresAt":null},"at":1}`)
		case "quote":
			reply(w, 200, `{"side":"buy","out":{"amount":1234.5,"token":"MARO","usd":null},"inUsd":null,"priceImpactPct":0.12,"routes":["Pump.fun Amm"],"at":1}`)
		case "many":
			reply(w, 200, `{"coins":[{"mint":"M1"},{"mint":"M2"}]}`)
		default:
			reply(w, 200, `{}`)
		}
	})
	px, ctx := New(WithBase(srv.URL)), context.Background()
	l, err := px.License(ctx)
	if err != nil || l.Plans.Director.Hours != nil || *l.Plans.Open.Hours != 24 || l.Plans.Director.Trades != 30000 || !l.Caller.Preview {
		t.Fatalf("License = %+v, %v", l, err)
	}
	if _, err := px.Quote(ctx, "M1", "buy", 0.1); err != nil {
		t.Fatal(err)
	}
	if _, err := px.Quote(ctx, "M1", "sell", 1.5e6); err != nil {
		t.Fatal(err)
	}
	coins, err := px.Many(ctx, []string{"M1", "M2"})
	if err != nil || len(coins) != 2 {
		t.Fatalf("Many = %v, %v", coins, err)
	}
	if _, err := px.Search(ctx, ""); err != nil {
		t.Fatal(err)
	}
	want := []url.Values{
		{"action": {"check"}},
		{"action": {"quote"}, "mint": {"M1"}, "side": {"buy"}, "sol": {"0.1"}},
		{"action": {"quote"}, "mint": {"M1"}, "side": {"sell"}, "amount": {"1500000"}},
		{"action": {"many"}, "mints": {"M1,M2"}},
		{"action": {"search"}}, // an empty value is left out, as in the TS client
	}
	paths := []string{"/api/license", "/api/films", "/api/films", "/api/films", "/api/films"}
	for i, w := range want {
		if r := srv.req(i); r.URL.Path != paths[i] || !reflect.DeepEqual(r.URL.Query(), w) {
			t.Errorf("request %d: %s, want %s?%s", i, r.URL, paths[i], w.Encode())
		}
	}
}

// reel serves a film in three batches of the given trade times, newest first, and records what each batch was asked.
func reel(t *testing.T, batches [][]int64, last string) *api {
	return serve(t, func(w http.ResponseWriter, r *http.Request, n int) {
		b := batches[n-1]
		var trades []Trade
		for _, ts := range b {
			trades = append(trades, Trade{Time: ts, Buy: true, USD: 1, Price: price(1), Amount: 1, Wallet: "w"})
		}
		batch := ReelBatch{Mint: "M1", Trades: trades, Plan: "open", At: 1}
		if n < len(batches) {
			batch.Next = &Cursor{Offset: fmt.Sprintf("%d00000", n), OffsetTs: "2026-12-14T00:00:00Z"}
		} else {
			batch.End, batch.Locked, batch.Capped = last == "end", last == "locked", last == "capped"
		}
		body, _ := json.Marshal(batch)
		reply(w, 200, string(body))
	})
}

func TestFilm(t *testing.T) {
	srv := reel(t, [][]int64{{9, 8}, {7, 6}, {5}}, "end")
	var totals []int
	f, err := New(WithBase(srv.URL)).Film(context.Background(), "M1", FilmOptions{OnBatch: func(b *ReelBatch, total int) { totals = append(totals, total) }})
	if err != nil {
		t.Fatal(err)
	}
	var times []int64
	for _, x := range f.Trades {
		times = append(times, x.Time)
	}
	if !reflect.DeepEqual(times, []int64{5, 6, 7, 8, 9}) || !f.FromStart || f.Locked || f.Batches != 3 || f.Plan != "open" {
		t.Errorf("film %v fromStart %v locked %v batches %d", times, f.FromStart, f.Locked, f.Batches)
	}
	if !reflect.DeepEqual(totals, []int{2, 4, 5}) {
		t.Errorf("OnBatch totals %v", totals)
	}
	for i, want := range []url.Values{
		{"action": {"reel"}, "mint": {"M1"}, "pages": {"12"}, "count": {"0"}},
		{"action": {"reel"}, "mint": {"M1"}, "pages": {"12"}, "count": {"2"}, "offset": {"100000"}, "offsetTs": {"2026-12-14T00:00:00Z"}},
		{"action": {"reel"}, "mint": {"M1"}, "pages": {"12"}, "count": {"4"}, "offset": {"200000"}, "offsetTs": {"2026-12-14T00:00:00Z"}},
	} {
		if got := srv.req(i).URL.Query(); !reflect.DeepEqual(got, want) {
			t.Errorf("batch %d asked %v, want %v", i, got, want)
		}
	}

	// a cap keeps the newest trades and stops asking once it is reached
	srv = reel(t, [][]int64{{9, 8}, {7, 6}, {5}}, "end")
	f, err = New(WithBase(srv.URL)).Film(context.Background(), "M1", FilmOptions{Pages: 3, MaxTrades: 3})
	if err != nil || len(f.Trades) != 3 || f.Trades[0].Time != 7 || f.Trades[2].Time != 9 || srv.count() != 2 || f.FromStart {
		t.Errorf("capped film %+v after %d batches (%v)", f, srv.count(), err)
	}
	if got := srv.req(0).URL.Query().Get("pages"); got != "3" {
		t.Errorf("pages %q, want 3", got)
	}

	// the Open plan's 24 hours end the film before its first trade
	srv = reel(t, [][]int64{{9, 8}, {7}}, "locked")
	f, err = New(WithBase(srv.URL)).Film(context.Background(), "M1", FilmOptions{})
	if err != nil || f.FromStart || !f.Locked || f.Batches != 2 {
		t.Errorf("locked film %+v (%v)", f, err)
	}
}

func TestResolve(t *testing.T) {
	type coin struct {
		Mint      string   `json:"mint"`
		Symbol    string   `json:"symbol"`
		Launchpad *string  `json:"launchpad"`
		MCap      *float64 `json:"mcap"`
	}
	pump, other := "pump.fun", "other"
	c := func(mint, symbol string, launchpad *string, mcap float64) coin {
		if mcap < 0 {
			return coin{mint, symbol, launchpad, nil}
		}
		return coin{mint, symbol, launchpad, &mcap}
	}
	var results []coin
	srv := serve(t, func(w http.ResponseWriter, r *http.Request, _ int) {
		body, _ := json.Marshal(map[string]any{"results": results})
		reply(w, 200, string(body))
	})
	px, ctx := New(WithBase(srv.URL)), context.Background()

	mint := "GKfQYJPCF4a51QzHsvtBsyjisYtMRYQAbVvR9bnYpump"
	if got, err := px.Resolve(ctx, mint); got != mint || err != nil || srv.count() != 0 {
		t.Errorf("a mint should come back as it is, without a search: %q %v", got, err)
	}
	// the picks below are what the TypeScript resolve returns for the same results
	for _, tc := range []struct {
		text    string
		results []coin
		want    string
	}{
		{"$maro", []coin{c("A", "MARO", &other, 1e6), c("B", "maro", &pump, 5e4), c("C", "MARO", &pump, 9e4), c("D", "MAROX", &pump, 1e7)}, "C"},
		{"xyz9", []coin{c("E", "XYZ", &other, 1e9), c("F", "XYZW", &pump, 10), c("G", "XYZQ", &pump, 20)}, "G"},
		{"tie", []coin{c("H", "TIE", &pump, 5), c("I", "TIE", &pump, 5)}, "H"},
		{"nul", []coin{c("J", "NUL", &other, -1), c("K", "NUL", nil, -1)}, "J"},
	} {
		results = tc.results
		if got, err := px.Resolve(ctx, tc.text); got != tc.want || err != nil {
			t.Errorf("Resolve(%q) = %q, %v; want %q", tc.text, got, err, tc.want)
		}
	}
	results = nil
	_, err := px.Resolve(ctx, "zzz")
	var e *Error
	if !errors.As(err, &e) || e.Message != `No coin matches "zzz".` || e.Status != 404 || e.Code != "NOT_FOUND" {
		t.Errorf("no match: err %#v", err)
	}
	if got := srv.req(0).URL.Query().Get("q"); got != "$maro" {
		t.Errorf("search sent q=%q, want the text as typed", got)
	}
}
