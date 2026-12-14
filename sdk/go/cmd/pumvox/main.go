// pumvox: the cinema in a terminal. Every command reads the public API; nothing signs or sends anything.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	pumvox "github.com/pumvox/pumvox-db/sdk/go"
	"github.com/pumvox/pumvox-db/sdk/go/internal/jsfmt"
)

const help = `pumvox, a 3D cinema for pumpfun coins, in your terminal

  pumvox board                       the four screens: now showing, premieres, opening soon, box office
  pumvox coin <mint|ticker>          the coin's vital signs
  pumvox film <mint|ticker>          replay its real trades (--static, --seconds 8, --width 72, --height 16)
  pumvox cast <mint|ticker>          the cast, worked out from the trades
  pumvox funders <mint|ticker>       the top holders, who funded them and the clusters they form
  pumvox quote <mint> buy <sol>      a quote for a buy (or: sell <tokens>); nothing is signed
  pumvox search <text>               coins by name, ticker or address
  pumvox license                     the plans, the $VOX contract and, with a key, your plan

  --api <url>   another host (or PUMVOX_API)      --key <vx_...>   a Pumvox key (or PUMVOX_KEY)
  --json        the raw answer                    --no-color       plain text (--color forces colours)`

// valued flags take the next argument as their value; every other flag is a switch.
var valued = map[string]bool{"api": true, "key": true, "seconds": true, "width": true, "height": true}

type app struct {
	args  []string
	flags map[string]string // a switch is stored with an empty value
	color bool
	json  bool
	px    *pumvox.Client
	out   io.Writer
}

func main() {
	a := parse(os.Args[1:])
	if err := a.run(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
}

// parse reads the arguments the way the TS CLI does: --flag value for the valued flags, --flag alone for the rest,
// and everything else in order as the command and its words.
func parse(argv []string) *app {
	a := &app{flags: map[string]string{}, out: os.Stdout}
	for i := 0; i < len(argv); i++ {
		arg := argv[i]
		if !strings.HasPrefix(arg, "--") {
			a.args = append(a.args, arg)
			continue
		}
		k := arg[2:]
		if !valued[k] {
			a.flags[k] = ""
			continue
		}
		// flags that take a value are ignored without one, so a bare --key never sends "Bearer true"
		if i+1 < len(argv) && !strings.HasPrefix(argv[i+1], "--") {
			a.flags[k] = argv[i+1]
			i++
		}
	}
	a.color = a.has("color") || (!a.has("no-color") && os.Getenv("NO_COLOR") == "" && isTTY(os.Stdout))
	a.json = a.has("json")
	var opts []pumvox.Option
	if v, ok := a.flags["api"]; ok {
		opts = append(opts, pumvox.WithBase(v))
	}
	if v, ok := a.flags["key"]; ok {
		opts = append(opts, pumvox.WithKey(v))
	}
	a.px = pumvox.New(opts...)
	return a
}

func (a *app) has(k string) bool { _, ok := a.flags[k]; return ok }

// num is a positive number flag, read as JavaScript's Number() reads it, or d.
func (a *app) num(k string, d float64) float64 {
	p, ok := a.flags[k]
	if !ok {
		return d
	}
	if v := jsfmt.Number(p); !math.IsNaN(v) && !math.IsInf(v, 0) && v > 0 {
		return v
	}
	return d
}

// cells is a size flag in whole cells, at least 1, so --width 7.5 draws 7 columns.
func (a *app) cells(k string, d float64) int { return max(1, int(math.Floor(a.num(k, d)))) }

func (a *app) paint(rgb pumvox.RGB, s string) string { return pumvox.Paint(rgb, s, a.color) }
func (a *app) dim(s string) string                   { return a.paint(pumvox.Colors.Dim, s) }
func (a *app) lime(s string) string                  { return a.paint(pumvox.Colors.Lime, s) }
func (a *app) println(s string)                      { fmt.Fprintln(a.out, s) }

// dump prints v as JSON.stringify(v, null, 2) does: two spaces, no HTML escaping, the raw answer's numbers kept.
func (a *app) dump(v any) error {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return err
	}
	_, err := a.out.Write(b.Bytes())
	return err
}

// pad cuts s to n columns with an ellipsis, or pads it with spaces; lengths count UTF-16 units, like the TS CLI.
func pad(s string, n int) string {
	if jsfmt.Len(s) > n {
		return jsfmt.Slice(s, 0, n-1) + "…"
	}
	return jsfmt.PadEnd(s, n)
}

