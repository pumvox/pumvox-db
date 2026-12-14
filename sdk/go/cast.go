package pumvox

// The cast of a film, worked out from its trades alone. This is the same engine the site runs; spec/cast-vectors.json
// holds its reference answers and every SDK in this repository is tested against them.
//
//   dev          the wallet that created the coin, with what it bought and sold in this film
//   first        the first five wallets to buy in this film (the opening scene only when the film reaches the coin's start)
//   whale        the wallet that bought the most USD
//   top          the wallet that sold the most USD at prices within 10% of the film's highest price
//   bottom       the wallet that bought the most USD at prices within 10% of the lowest price after that high, when that
//                low sits more than 10% under the high
//   winner/loser the best and worst result, sold USD minus bought USD, among wallets that bought and then sold every token
//                they bought inside this film (a round trip, so the result needs no price)
//   holder       the wallet with the biggest buy that never sold in this film
//   bots         trades the feed flags as MEV, and the wallets behind them
// Every number is "in this film": a wallet's trades outside it are not counted.

import (
	"math"
	"sort"
)

// WalletRow is one wallet's totals in a film: USD bought and sold, how many buys and sells, its first and last trade
// (ms), the tokens it bought, the tokens its trades left it holding and how many of its trades the feed flags as MEV.
type WalletRow struct {
	Wallet   string  `json:"w"`
	Bought   float64 `json:"bought"`
	Sold     float64 `json:"sold"`
	Buys     int     `json:"buys"`
	Sells    int     `json:"sells"`
	First    int64   `json:"first"`
	Last     int64   `json:"last"`
	TokensIn float64 `json:"tin"`
	Tokens   float64 `json:"tokens"`
	MEV      int     `json:"mev"`
}

// Cast is the cast of a film. The JSON keys are the TypeScript engine's, so a Cast marshals like the vectors.
type Cast struct {
	From      int64        `json:"from"`
	To        int64        `json:"to"`
	Trades    int          `json:"trades"`
	Wallets   int          `json:"wallets"`
	FromStart bool         `json:"fromStart"`
	Volume    BuySell      `json:"volume"`
	Counts    BuySellCount `json:"counts"`
	High      *float64     `json:"high"`
	Low       *float64     `json:"low"`
	Dev       *CastDev     `json:"dev"`
	First     []CastFirst  `json:"first"`
	Whale     *CastWhale   `json:"whale"`
	Top       *CastWallet  `json:"top"`
	Bottom    *CastWallet  `json:"bottom"`
	Winner    *CastExit    `json:"winner"`
	Loser     *CastExit    `json:"loser"`
	Holder    *CastWallet  `json:"holder"`
	Bots      CastBots     `json:"bots"`
}

// BuySell is USD bought and sold.
type BuySell struct {
	Buy  float64 `json:"buy"`
	Sell float64 `json:"sell"`
}

// BuySellCount is how many buys and sells.
type BuySellCount struct {
	Buy  int `json:"buy"`
	Sell int `json:"sell"`
}

// CastDev is the creator's wallet with what it bought and sold in this film (zeros when it never traded here).
type CastDev struct {
	Wallet string  `json:"w"`
	Bought float64 `json:"bought"`
	Sold   float64 `json:"sold"`
	Buys   int     `json:"buys"`
	Sells  int     `json:"sells"`
}

// CastFirst is one of the first buyers: when, how much and at what price.
type CastFirst struct {
	Wallet string   `json:"w"`
	Time   int64    `json:"t"`
	USD    float64  `json:"usd"`
	Price  *float64 `json:"px"`
}

// CastWhale is the wallet that bought the most USD, and in how many buys.
type CastWhale struct {
	Wallet string  `json:"w"`
	USD    float64 `json:"usd"`
	Buys   int     `json:"buys"`
}

// CastWallet is a wallet and the USD that earned its role: sold near the top, bought the dip or the biggest buy that
// never sold.
type CastWallet struct {
	Wallet string  `json:"w"`
	USD    float64 `json:"usd"`
}

// CastExit is a round trip's result: sold minus bought.
type CastExit struct {
	Wallet string  `json:"w"`
	PnL    float64 `json:"pnl"`
	Bought float64 `json:"bought"`
	Sold   float64 `json:"sold"`
}

// CastBots is the trades the feed flags as MEV and the wallets behind them.
type CastBots struct {
	Trades  int `json:"trades"`
	Wallets int `json:"wallets"`
}

// Role is the part a wallet plays in a film.
type Role string

