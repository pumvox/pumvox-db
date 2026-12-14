package pumvox

// Plain number formats for the CLI: USD with K/M/B, counts with commas, short addresses. They print what the
// TypeScript formatters print, digit for digit. A NaN or an infinity prints as a dash, the way a missing value does.

import (
	"math"
	"time"

	"github.com/pumvox/pumvox-db/sdk/go/internal/jsfmt"
)

func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

// USD is dollars with K, M or B: "$1.3K", "$2.45M", "$0.000123".
func USD(v float64) string {
	if !finite(v) {
		return "—"
	}
	a, sign := math.Abs(v), ""
	if v < 0 {
		sign = "-"
	}
	switch {
	case a >= 1e9:
		return sign + "$" + jsfmt.Fixed(a/1e9, 2) + "B"
	case a >= 1e6:
		return sign + "$" + jsfmt.Fixed(a/1e6, 2) + "M"
	case a >= 1e3:
		return sign + "$" + jsfmt.Fixed(a/1e3, 1) + "K"
	case a >= 1:
		return sign + "$" + jsfmt.Fixed(a, 2)
	case a == 0:
		return "$0"
	}
	return sign + "$" + jsfmt.Precision(a, 3)
}

// Signed is USD with a plus in front of a gain.
func Signed(v float64) string {
	if !finite(v) {
		return "—"
	}
	if v > 0 {
		return "+" + USD(v)
	}
	return USD(v)
}

// Pct is a percentage with digits decimals and a plus in front of a rise.
func Pct(v float64, digits int) string {
	if !finite(v) {
		return "—"
	}
	sign := ""
	if v > 0 {
		sign = "+"
	}
	return sign + jsfmt.Fixed(v, digits) + "%"
}

// Count is a whole number with commas: "3,690".
func Count(v float64) string {
	if !finite(v) {
		return "—"
	}
	return jsfmt.Grouped(jsfmt.Round(v), 3)
}

// Short is an address cut to its first and last four characters.
func Short(w string) string {
	if w == "" {
		return "—"
	}
	if jsfmt.Len(w) > 12 {
		return jsfmt.Slice(w, 0, 4) + "…" + jsfmt.Slice(w, -4, math.MaxInt32)
	}
	return w
}

// Plural is a count and its noun: "1 trade", "3,690 trades". An empty many adds an s to one.
func Plural(n int, one, many string) string {
	if many == "" {
		many = one + "s"
	}
	if n == 1 {
		return Count(float64(n)) + " " + one
	}
	return Count(float64(n)) + " " + many
}

// Clock is a time in ms as "2026-12-14 08:30:00 UTC".
func Clock(ms int64) string {
	return time.UnixMilli(ms).UTC().Format("2006-01-02 15:04:05") + " UTC"
}