var ansi = regexp.MustCompile("\x1b\\[[0-9;]*m")

// padc pads a painted string to n visible columns.
func padc(s string, n int) string {
	return s + strings.Repeat(" ", max(0, n-jsfmt.Len(ansi.ReplaceAllString(s, ""))))
}

// val reads a nullable number; nil reads as NaN, which the formatters print as a dash.
func val(p *float64) float64 {
	if p == nil {
		return math.NaN()
	}
	return *p
}

func str(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func head[T any](s []T, n int) []T { return s[:min(n, len(s))] }

func isTTY(f *os.File) bool {
	fi, err := f.Stat()
	return err == nil && fi.Mode()&os.ModeCharDevice != 0
}

func (a *app) run(ctx context.Context) error {
	var cmd string
	var rest []string
	if len(a.args) > 0 {
		cmd, rest = a.args[0], a.args[1:]
	}
	if cmd == "" || cmd == "help" || a.has("help") {
		a.println(help)
		return nil
	}
	switch cmd {
	case "board":
		return a.board(ctx)
	case "search":
		return a.search(ctx, strings.Join(rest, " "))
	case "license":
		return a.license(ctx)
	}
	if len(rest) == 0 || rest[0] == "" {
		return errors.New("Say which coin: pumvox " + cmd + " <mint or ticker>.")
	}
	mint, err := a.px.Resolve(ctx, rest[0])
	if err != nil {
		return err
	}
	switch cmd {
	case "coin":
		return a.coin(ctx, mint)
	case "quote":
		return a.quote(ctx, mint, rest)
	case "funders":
		return a.funders(ctx, mint)
	case "cast", "film":
		return a.cast(ctx, cmd, mint)
	}
	return errors.New(`Unknown command "` + cmd + `". Run pumvox help.`)
}

// get reads an answer raw, for --json, and into typed when one is given.
func (a *app) get(ctx context.Context, route, action string, params url.Values, typed any) (json.RawMessage, error) {
	var raw json.RawMessage
	if err := a.px.Get(ctx, route, action, params, &raw); err != nil {
		return nil, err
	}
	if typed != nil {
		if err := json.Unmarshal(raw, typed); err != nil {
			return nil, err
		}
	}
	return raw, nil
}

func (a *app) board(ctx context.Context) error {
	var b pumvox.Board
	raw, err := a.get(ctx, "films", "board", nil, &b)
	if err != nil {
		return err
	}
	if a.json {
		return a.dump(raw)
	}
	screens := []struct {
		title string
		coins []pumvox.Coin
	}{{"NOW SHOWING", b.Lists.Now}, {"PREMIERES", b.Lists.Premieres}, {"OPENING SOON", b.Lists.Soon}, {"BOX OFFICE", b.Lists.BoxOffice}}
	for _, s := range screens {
		a.println(a.lime(s.title))
		for _, c := range head(s.coins, 6) {
			state := ""
			if c.Bonded {
				state = "bonded"
			} else if c.Curve != nil {
				state = "curve " + jsfmt.String(c.Curve.Progress) + "%"
			}
			a.println("  " + pad(c.Symbol, 12) + " " + jsfmt.PadStart(pumvox.USD(val(c.MCap)), 9) + "  " +
				jsfmt.PadStart(pumvox.Pct(val(c.Change.H24), 1), 9) + "  " + a.dim(state) + "  " + a.dim(c.Mint))
		}
		a.println("")
	}
	return nil
}

func (a *app) search(ctx context.Context, q string) error {
	var r struct {
		Results []pumvox.Coin `json:"results"`
	}
	raw, err := a.get(ctx, "films", "search", url.Values{"q": {q}}, &r)
	if err != nil {
		return err
	}
	if a.json {
		return a.dump(raw)
	}
	for _, c := range head(r.Results, 12) {
		a.println(pad(c.Symbol, 12) + " " + pad(c.Name, 24) + " " + jsfmt.PadStart(pumvox.USD(val(c.MCap)), 9) + "  " +
			a.dim(str(c.Launchpad)) + "  " + a.dim(c.Mint))
	}
	return nil
}

func (a *app) license(ctx context.Context) error {
	var l pumvox.License
	raw, err := a.get(ctx, "license", "check", nil, &l)
	if err != nil {
		return err
	}
	if a.json {
		return a.dump(raw)
	}
	contract := a.dim("posted at launch, on X and in the site footer")
	if l.Contract != nil {
		contract = *l.Contract
	}
	hours := "null" // the TS CLI prints the plan's hours as JavaScript does, null included
	if h := l.Plans.Open.Hours; h != nil {
		hours = jsfmt.String(*h)
	}
	you := "the Open plan"
	if l.Caller.Preview {
		you = "the Director's cut, open to everyone as a preview until the contract is set"
	} else if l.Caller.Plan == "director" {
		you = "the Director's cut"
	}
	if w := str(l.Caller.Wallet); w != "" {
		you += " (" + pumvox.Short(w) + ", holds " + pumvox.Count(val(l.Caller.Held)) + ")"
	}
	a.println("$" + l.Ticker + " contract   " + contract)
	a.println("Open plan        the last " + hours + " hours of any coin, up to " + pumvox.Count(l.Plans.Open.Trades) + " trades")
	a.println("Director's cut   every film back to its first trade, up to " + pumvox.Count(l.Plans.Director.Trades) + " trades, for " +
		pumvox.Count(l.DirectorMin) + " $" + l.Ticker)
	a.println("You              " + you)
	return nil
}

func (a *app) coin(ctx context.Context, mint string) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	var dev *pumvox.DevHolding
	devRaw := json.RawMessage("null")
	done := make(chan struct{})
	go func() {
		defer close(done)
		var d pumvox.DevHolding
		// a failed dev read leaves the line as a dash, as the TS CLI's .catch(() => null) does
		if raw, err := a.get(ctx, "films", "dev", url.Values{"mint": {mint}}, &d); err == nil {
			dev, devRaw = &d, raw
		}
	}()
	var c pumvox.Coin
	raw, err := a.get(ctx, "films", "coin", url.Values{"mint": {mint}}, &c)
	if err != nil {
		return err
	}
	<-done
	if a.json {
		return a.dump(struct {
			Coin json.RawMessage `json:"coin"`
			Dev  json.RawMessage `json:"dev"`
		}{raw, devRaw})
	}
	made := "—"
	if c.CreatedAt != nil && *c.CreatedAt != 0 {
		made = pumvox.Clock(*c.CreatedAt)
	}
	if lp := str(c.Launchpad); lp != "" {
		made += " on " + lp
	}
	a.println(a.lime(c.Symbol) + " " + c.Name + "  " + a.dim(c.Mint))
	a.println(pumvox.USD(val(c.Price)) + " a token  " + a.dim("made "+made))
	for _, kv := range vitals(c, dev) {
		a.println("  " + pad(kv[0], 17) + " " + kv[1])
	}
	return nil
}

