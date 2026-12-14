package pumvox

// The shapes the Pumvox API answers with. Every number the site prints comes from one of these. Times are int64
// milliseconds since the epoch and every other number is a float64, as in the TypeScript types, so no upstream value
// fails to decode. A nil pointer is a null: the source did not say.

// Coin is one coin as the cinema shows it. Prices and caps are USD.
type Coin struct {
	Mint      string   `json:"mint"`
	Name      string   `json:"name"`
	Symbol    string   `json:"symbol"`
	Icon      *string  `json:"icon"`
	Decimals  *float64 `json:"decimals"`
	Price     *float64 `json:"price"`
	MCap      *float64 `json:"mcap"`
	FDV       *float64 `json:"fdv"`
	Liquidity *float64 `json:"liquidity"`
	Holders   *float64 `json:"holders"`
	Supply    *float64 `json:"supply"`
	Circ      *float64 `json:"circ"`
	Launchpad *string  `json:"launchpad"`
	CreatedAt *int64   `json:"createdAt"`
	Bonded    bool     `json:"bonded"`
	BondedAt  *int64   `json:"bondedAt"`
	Pool      *string  `json:"pool"`
	// Curve is the pump.fun bonding curve while the coin is on it: progress in percent, SOL in the curve.
	Curve          *Curve   `json:"curve"`
	Change         Change   `json:"change"`
	Volume         Volume   `json:"volume"`
	Traders24      *float64 `json:"traders24"`
	HolderChange24 *float64 `json:"holderChange24"`
	Flow1h         *Flow    `json:"flow1h"`
	Organic        *float64 `json:"organic"`
	OrganicLabel   *string  `json:"organicLabel"`
	Audit          Audit    `json:"audit"`
	// Dev is the wallet that created the coin, when the source names it.
	Dev *string `json:"dev,omitempty"`
}

// Curve is a coin's place on the pump.fun bonding curve.
type Curve struct {
	Progress float64  `json:"progress"`
	SOL      *float64 `json:"sol"`
	Emptied  bool     `json:"emptied"`
	Mayhem   bool     `json:"mayhem"`
}

// Change is the price change in percent over 5 minutes, 1, 6 and 24 hours.
type Change struct {
	M5  *float64 `json:"m5"`
	H1  *float64 `json:"h1"`
	H6  *float64 `json:"h6"`
	H24 *float64 `json:"h24"`
}

// Volume is the USD traded over 5 minutes, 1 and 24 hours.
type Volume struct {
	M5  *float64 `json:"m5"`
	H1  *float64 `json:"h1"`
	H24 *float64 `json:"h24"`
}

// Flow is the last hour's buys, sells, traders and net buyers.
type Flow struct {
	Buys      *float64 `json:"buys"`
	Sells     *float64 `json:"sells"`
	Traders   *float64 `json:"traders"`
	NetBuyers *float64 `json:"netBuyers"`
}

// Audit is what the source says about a coin's safety: authorities, the top 10's share, the dev's record, bots and
// bundles.
type Audit struct {
	MintOff       *bool    `json:"mintOff"`
	FreezeOff     *bool    `json:"freezeOff"`
	Top10         *float64 `json:"top10"`
	DevMints      *float64 `json:"devMints"`
	DevMigrations *float64 `json:"devMigrations"`
	BotPct        *float64 `json:"botPct"`
	Bots          *float64 `json:"bots"`
	DevFundedAt   *int64   `json:"devFundedAt"`
	IconReused    bool     `json:"iconReused"`
	Bundled       *float64 `json:"bundled"`
	Bundles       *float64 `json:"bundles"`
}

// Board is the four screens: what trades hardest, the newest pools, the curves closest to bonding, the newest bonded
// coins.
type Board struct {
	Lists Lists `json:"lists"`
	At    int64 `json:"at"`
}

// Lists are the board's four screens.
type Lists struct {
	Now       []Coin `json:"now"`
	Premieres []Coin `json:"premieres"`
	Soon      []Coin `json:"soon"`
	BoxOffice []Coin `json:"boxoffice"`
}

// Trade is one trade as the reel draws it. Time is ms since the epoch, USD the trade's size, Price the USD price per
// token (nil when the feed's price was not valid).
type Trade struct {
	Time       int64    `json:"t"`
	Buy        bool     `json:"buy"`
	USD        float64  `json:"usd"`
	SOL        *float64 `json:"sol,omitempty"`
	Price      *float64 `json:"px"`
	Amount     float64  `json:"amt"`
	Wallet     string   `json:"w"`
	MEV        bool     `json:"mev"`
	Categories []string `json:"cat,omitempty"`
	Signature  *string  `json:"sig,omitempty"`
}

