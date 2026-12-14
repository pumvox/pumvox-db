// Package pumvox is a small client for the Pumvox API and the engine behind its cinema: the cast of a film worked out
// from its trades, the funders behind the top holders and the film drawn in a terminal.
//
// Every call is a public read: no account, no key. A Pumvox key ("vx_...", made on Your seat by signing one message
// with a wallet) only matters for the reel, where it opens the Director's cut for a wallet that holds enough $VOX.
// Nothing here signs or sends a transaction.
package pumvox

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/pumvox/pumvox-db/sdk/go/internal/jsfmt"
)

// DefaultBase is the API host when neither WithBase nor PUMVOX_API names another.
const DefaultBase = "https://pumvox.fun"

var mintPattern = regexp.MustCompile(`^[1-9A-HJ-NP-Za-km-z]{32,44}$`)

// IsMint reports whether v reads as a Solana address: base58, 32 to 44 characters.
func IsMint(v string) bool { return mintPattern.MatchString(v) }

// Error is what a call returns when the API refuses, fails or never answers.
type Error struct {
	Message string
	// Status is the HTTP status, or 0 when Pumvox never answered.
	Status int
	// Code is the API's code ("NOT_FOUND", "RATE_LIMITED" and so on), "NETWORK" when there was no answer, "DECODE" when
	// the answer did not fit the Go types, or empty when the API sent none.
	Code string
	err  error
}

func (e *Error) Error() string { return e.Message }

// Unwrap gives the underlying error, so errors.Is(err, context.DeadlineExceeded) works.
func (e *Error) Unwrap() error { return e.err }

// Client reads the Pumvox API. Make one with New; it is safe for concurrent use.
type Client struct {
	base    string
	key     string
	timeout time.Duration
	http    *http.Client
}

// Option sets up a Client.
type Option func(*Client)

// WithBase sets the API host; empty keeps PUMVOX_API or https://pumvox.fun.
func WithBase(base string) Option {
	return func(c *Client) {
		if base != "" {
			c.base = base
		}
	}
}

// WithKey sets the Pumvox key sent as a bearer token; it replaces PUMVOX_KEY, and empty sends none.
func WithKey(key string) Option { return func(c *Client) { c.key = key } }

// WithTimeout sets how long one attempt may take (default 20 seconds).
func WithTimeout(d time.Duration) Option {
	return func(c *Client) {
		if d > 0 {
			c.timeout = d
		}
	}
}

// WithHTTPClient sets the HTTP client the calls go through.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) {
		if hc != nil {
			c.http = hc
		}
	}
}

// New makes a Client. The host comes from PUMVOX_API and the key from PUMVOX_KEY unless an option says otherwise.
func New(opts ...Option) *Client {
	c := &Client{base: os.Getenv("PUMVOX_API"), key: os.Getenv("PUMVOX_KEY"), timeout: 20 * time.Second, http: http.DefaultClient}
	if c.base == "" {
		c.base = DefaultBase
	}
	for _, o := range opts {
		o(c)
	}
	c.base = strings.TrimRight(c.base, "/")
	return c
}

// Base is the API host the client reads.
func (c *Client) Base() string { return c.base }

// Key is the Pumvox key the client sends, or empty.
func (c *Client) Key() string { return c.key }