func vitals(c pumvox.Coin, dev *pumvox.DevHolding) [][2]string {
	au := c.Audit
	life := "—"
	if c.Bonded {
		life = "bonded"
		if c.BondedAt != nil && *c.BondedAt != 0 {
			life += " " + pumvox.Clock(*c.BondedAt)
		}
	} else if c.Curve != nil {
		life = "curve " + jsfmt.String(c.Curve.Progress) + "%"
	}
	share := func(p *float64, digits int) string {
		if p == nil {
			return "—"
		}
		return jsfmt.Fixed(*p, digits) + "%"
	}
	authority := func(off *bool) string {
		switch {
		case off == nil:
			return "—"
		case *off:
			return "off"
		}
		return "ON"
	}
	devShare := "—"
	if dev != nil {
		devShare = share(dev.Pct, 2)
	}
	return [][2]string{
		{"Market cap", pumvox.USD(val(c.MCap))}, {"Volume 24h", pumvox.USD(val(c.Volume.H24))}, {"Liquidity", pumvox.USD(val(c.Liquidity))},
		{"Holders", pumvox.Count(val(c.Holders))}, {"Curve", life}, {"Top 10", share(au.Top10, 1)}, {"Dev holds", devShare},
		{"Mint authority", authority(au.MintOff)}, {"Freeze authority", authority(au.FreezeOff)},
		{"Bots hold", share(au.BotPct, 1)}, {"Bundles hold", share(au.Bundled, 1)}, {"Change 24h", pumvox.Pct(val(c.Change.H24), 1)},
	}
}