// Cursor is where the next (older) batch of the reel starts.
type Cursor struct {
	Offset   string `json:"offset"`
	OffsetTs string `json:"offsetTs"`
}

// ReelBatch is a batch of the reel, newest first.
type ReelBatch struct {
	Mint   string  `json:"mint"`
	Trades []Trade `json:"trades"`
	Next   *Cursor `json:"next"`
	// Locked: the Open plan's 24 hours ended inside this batch; older scenes need the Director's cut.
	Locked bool `json:"locked"`
	// End: the batch reached the coin's first trade.
	End bool `json:"end"`
	// Capped: the plan's trade cap was reached.
	Capped  bool   `json:"capped"`
	Plan    string `json:"plan"` // "open" or "director"
	Cutoff  *int64 `json:"cutoff"`
	Preview bool   `json:"preview"`
	At      int64  `json:"at"`
}

// Film is a whole film: every batch joined, oldest first.
type Film struct {
	Mint   string  `json:"mint"`
	Trades []Trade `json:"trades"`
	// FromStart is true when the film reaches the coin's first trade (the opening scene).
	FromStart bool   `json:"fromStart"`
	Locked    bool   `json:"locked"`
	Capped    bool   `json:"capped"`
	Plan      string `json:"plan"`
	Preview   bool   `json:"preview"`
	Batches   int    `json:"batches"`
}

// Holder is one of a coin's largest holders.
type Holder struct {
	Address    string   `json:"address"`
	Amount     float64  `json:"amount"`
	Pct        *float64 `json:"pct"`
	SOL        *float64 `json:"sol"`
	Tags       []string `json:"tags"`
	Categories []string `json:"categories"`
	// Funder is the wallet that first sent SOL to this holder.
	Funder   *string `json:"funder"`
	FundedAt *int64  `json:"fundedAt"`
	// Pool marks the bonding curve, an AMM pool or another program account rather than a person.
	Pool bool `json:"pool"`
}

// Holders is a coin's largest holders.
type Holders struct {
	Mint    string   `json:"mint"`
	Holders []Holder `json:"holders"`
	At      int64    `json:"at"`
}

// DevHolding is what the coin's creator wallet holds of it, read on chain.
type DevHolding struct {
	Mint   string   `json:"mint"`
	Dev    *string  `json:"dev"`
	Amount *float64 `json:"amount"`
	Pct    *float64 `json:"pct"`
	At     *int64   `json:"at,omitempty"`
}

// Quote is a quote for a buy (SOL in) or a sell (tokens in). Nothing is signed.
type Quote struct {
	Side           string   `json:"side"`
	Out            QuoteOut `json:"out"`
	InUSD          *float64 `json:"inUsd"`
	PriceImpactPct *float64 `json:"priceImpactPct"`
	Routes         []string `json:"routes"`
	At             int64    `json:"at"`
}

// QuoteOut is what a quote pays out.
type QuoteOut struct {
	Amount float64  `json:"amount"`
	Token  string   `json:"token"`
	USD    *float64 `json:"usd"`
}

// Plan is one of the two plans: how many hours back it plays (nil for the whole life) and its trade cap.
type Plan struct {
	Name   string   `json:"name"`
	Hours  *float64 `json:"hours"`
	Trades float64  `json:"trades"`
}

// License is the $VOX contract, the plans and, with a key, who is signed in and what they hold.
type License struct {
	Contract    *string `json:"contract"`
	Live        bool    `json:"live"`
	Ticker      string  `json:"ticker"`
	DirectorMin float64 `json:"directorMin"`
	Plans       Plans   `json:"plans"`
	Caller      Caller  `json:"caller"`
	At          int64   `json:"at"`
}

// Plans are the Open plan and the Director's cut.
type Plans struct {
	Open     Plan `json:"open"`
	Director Plan `json:"director"`
}

// Caller is who is calling and on which plan.
type Caller struct {
	Wallet    *string  `json:"wallet"`
	Plan      string   `json:"plan"`
	Preview   bool     `json:"preview"`
	Held      *float64 `json:"held"`
	Need      float64  `json:"need"`
	ExpiresAt *int64   `json:"expiresAt"`
}
