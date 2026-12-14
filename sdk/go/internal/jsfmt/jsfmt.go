// Package jsfmt prints and reads numbers and strings the way JavaScript does, so the Go SDK prints exactly what the
// TypeScript reference prints. toFixed and toPrecision round half up on the exact binary value, toLocaleString rounds
// the shortest decimal form (Intl's rule, so 5e-7 shows as 0.000001), and string lengths count UTF-16 code units.
package jsfmt

import (
	"errors"
	"math"
	"math/big"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

// split reads a plain decimal ("123.045") as its significant digits D and a point position p: the value is 0.D × 10^p.
func split(s string) (string, int) {
	i, f, _ := strings.Cut(s, ".")
	all := i + f
	d := strings.TrimLeft(all, "0")
	point := len(i) - (len(all) - len(d))
	return strings.TrimRight(d, "0"), point
}

// exact is |v| (finite, not zero) with every digit of its binary value: no digit is rounded away.
func exact(v float64) (string, int) {
	_, e := math.Frexp(v)
	prec := 53 - e // the binary value has at most this many fractional digits
	if prec < 0 {
		prec = 0
	}
	return split(strconv.FormatFloat(math.Abs(v), 'f', prec, 64))
}

// shortest is |v| (finite, not zero) as the fewest digits that read back as v.
func shortest(v float64) (string, int) {
	return split(strconv.FormatFloat(math.Abs(v), 'f', -1, 64))
}

// round keeps 0.D × 10^point down to 10^-frac, a half rounding up, and returns the kept digits as an integer's digits.
func round(d string, point, frac int) string {
	k := point + frac
	if k < 0 {
		return "0"
	}
	kept, up := []byte(d), false
	if k < len(d) {
		kept, up = kept[:k], d[k] >= '5'
	} else {
		kept = append(kept, strings.Repeat("0", k-len(d))...)
	}
	if up {
		i := len(kept) - 1
		for ; i >= 0 && kept[i] == '9'; i-- {
			kept[i] = '0'
		}
		if i >= 0 {
			kept[i]++
		} else {
			kept = append([]byte{'1'}, kept...)
		}
	}
	if len(kept) == 0 {
		return "0"
	}
	return string(kept)
}

// place puts a point before the last frac digits of n, padding with zeros: ("5", 2) is "0.05".
func place(n string, frac int) string {
	if frac <= 0 {
		return n
	}
	if len(n) <= frac {
		n = strings.Repeat("0", frac-len(n)+1) + n
	}
	return n[:len(n)-frac] + "." + n[len(n)-frac:]
}

// String is how JavaScript prints a number: the shortest digits that read back, in exponent form under 1e-6 and from
// 1e21 on.
func String(v float64) string {
	switch {
	case math.IsNaN(v):
		return "NaN"
	case v == 0:
		return "0"
	case math.IsInf(v, 1):
		return "Infinity"
	case math.IsInf(v, -1):
		return "-Infinity"
	case v < 0:
		return "-" + String(-v)
	}
	mant, exp, _ := strings.Cut(strconv.FormatFloat(v, 'e', -1, 64), "e")
	digits := strings.Replace(mant, ".", "", 1)
	x, _ := strconv.Atoi(exp)
	k, n := len(digits), x+1
	switch {
	case k <= n && n <= 21:
		return digits + strings.Repeat("0", n-k)
	case 0 < n && n <= 21:
		return digits[:n] + "." + digits[n:]
	case -6 < n && n <= 0:
		return "0." + strings.Repeat("0", -n) + digits
	}
	sign, e := "+", n-1
	if e < 0 {
		sign, e = "-", -e
	}
	if k == 1 {
		return digits + "e" + sign + strconv.Itoa(e)
	}
	return digits[:1] + "." + digits[1:] + "e" + sign + strconv.Itoa(e)
}

// Fixed is Number.prototype.toFixed: digits after the point, a half rounding up on the exact binary value, so 1.25
// gives "1.3" while 1.005 (stored a hair under) gives "1.00".
func Fixed(v float64, digits int) string {
	if math.IsNaN(v) || math.IsInf(v, 0) || math.Abs(v) >= 1e21 {
		return String(v)
	}
	sign := ""
	if v < 0 {
		sign, v = "-", -v
	}
	n := "0"
	if v != 0 {
		d, point := exact(v)
		n = round(d, point, digits)
	}
	return sign + place(n, digits)
}

// Precision is Number.prototype.toPrecision for p from 1 to 100: p significant digits, in exponent form when the
// exponent is under -6 or at least p.
func Precision(v float64, p int) string {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return String(v)
	}
	sign := ""
	if v < 0 {
		sign, v = "-", -v
	}
	m, e := strings.Repeat("0", p), 0
	if v != 0 {
		d, point := exact(v)
		m, e = round(d, point, p-point), point-1
		if len(m) > p { // 9.99 to 10.0: the carry adds a digit and a power of ten
			m, e = m[:p], e+1
		}
	}
	if e < -6 || e >= p {
		s := m[:1]
		if p > 1 {
			s += "." + m[1:]
		}
		if e > 0 {
			return sign + s + "e+" + strconv.Itoa(e)
		}
		return sign + s + "e-" + strconv.Itoa(-e)
	}
	if e == p-1 {
		return sign + m
	}
	if e >= 0 {
		return sign + m[:e+1] + "." + m[e+1:]
	}
	return sign + "0." + strings.Repeat("0", -(e+1)) + m
}