// The roles, in the order a wallet takes its first one.
const (
	RoleDev    Role = "dev"
	RoleTop    Role = "top"
	RoleBottom Role = "bottom"
	RoleWhale  Role = "whale"
	RoleWinner Role = "winner"
	RoleLoser  Role = "loser"
	RoleHolder Role = "holder"
	RoleFirst  Role = "first"
)

// WalletRole is one wallet the cast names and its role.
type WalletRole struct {
	Wallet string
	Role   Role
}

// Roles is the role of every wallet the cast names, in the order they were given.
type Roles []WalletRole

// Map is the roles keyed by wallet, for colouring a wallet's trades.
func (rs Roles) Map() map[string]Role {
	m := make(map[string]Role, len(rs))
	for _, r := range rs {
		m[r.Wallet] = r.Role
	}
	return m
}

// byTime is the trades oldest first; equal times keep their order, like the stable sort in the TS engine.
func byTime(trades []Trade) []Trade {
	tr := append([]Trade(nil), trades...)
	sort.SliceStable(tr, func(i, j int) bool { return tr[i].Time < tr[j].Time })
	return tr
}

// WalletsOf is every wallet's totals in this film, in the order each first appears.
func WalletsOf(trades []Trade) []WalletRow {
	var rows []WalletRow
	at := map[string]int{}
	for _, x := range byTime(trades) {
		i, ok := at[x.Wallet]
		if !ok {
			i = len(rows)
			at[x.Wallet] = i
			rows = append(rows, WalletRow{Wallet: x.Wallet, First: x.Time, Last: x.Time})
		}
		r := &rows[i]
		amt := x.Amount
		if math.IsNaN(amt) {
			amt = 0
		}
		if x.Buy {
			r.Bought += x.USD
			r.Buys++
			r.TokensIn += amt
			r.Tokens += amt
		} else {
			r.Sold += x.USD
			r.Sells++
			r.Tokens -= amt
		}
		if x.MEV {
			r.MEV++
		}
		r.Last = x.Time
	}
	return rows
}

// best is the row with the highest score; on equal scores the first row keeps it.
func best(list []*WalletRow, score func(*WalletRow) float64) *WalletRow {
	var a *WalletRow
	for _, b := range list {
		if a == nil || score(b) > score(a) {
			a = b
		}
	}
	return a
}

func value(v float64) *float64 { return &v }