func (a *app) quote(ctx context.Context, mint string, rest []string) error {
	side, amount := "buy", math.NaN()
	if len(rest) > 1 && rest[1] == "sell" {
		side = "sell"
	}
	if len(rest) > 2 {
		amount = jsfmt.Number(rest[2])
	}
	if !(amount > 0) {
		return errors.New("Say how much: pumvox quote <mint> buy <sol> or sell <tokens>.")
	}
	p := url.Values{"mint": {mint}, "side": {side}}
	if side == "buy" {
		p.Set("sol", jsfmt.String(amount))
	} else {
		p.Set("amount", jsfmt.String(amount))
	}
	var q pumvox.Quote
	raw, err := a.get(ctx, "films", "quote", p, &q)
	if err != nil {
		return err
	}
	if a.json {
		return a.dump(raw)
	}
	lead := jsfmt.String(amount) + " SOL buys"
	if side == "sell" {
		lead = pumvox.Count(amount) + " tokens sell for"
	}
	impact := "—"
	if q.PriceImpactPct != nil {
		impact = jsfmt.String(*q.PriceImpactPct) + "%"
	}
	route := strings.Join(q.Routes, ", ")
	if route == "" {
		route = "—"
	}
	a.println(lead + " " + a.lime(jsfmt.Grouped(q.Out.Amount, 6)+" "+q.Out.Token) + " (" + pumvox.USD(val(q.Out.USD)) + ")")
	a.println("  price impact " + impact + "   route " + route)
	a.println(a.dim("  a quote only: nothing is signed or sent"))
	return nil
}

func (a *app) funders(ctx context.Context, mint string) error {
	var h pumvox.Holders
	raw, err := a.get(ctx, "films", "holders", url.Values{"mint": {mint}}, &h)
	if err != nil {
		return err
	}
	clusters := pumvox.ClustersOf(h.Holders, 0)
	if a.json {
		merged, err := withKey(raw, "clusters", clusters)
		if err != nil {
			return err
		}
		return a.dump(merged)
	}
	people := pumvox.PeopleOf(h.Holders, 0)
	tag := map[string]int{}
	for _, c := range clusters {
		for _, x := range c.Holders {
			tag[x.Address] = c.N
		}
	}
	a.println(a.lime(pumvox.Plural(len(people), "holder", "") + ", the curve and pool accounts left out"))
	for _, x := range head(people, 25) {
		share := "—"
		if x.Pct != nil {
			share = jsfmt.Fixed(*x.Pct, 2) + "%"
		}
		cluster := ""
		if n, ok := tag[x.Address]; ok {
			cluster = a.lime("cluster " + strconv.Itoa(n))
		}
		a.println("  " + pad(pumvox.Short(x.Address), 11) + " " + jsfmt.PadStart(share, 7) + "  funded by " + pad(pumvox.Short(str(x.Funder)), 11) + " " + cluster)
	}
	a.println("")
	if len(clusters) == 0 {
		a.println("No two of these holders share a funder.")
	}
	for _, c := range head(clusters, 8) {
		a.println(a.lime("cluster "+strconv.Itoa(c.N)) + "  " + pumvox.Plural(c.Size, "holder", "") + " funded by " + pumvox.Short(c.Funder) +
			" hold " + jsfmt.Fixed(c.Pct, 2) + "%")
	}
	a.println(a.dim("\nOne funder can be one person behind many wallets, or an exchange paying out a crowd. Check before you judge."))
	return nil
}

// withKey is {...obj, [key]: value}: the key keeps its place when obj has it and goes last when it does not, so the
// raw answer's fields and their order come through untouched.
func withKey(obj json.RawMessage, key string, value any) (json.RawMessage, error) {
	var v bytes.Buffer
	enc := json.NewEncoder(&v)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(value); err != nil {
		return nil, err
	}
	val := bytes.TrimSpace(v.Bytes())
	d := json.NewDecoder(bytes.NewReader(obj))
	if t, err := d.Token(); err != nil || t != json.Delim('{') {
		return nil, errors.New("the answer is not a JSON object")
	}
	var b bytes.Buffer
	b.WriteByte('{')
	found := false
	for d.More() {
		t, err := d.Token()
		if err != nil {
			return nil, err
		}
		k, _ := t.(string)
		var field json.RawMessage
		if err := d.Decode(&field); err != nil {
			return nil, err
		}
		if k == key {
			field, found = val, true
		}
		if b.Len() > 1 {
			b.WriteByte(',')
		}
		name, _ := json.Marshal(k)
		b.Write(name)
		b.WriteByte(':')
		b.Write(field)
	}
	if !found {
		if b.Len() > 1 {
			b.WriteByte(',')
		}
		name, _ := json.Marshal(key)
		b.Write(name)
		b.WriteByte(':')
		b.Write(val)
	}
	b.WriteByte('}')
	return b.Bytes(), nil
}

