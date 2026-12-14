package pumvox

// The film in a terminal: every trade drawn where the site puts its cube, time left to right and price bottom to top
// (log scale), cyan where buys outweigh sells, red where sells do, a bigger block for a bigger trade. FrameOf draws the
// film up to a moment, so a loop of frames replays it the way the reel plays.

import (
	"fmt"
	"math"
	"strings"

	"github.com/pumvox/pumvox-db/sdk/go/internal/jsfmt"
)

// RGB is a 24-bit terminal colour.
type RGB [3]uint8

// Colors is the film's palette: the two lenses for buys and sells, lime for the cast's letters and the axis's dim
// lavender.
var Colors = struct{ Buy, Sell, Lime, Dim RGB }{
	Buy:  RGB{63, 155, 255},
	Sell: RGB{255, 59, 78},
	Lime: RGB{95, 248, 80},
	Dim:  RGB{160, 168, 233},
}

var blocks = []string{"·", "▪", "■", "█"}

// marks are the letters the cast's wallets are drawn with; the first buyers have none.
var marks = map[Role]string{RoleDev: "D", RoleWhale: "W", RoleTop: "T", RoleBottom: "B", RoleWinner: "+", RoleLoser: "-", RoleHolder: "H"}

// FrameOptions shape a frame. The zero value draws the whole film, 72 cells by 16 rows, without colour.
type FrameOptions struct {
	// Width is cells across; zero means 72, and a negative width draws 1.
	Width int
	// Height is rows; zero means 16, and a negative height draws 1.
	Height int
	// UpTo draws the trades up to this time (ms); zero draws the whole film.
	UpTo int64
	// Color paints the cells with 24-bit escapes.
	Color bool
	// Roles marks each named wallet once, on its biggest trade (RolesOf(cast).Map()).
	Roles map[string]Role
}

// Paint wraps s in a 24-bit colour escape when on is true.
func Paint(rgb RGB, s string, on bool) string {
	if !on {
		return s
	}
	return fmt.Sprintf("\x1b[38;2;%d;%d;%dm%s\x1b[0m", rgb[0], rgb[1], rgb[2], s)
}

type cell struct {
	buy, sell float64
	mark      string
}

// FrameOf is the film up to time o.UpTo as o.Height lines of o.Width cells, plus a price axis on the left.
func FrameOf(trades []Trade, o FrameOptions) []string {
	width, height := o.Width, o.Height
	if width == 0 {
		width = 72
	}
	if height == 0 {
		height = 16
	}
	// whole cells only, at least one each way: a tiny size still draws, as in the TS
	width, height = max(1, width), max(1, height)
	tr := byTime(trades)
	var priced []Trade
	for _, x := range tr {
		if x.Price != nil && *x.Price > 0 {
			priced = append(priced, x)
		}
	}
	if len(priced) == 0 {
		return []string{"(no priced trades in this film)"}
	}
	t0 := tr[0].Time
	t1 := max(tr[len(tr)-1].Time, t0+1)
	lo, hi := math.Inf(1), math.Inf(-1)
	for _, x := range priced {
		lo, hi = math.Min(lo, *x.Price), math.Max(hi, *x.Price)
	}
	l0, l1 := math.Log(lo), math.Log(hi)
	if l1 == l0 {
		l1 = l0 + 1e-9
	}
	cells := make([][]cell, height)
	for i := range cells {
		cells[i] = make([]cell, width)
	}
	// each named wallet is marked once, on its biggest trade, so the letters stay sparse
	marked := map[int]string{}
	if o.Roles != nil {
		top := map[string]int{}
		for i, x := range priced {
			if r := o.Roles[x.Wallet]; marks[r] != "" {
				if b, ok := top[x.Wallet]; !ok || x.USD > priced[b].USD {
					top[x.Wallet] = i
				}
			}
		}
		for w, i := range top {
			marked[i] = marks[o.Roles[w]]
		}
	}
	biggest := 0.0
	for i, x := range priced {
		if o.UpTo != 0 && x.Time > o.UpTo {
			break
		}
		c := min(width-1, int(math.Floor(float64(x.Time-t0)/float64(t1-t0)*float64(width))))
		// the conversion keeps the product rounded on its own, as in JavaScript, instead of fused into the + 0.5
		r := height - 1 - min(height-1, int(math.Floor(float64((math.Log(*x.Price)-l0)/(l1-l0)*float64(height-1))+0.5)))
		at := &cells[r][c]
		if x.Buy {
			at.buy += x.USD
		} else {
			at.sell += x.USD
		}
		biggest = math.Max(biggest, at.buy+at.sell)
		if m := marked[i]; m != "" {
			at.mark = m
		}
	}
	axis := func(v float64) string {
		s := jsfmt.Precision(v, 2)
		if v >= 1 {
			s = jsfmt.Fixed(v, 2)
		}
		return jsfmt.Slice(jsfmt.PadStart("$"+s, 10), -10, math.MaxInt32)
	}
	scale := biggest
	if scale == 0 || math.IsNaN(scale) {
		scale = 1
	}
	lines := make([]string, height)
	for i, row := range cells {
		level := strings.Repeat(" ", 10)
		if i == 0 {
			level = axis(hi)
		} else if i == height-1 {
			level = axis(lo)
		}
		var body strings.Builder
		for _, x := range row {
			v := x.buy + x.sell
			if v == 0 || math.IsNaN(v) {
				body.WriteString(" ")
				continue
			}
			rgb := Colors.Sell
			if x.buy >= x.sell {
				rgb = Colors.Buy
			}
			if x.mark != "" {
				body.WriteString(Paint(Colors.Lime, x.mark, o.Color))
				continue
			}
			k := min(len(blocks)-1, int(math.Floor(math.Sqrt(v/scale)*float64(len(blocks)))))
			body.WriteString(Paint(rgb, blocks[max(k, 0)], o.Color))
		}
		lines[i] = Paint(Colors.Dim, level, o.Color) + " │" + body.String()
	}
	return lines
}