// Grouped is Number.prototype.toLocaleString("en-US", { maximumFractionDigits: frac }): thousands commas, at most frac
// decimals and no trailing zeros. Intl keeps the minus of -0 and of a negative that rounds to 0.
func Grouped(v float64, frac int) string {
	if math.IsNaN(v) {
		return "NaN"
	}
	sign := ""
	if math.Signbit(v) {
		sign = "-"
	}
	if math.IsInf(v, 0) {
		return sign + "∞"
	}
	n := "0"
	if v != 0 {
		d, point := shortest(v)
		n = round(d, point, frac)
	}
	ip, fp, _ := strings.Cut(place(n, frac), ".")
	var b strings.Builder
	b.WriteString(sign)
	for i := 0; i < len(ip); i++ {
		if i > 0 && (len(ip)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteByte(ip[i])
	}
	if fp = strings.TrimRight(fp, "0"); fp != "" {
		b.WriteString("." + fp)
	}
	return b.String()
}

// Round is Math.round: a half goes up, toward +Infinity, and anything from -0.5 up to 0 gives -0.
func Round(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) || v == 0 {
		return v
	}
	r := math.Floor(v)
	if v-r >= 0.5 {
		r++
	}
	if r == 0 && v < 0 {
		return math.Copysign(0, -1)
	}
	return r
}

var decimal = regexp.MustCompile(`^[+-]?(\d+\.?\d*|\.\d+)([eE][+-]?\d+)?$`)

// Number is JavaScript's Number(text): blank is 0, 0x, 0o and 0b prefixes read as integers, anything else it cannot
// read is NaN.
func Number(s string) float64 {
	s = strings.TrimFunc(s, space)
	switch s {
	case "":
		return 0
	case "Infinity", "+Infinity":
		return math.Inf(1)
	case "-Infinity":
		return math.Inf(-1)
	}
	if len(s) > 2 && s[0] == '0' {
		base := 0
		switch s[1] {
		case 'x', 'X':
			base = 16
		case 'o', 'O':
			base = 8
		case 'b', 'B':
			base = 2
		}
		if base != 0 {
			n, ok := new(big.Int).SetString(s[2:], base)
			if !ok || strings.ContainsAny(s[2:], "+-_") {
				return math.NaN()
			}
			f, _ := new(big.Float).SetInt(n).Float64()
			return f
		}
	}
	if !decimal.MatchString(s) {
		return math.NaN()
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil && !errors.Is(err, strconv.ErrRange) {
		return math.NaN()
	}
	return f // out of range reads as an infinity or zero, as in JavaScript
}

// space is JavaScript's white space and line terminators, which Number() trims.
func space(r rune) bool {
	switch r {
	case 0x09, 0x0a, 0x0b, 0x0c, 0x0d, 0x20, 0xa0, 0x1680, 0x2028, 0x2029, 0x202f, 0x205f, 0x3000, 0xfeff:
		return true
	}
	return r >= 0x2000 && r <= 0x200a
}

// units is how many UTF-16 code units r takes.
func units(r rune) int {
	if r > 0xffff {
		return 2
	}
	return 1
}

// Len is the length of s in UTF-16 code units, which is what String.prototype.length counts.
func Len(s string) int {
	n := 0
	for _, r := range s {
		n += units(r)
	}
	return n
}

// Slice is String.prototype.slice over UTF-16 code units; a negative index counts from the end. Half of a surrogate
// pair prints as U+FFFD, which is what Node writes for a lone surrogate.
func Slice(s string, start, end int) string {
	n := Len(s)
	clamp := func(i int) int {
		if i < 0 {
			return max(n+i, 0)
		}
		return min(i, n)
	}
	start, end = clamp(start), clamp(end)
	if start >= end {
		return ""
	}
	var b strings.Builder
	pos := 0
	for _, r := range s {
		next := pos + units(r)
		switch {
		case next <= start:
		case pos >= end:
			return b.String()
		case pos >= start && next <= end:
			b.WriteRune(r)
		default:
			b.WriteRune(utf8.RuneError)
		}
		pos = next
	}
	return b.String()
}

// PadEnd is String.prototype.padEnd with spaces.
func PadEnd(s string, n int) string {
	if k := Len(s); k < n {
		return s + strings.Repeat(" ", n-k)
	}
	return s
}

// PadStart is String.prototype.padStart with spaces.
func PadStart(s string, n int) string {
	if k := Len(s); k < n {
		return strings.Repeat(" ", n-k) + s
	}
	return s
}