// spool reads the film, showing the running count on a terminal's stderr the way the TS CLI does.
func (a *app) spool(ctx context.Context, mint string) (*pumvox.Film, error) {
	tty := isTTY(os.Stderr)
	f, err := a.px.Film(ctx, mint, pumvox.FilmOptions{OnBatch: func(_ *pumvox.ReelBatch, total int) {
		if tty {
			fmt.Fprint(os.Stderr, "\r"+a.dim("spooling "+pumvox.Count(float64(total))+" trades…"))
		}
	}})
	if tty {
		fmt.Fprint(os.Stderr, "\r\x1b[K")
	}
	return f, err
}

func planLine(f *pumvox.Film) string {
	switch {
	case f.FromStart:
		return "from the first trade"
	case f.Locked:
		return "the last 24 hours (the Director's cut goes back to the first trade)"
	case f.Capped && f.Plan == "director":
		return "the newest 30,000 trades"
	case f.Capped:
		return "the newest 6,000 trades"
	}
	return "as far back as the feed goes"
}

func (a *app) cast(ctx context.Context, cmd, mint string) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	var f *pumvox.Film
	var ferr error
	done := make(chan struct{})
	go func() {
		defer close(done)
		f, ferr = a.spool(ctx, mint)
	}()
	c, err := a.px.Coin(ctx, mint)
	if err != nil {
		cancel()
		<-done
		return err
	}
	<-done
	if ferr != nil {
		return ferr
	}
	cast := pumvox.CastOf(f.Trades, str(c.Dev), f.FromStart)
	if a.json {
		type brief struct {
			Mint   string   `json:"mint"`
			Symbol string   `json:"symbol"`
			Price  *float64 `json:"price"`
		}
		type reel struct {
			Mint      string `json:"mint"`
			Trades    int    `json:"trades"`
			FromStart bool   `json:"fromStart"`
			Locked    bool   `json:"locked"`
			Capped    bool   `json:"capped"`
			Plan      string `json:"plan"`
			Preview   bool   `json:"preview"`
			Batches   int    `json:"batches"`
		}
		return a.dump(struct {
			Coin brief        `json:"coin"`
			Film reel         `json:"film"`
			Cast *pumvox.Cast `json:"cast"`
		}{brief{c.Mint, c.Symbol, c.Price}, reel{f.Mint, len(f.Trades), f.FromStart, f.Locked, f.Capped, f.Plan, f.Preview, f.Batches}, cast})
	}
	if cast == nil {
		a.println("No trades in this film yet.")
		return nil
	}
	preview := ""
	if f.Preview {
		preview = a.dim(" (preview)")
	}
	a.println(a.lime(c.Symbol) + "  " + pumvox.Plural(cast.Trades, "trade", "") + " · " + pumvox.Plural(cast.Wallets, "wallet", "") + " · " + planLine(f) + preview)
	a.println(a.dim(pumvox.Clock(cast.From) + " → " + pumvox.Clock(cast.To)))
	if cmd == "film" {
		return a.play(f.Trades, pumvox.RolesOf(cast).Map())
	}
	rows := map[string]pumvox.WalletRow{}
	for _, r := range pumvox.WalletsOf(f.Trades) {
		rows[r.Wallet] = r
	}
	res := func(w string) string {
		r, ok := rows[w]
		if !ok {
			return "—"
		}
		return pumvox.Signed(val(pumvox.ResultOf(r, c.Price)))
	}
	line := func(role, w, what, size, result string) {
		a.println("  " + padc(a.lime(pad(role, 15)), 15) + " " + pad(pumvox.Short(w), 11) + " " + pad(what, 34) + " " +
			jsfmt.PadStart(size, 9) + "  " + jsfmt.PadStart(result, 9))
	}
	a.println(a.dim("  " + pad("role", 15) + " " + pad("wallet", 11) + " " + pad("what it did in this film", 34) + " " +
		jsfmt.PadStart("size", 9) + "  " + jsfmt.PadStart("result", 9)))
	if d := cast.Dev; d != nil {
		what, result := "made the coin, no trade here", "—"
		if d.Buys != 0 || d.Sells != 0 {
			what, result = pumvox.Plural(d.Buys, "buy", "")+", "+pumvox.Plural(d.Sells, "sell", ""), res(d.Wallet)
		}
		line("dev", d.Wallet, what, pumvox.USD(d.Bought+d.Sold), result)
	}
	for i, x := range head(cast.First, 3) {
		role := ""
		if i == 0 {
			role = "earliest here"
			if f.FromStart {
				role = "first buyer"
			}
		}
		line(role, x.Wallet, "bought at "+pumvox.Clock(x.Time)[11:], pumvox.USD(x.USD), res(x.Wallet))
	}
	if w := cast.Whale; w != nil {
		line("whale", w.Wallet, "bought the most, "+pumvox.Plural(w.Buys, "buy", ""), pumvox.USD(w.USD), res(w.Wallet))
	}
	if t := cast.Top; t != nil {
		line("sold the top", t.Wallet, "sold within 10% of the high", pumvox.USD(t.USD), res(t.Wallet))
	}
	if b := cast.Bottom; b != nil {
		line("bought the dip", b.Wallet, "bought within 10% of the low", pumvox.USD(b.USD), res(b.Wallet))
	}
	if w := cast.Winner; w != nil {
		line("best exit", w.Wallet, "paid "+pumvox.USD(w.Bought)+", sold it all", pumvox.USD(w.Sold), pumvox.Signed(w.PnL))
	}
	if l := cast.Loser; l != nil {
		line("worst exit", l.Wallet, "paid "+pumvox.USD(l.Bought)+", sold it all", pumvox.USD(l.Sold), pumvox.Signed(l.PnL))
	}
	if h := cast.Holder; h != nil {
		line("never sold", h.Wallet, "the biggest buy that never sold", pumvox.USD(h.USD), res(h.Wallet))
	}
	a.println(a.dim("\n  " + pumvox.Plural(cast.Bots.Trades, "trade", "") + " from " + pumvox.Plural(cast.Bots.Wallets, "wallet", "") +
		" flagged as MEV. Results: sold, plus what is held at " + pumvox.USD(val(c.Price)) + ", minus what was paid."))
	return nil
}