// CastOf is the cast of a film: trades in any order, dev the creator's wallet ("" when unknown), fromStart whether the
// film reaches the coin's first trade. It is nil when there are no trades.
func CastOf(trades []Trade, dev string, fromStart bool) *Cast {
	tr := byTime(trades)
	if len(tr) == 0 {
		return nil
	}
	rows := WalletsOf(tr)
	by := make(map[string]*WalletRow, len(rows))
	for i := range rows {
		by[rows[i].Wallet] = &rows[i]
	}
	var hi, lo *float64
	iHi := 0
	for i, x := range tr {
		if x.Price != nil && (hi == nil || *x.Price > *hi) {
			hi, iHi = value(*x.Price), i
		}
	}
	for _, x := range tr[iHi:] {
		if x.Price != nil && (lo == nil || *x.Price < *lo) {
			lo = value(*x.Price)
		}
	}
	// near is the wallet with the most USD on one side at prices within tol of target. Totals keep the order each
	// wallet first qualifies, and a stable sort by USD lets the first of equal totals win.
	near := func(buy bool, target *float64, tol float64) *CastWallet {
		if target == nil {
			return nil
		}
		var order []CastWallet
		at := map[string]int{}
		for _, x := range tr {
			if x.Buy == buy && x.Price != nil && math.Abs(*x.Price-*target) / *target <= tol {
				i, ok := at[x.Wallet]
				if !ok {
					i = len(order)
					at[x.Wallet] = i
					order = append(order, CastWallet{Wallet: x.Wallet})
				}
				order[i].USD += x.USD
			}
		}
		if len(order) == 0 {
			return nil
		}
		sort.SliceStable(order, func(i, j int) bool { return order[i].USD > order[j].USD })
		return &order[0]
	}
	first := []CastFirst{}
	seen := map[string]bool{}
	for _, x := range tr {
		if x.Buy && !seen[x.Wallet] {
			seen[x.Wallet] = true
			f := CastFirst{Wallet: x.Wallet, Time: x.Time, USD: x.USD}
			if x.Price != nil {
				f.Price = value(*x.Price)
			}
			first = append(first, f)
		}
		if len(first) >= 5 {
			break
		}
	}
	// a round trip closes to the token (sums of float amounts leave at most a millionth of the bag)
	var exits, held, buyers []*WalletRow
	for i := range rows {
		r := &rows[i]
		if r.Buys > 0 && r.Sells > 0 && r.TokensIn > 0 && math.Abs(r.Tokens) <= r.TokensIn*1e-6 {
			exits = append(exits, r)
		}
		if r.Buys > 0 && r.Sells == 0 {
			held = append(held, r)
		}
		if r.Buys > 0 {
			buyers = append(buyers, r)
		}
	}
	winner := best(exits, func(r *WalletRow) float64 { return r.Sold - r.Bought })
	loser := best(exits, func(r *WalletRow) float64 { return -(r.Sold - r.Bought) })
	holder := best(held, func(r *WalletRow) float64 { return r.Bought })
	whale := best(buyers, func(r *WalletRow) float64 { return r.Bought })

	c := &Cast{From: tr[0].Time, To: tr[len(tr)-1].Time, Trades: len(tr), Wallets: len(rows), FromStart: fromStart, High: hi, Low: lo, First: first}
	for _, x := range tr {
		if x.Buy {
			c.Volume.Buy += x.USD
			c.Counts.Buy++
		} else {
			c.Volume.Sell += x.USD
			c.Counts.Sell++
		}
		if x.MEV {
			c.Bots.Trades++
		}
	}
	for _, r := range rows {
		if r.MEV > 0 {
			c.Bots.Wallets++
		}
	}
	if dev != "" {
		c.Dev = &CastDev{Wallet: dev}
		if r := by[dev]; r != nil {
			c.Dev = &CastDev{Wallet: r.Wallet, Bought: r.Bought, Sold: r.Sold, Buys: r.Buys, Sells: r.Sells}
		}
	}
	if whale != nil {
		c.Whale = &CastWhale{Wallet: whale.Wallet, USD: whale.Bought, Buys: whale.Buys}
	}
	c.Top = near(false, hi, 0.1)
	high := 0.0
	if hi != nil {
		high = *hi
	}
	if lo != nil && *lo < high*0.9 {
		c.Bottom = near(true, lo, 0.1)
	}
	if winner != nil && winner.Sold-winner.Bought > 0 {
		c.Winner = &CastExit{Wallet: winner.Wallet, PnL: winner.Sold - winner.Bought, Bought: winner.Bought, Sold: winner.Sold}
	}
	if loser != nil && loser.Sold-loser.Bought < 0 {
		c.Loser = &CastExit{Wallet: loser.Wallet, PnL: loser.Sold - loser.Bought, Bought: loser.Bought, Sold: loser.Sold}
	}
	if holder != nil {
		c.Holder = &CastWallet{Wallet: holder.Wallet, USD: holder.Bought}
	}
	return c
}

// RolesOf is the role of every wallet the cast names, for colouring its trades. A wallet keeps its first role in this
// order: dev, top, bottom, whale, winner, loser, holder, then the first buyers.
func RolesOf(c *Cast) Roles {
	var rs Roles
	if c == nil {
		return rs
	}
	seen := map[string]bool{}
	set := func(w string, r Role) {
		if w != "" && !seen[w] {
			seen[w] = true
			rs = append(rs, WalletRole{Wallet: w, Role: r})
		}
	}
	if c.Dev != nil {
		set(c.Dev.Wallet, RoleDev)
	}
	if c.Top != nil {
		set(c.Top.Wallet, RoleTop)
	}
	if c.Bottom != nil {
		set(c.Bottom.Wallet, RoleBottom)
	}
	if c.Whale != nil {
		set(c.Whale.Wallet, RoleWhale)
	}
	if c.Winner != nil {
		set(c.Winner.Wallet, RoleWinner)
	}
	if c.Loser != nil {
		set(c.Loser.Wallet, RoleLoser)
	}
	if c.Holder != nil {
		set(c.Holder.Wallet, RoleHolder)
	}
	for _, f := range c.First {
		set(f.Wallet, RoleFirst)
	}
	return rs
}

// ResultOf is what a wallet came out with in this film: what it sold, plus what its trades left it holding at price,
// minus what it paid. It is nil when the wallet still holds tokens and the price is unknown. The best and worst exit
// use round trips only, where the held part is zero.
func ResultOf(row WalletRow, price *float64) *float64 {
	if row.Tokens > 0 && price == nil {
		return nil
	}
	p := 0.0
	if price != nil {
		p = *price
	}
	// the conversion keeps the product rounded on its own, as in JavaScript, instead of fused into the sum
	return value(row.Sold + float64(math.Max(0, row.Tokens)*p) - row.Bought)
}