// wait sleeps between attempts and gives up early when ctx ends.
var wait = func(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Get reads GET {base}/api/{route}?action={action}&{params} into out, which can be a *json.RawMessage to keep the
// answer exactly as it came. Empty params are left out. A 429, a 5xx or no answer at all is tried twice more after a
// short wait (the server's Retry-After when it sends one).
func (c *Client) Get(ctx context.Context, route, action string, params url.Values, out any) error {
	q := url.Values{}
	for k, vs := range params {
		for _, v := range vs {
			if v != "" {
				q.Add(k, v)
			}
		}
	}
	u := c.base + "/api/" + route + "?action=" + url.QueryEscape(action)
	if s := q.Encode(); s != "" {
		u += "&" + s
	}
	for attempt := 0; ; attempt++ {
		body, status, retryAfter, err := c.once(ctx, u)
		if err != nil {
			if ctx.Err() == nil && attempt < 2 {
				if wait(ctx, time.Duration(800*(attempt+1))*time.Millisecond) == nil {
					continue
				}
			}
			return &Error{Message: fmt.Sprintf("Pumvox did not answer (%s).", reason(err)), Code: "NETWORK", err: err}
		}
		if status >= 200 && status < 300 && truthy(body) {
			if err := json.Unmarshal(body, out); err != nil {
				return &Error{Message: fmt.Sprintf("Pumvox answered in a shape this client cannot read (%s).", err), Status: status, Code: "DECODE", err: err}
			}
			return nil
		}
		if (status == 429 || status >= 500) && attempt < 2 {
			d := time.Duration(1500*(attempt+1)) * time.Millisecond
			if ms := jsfmt.Number(retryAfter) * 1000; ms != 0 && !math.IsNaN(ms) {
				if ms < 1 || ms > 2147483647 {
					ms = 1 // Node's setTimeout runs a delay outside 1 ms to 24.8 days after 1 ms
				}
				d = time.Duration(ms * float64(time.Millisecond))
			}
			if err := wait(ctx, d); err != nil {
				return &Error{Message: fmt.Sprintf("Pumvox did not answer (%s).", err), Code: "NETWORK", err: err}
			}
			continue
		}
		e := &Error{Message: fmt.Sprintf("Pumvox answered %d.", status), Status: status}
		var b struct {
			Error any `json:"error"`
			Code  any `json:"code"`
		}
		if json.Unmarshal(body, &b) == nil {
			if s, ok := b.Error.(string); ok && s != "" {
				e.Message = s
			}
			if s, ok := b.Code.(string); ok {
				e.Code = s
			}
		}
		return e
	}
}

// once makes one attempt. A body that does not read as JSON comes back nil, as res.json() failing does in the TS client.
func (c *Client) once(ctx context.Context, u string) (json.RawMessage, int, string, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, 0, "", err
	}
	req.Header.Set("Accept", "application/json")
	if c.key != "" {
		req.Header.Set("Authorization", "Bearer "+c.key)
	}
	res, err := c.http.Do(req)
	if err != nil {
		return nil, 0, "", err
	}
	defer res.Body.Close()
	b, err := io.ReadAll(res.Body)
	if err != nil || !json.Valid(b) {
		b = nil
	}
	return b, res.StatusCode, res.Header.Get("Retry-After"), nil
}

// truthy is JavaScript's truth for a parsed body: null, false, 0 and "" do not count as an answer.
func truthy(b json.RawMessage) bool {
	var v any
	if b == nil || json.Unmarshal(b, &v) != nil {
		return false
	}
	switch x := v.(type) {
	case nil:
		return false
	case bool:
		return x
	case float64:
		return x != 0
	case string:
		return x != ""
	}
	return true
}

// reason is the short cause of a failed request, without the URL net/http puts in front of it.
func reason(err error) string {
	var ue *url.Error
	if errors.As(err, &ue) {
		return ue.Err.Error()
	}
	return err.Error()
}