// play draws the film: one frame when --static or not on a terminal, otherwise 20 frames a second for --seconds.
func (a *app) play(trades []pumvox.Trade, roles map[string]pumvox.Role) error {
	cols := columns(os.Stdout)
	if cols == 0 {
		cols = 84
	}
	width, height := a.cells("width", float64(max(40, min(110, cols-14)))), a.cells("height", 16)
	opts := pumvox.FrameOptions{Width: width, Height: height, Color: a.color, Roles: roles}
	legend := a.dim("  " + a.paint(pumvox.Colors.Buy, "■") + " buys  " + a.paint(pumvox.Colors.Sell, "■") + " sells  " + a.lime("D") + " dev  " +
		a.lime("W") + " whale  " + a.lime("T") + " sold the top  " + a.lime("B") + " bought the dip  " + a.lime("+ -") +
		" best and worst exit  " + a.lime("H") + " never sold")
	if a.has("static") || !isTTY(os.Stdout) {
		a.println(strings.Join(pumvox.FrameOf(trades, opts), "\n"))
		a.println(legend)
		return nil
	}
	t0, t1 := trades[0].Time, trades[len(trades)-1].Time
	frames := int(jsfmt.Round(float64(a.num("seconds", 8) * 20)))
	for i := 1; i <= frames; i++ {
		// the moment is worked out in floats as the TS CLI does; trades are whole ms, so its floor draws the same set
		opts.UpTo = int64(math.Floor(float64(t0) + float64(t1-t0)*float64(i)/float64(frames)))
		lines := pumvox.FrameOf(trades, opts)
		if i > 1 {
			fmt.Fprintf(a.out, "\x1b[%dA", height)
		}
		fmt.Fprint(a.out, strings.Join(lines, "\n")+"\n")
		time.Sleep(50 * time.Millisecond)
	}
	a.println(legend)
	return nil
}