func get[T any](ctx context.Context, c *Client, route, action string, params url.Values) (*T, error) {
	var v T
	if err := c.Get(ctx, route, action, params, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// Board is the four screens: now showing, premieres, opening soon, box office.
func (c *Client) Board(ctx context.Context) (*Board, error) {
	return get[Board](ctx, c, "films", "board", nil)
}

// Coin is one coin in full, with its vital signs.
func (c *Client) Coin(ctx context.Context, mint string) (*Coin, error) {
	return get[Coin](ctx, c, "films", "coin", url.Values{"mint": {mint}})
}

// Holders is the largest holders, each with the wallet that first funded it.
func (c *Client) Holders(ctx context.Context, mint string) (*Holders, error) {
	return get[Holders](ctx, c, "films", "holders", url.Values{"mint": {mint}})
}

// Dev is what the coin's creator wallet holds of it right now, read on chain.
func (c *Client) Dev(ctx context.Context, mint string) (*DevHolding, error) {
	return get[DevHolding](ctx, c, "films", "dev", url.Values{"mint": {mint}})
}

// Search finds coins by name, ticker or address.
func (c *Client) Search(ctx context.Context, q string) ([]Coin, error) {
	r, err := get[struct {
		Results []Coin `json:"results"`
	}](ctx, c, "films", "search", url.Values{"q": {q}})
	if err != nil {
		return nil, err
	}
	return r.Results, nil
}

// Many reads up to 60 coins at once.
func (c *Client) Many(ctx context.Context, mints []string) ([]Coin, error) {
	r, err := get[struct {
		Coins []Coin `json:"coins"`
	}](ctx, c, "films", "many", url.Values{"mints": {strings.Join(mints, ",")}})
	if err != nil {
		return nil, err
	}
	return r.Coins, nil
}

// Sol is SOL in USD, nil when no source answered.
func (c *Client) Sol(ctx context.Context) (*float64, error) {
	r, err := get[struct {
		USD *float64 `json:"usd"`
	}](ctx, c, "films", "sol", nil)
	if err != nil {
		return nil, err
	}
	return r.USD, nil
}

// Holdings is a wallet's SOL and tokens.
func (c *Client) Holdings(ctx context.Context, wallet string) (map[string]any, error) {
	r, err := get[map[string]any](ctx, c, "films", "holdings", url.Values{"wallet": {wallet}})
	if err != nil {
		return nil, err
	}
	return *r, nil
}

// Quote is a quote for a buy (side "buy", amount in SOL) or a sell (side "sell", amount in tokens). Nothing is signed.
func (c *Client) Quote(ctx context.Context, mint, side string, amount float64) (*Quote, error) {
	p := url.Values{"mint": {mint}, "side": {side}}
	if side == "buy" {
		p.Set("sol", jsfmt.String(amount))
	} else {
		p.Set("amount", jsfmt.String(amount))
	}
	return get[Quote](ctx, c, "films", "quote", p)
}

// License is the contract, the plans and, with a key, who you are signed in as and what you hold.
func (c *Client) License(ctx context.Context) (*License, error) {
	return get[License](ctx, c, "license", "check", nil)
}

// Reel reads one batch of the reel, newest first, from cursor (nil for the newest trades). pages is how many feed
// pages the batch may read (zero means 8); count is how many trades you already have, so the plan's cap holds.
func (c *Client) Reel(ctx context.Context, mint string, cursor *Cursor, pages, count int) (*ReelBatch, error) {
	if pages <= 0 {
		pages = 8
	}
	p := url.Values{"mint": {mint}, "pages": {strconv.Itoa(pages)}, "count": {strconv.Itoa(count)}}
	if cursor != nil {
		p.Set("offset", cursor.Offset)
		p.Set("offsetTs", cursor.OffsetTs)
	}
	return get[ReelBatch](ctx, c, "films", "reel", p)
}

// FilmOptions shape a Film call. The zero value reads 12 pages a batch with no trade cap.
type FilmOptions struct {
	// Pages is how many feed pages each batch reads; zero means 12.
	Pages int
	// MaxTrades stops the film after this many trades (the newest ones); zero means no cap.
	MaxTrades int
	// OnBatch sees each batch as it lands, with the running total (the site spools the reel the same way).
	OnBatch func(b *ReelBatch, total int)
}

// Film is the whole film your plan allows, oldest first: batches are read back until the coin's first trade, the
// Open plan's 24 hours or the plan's cap.
func (c *Client) Film(ctx context.Context, mint string, o FilmOptions) (*Film, error) {
	pages := o.Pages
	if pages <= 0 {
		pages = 12
	}
	var newestFirst []Trade
	var cursor *Cursor
	var last *ReelBatch
	batches := 0
	for {
		b, err := c.Reel(ctx, mint, cursor, pages, len(newestFirst))
		if err != nil {
			return nil, err
		}
		batches++
		last = b
		newestFirst = append(newestFirst, b.Trades...)
		if o.OnBatch != nil {
			o.OnBatch(b, len(newestFirst))
		}
		if b.Next == nil || b.Locked || b.End || b.Capped || (o.MaxTrades > 0 && len(newestFirst) >= o.MaxTrades) {
			break
		}
		cursor = b.Next
	}
	if o.MaxTrades > 0 && len(newestFirst) > o.MaxTrades {
		newestFirst = newestFirst[:o.MaxTrades]
	}
	trades := make([]Trade, len(newestFirst))
	for i, t := range newestFirst {
		trades[len(trades)-1-i] = t
	}
	plan := last.Plan
	if plan == "" {
		plan = "open"
	}
	return &Film{Mint: mint, Trades: trades, FromStart: last.End && !last.Locked, Locked: last.Locked, Capped: last.Capped, Plan: plan, Preview: last.Preview, Batches: batches}, nil
}

// Resolve gives a mint as it is, or the coin a search for text means: an exact ticker match first (copycats share
// tickers), then a pump.fun coin, then the biggest market cap. Pass the mint when it matters which coin you get.
func (c *Client) Resolve(ctx context.Context, text string) (string, error) {
	if IsMint(text) {
		return text, nil
	}
	results, err := c.Search(ctx, text)
	if err != nil {
		return "", err
	}
	t := strings.ToLower(strings.TrimPrefix(text, "$"))
	var exact, pump []Coin
	for _, r := range results {
		if strings.ToLower(r.Symbol) == t {
			exact = append(exact, r)
		}
	}
	pool := results
	if len(exact) > 0 {
		pool = exact
	}
	for _, r := range pool {
		if r.Launchpad != nil && *r.Launchpad == "pump.fun" {
			pump = append(pump, r)
		}
	}
	if len(pump) > 0 {
		pool = pump
	}
	if len(pool) == 0 {
		return "", &Error{Message: `No coin matches "` + text + `".`, Status: 404, Code: "NOT_FOUND"}
	}
	pool = append([]Coin(nil), pool...)
	cap0 := func(c Coin) float64 {
		if c.MCap == nil {
			return 0
		}
		return *c.MCap
	}
	sort.SliceStable(pool, func(i, j int) bool { return cap0(pool[i]) > cap0(pool[j]) })
	return pool[0].Mint, nil
}
