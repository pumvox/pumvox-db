package jsfmt

import (
	"math"
	"testing"
)

// The tables below are what Node 26 prints for the same calls (toFixed, toPrecision, String, toLocaleString("en-US"),
// Math.round, Number, length and slice), so these helpers stay a faithful copy of the reference.

var neg0 = math.Copysign(0, -1)

// show prints a number with the sign of -0 kept, so Round and Number can be checked against JavaScript.
func show(v float64) string {
	if v == 0 && math.Signbit(v) {
		return "-0"
	}
	return String(v)
}

var fixedCases = []struct {
	v      float64
	digits int
	want   string
}{
	{0, 0, "0"},
	{neg0, 2, "0.00"},
	{0.5, 0, "1"},
	{1.5, 0, "2"},
	{2.5, 0, "3"},
	{-2.5, 0, "-3"},
	{1.25, 1, "1.3"},
	{1.35, 1, "1.4"},
	{1.005, 2, "1.00"},
	{1.125, 2, "1.13"},
	{10.5, 2, "10.50"},
	{0.0001, 2, "0.00"},
	{-0.0001, 2, "-0.00"},
	{-0.04, 1, "-0.0"},
	{123.456, 1, "123.5"},
	{999.95, 1, "1000.0"},
	{999.995, 2, "1000.00"},
	{1e+21, 2, "1e+21"},
	{-1e+21, 2, "-1e+21"},
	{123456789012345670000, 2, "123456789012345667584.00"},
	{0.30000000000000004, 10, "0.3000000000"},
	{5e-7, 6, "0.000000"},
	{1.0000005, 6, "1.000001"},
	{math.NaN(), 2, "NaN"},
	{math.Inf(1), 1, "Infinity"},
	{8.345, 2, "8.35"},
	{0.000001, 7, "0.0000010"},
	{1234.5678, 0, "1235"},
	{99.99, 1, "100.0"},
	{0.05, 1, "0.1"},
	{0.15, 1, "0.1"},
	{0.25, 1, "0.3"},
	{0.35, 1, "0.3"},
	{1.45, 1, "1.4"},
	{2.675, 2, "2.67"},
	{1.25, 1, "1.3"},
	{677.33, 2, "677.33"},
	{811.84, 2, "811.84"},
	{5e-324, 2, "0.00"},
	{1.7976931348623157e+308, 2, "1.7976931348623157e+308"},
}

var precisionCases = []struct {
	v    float64
	p    int
	want string
}{
	{0.000123456, 2, "0.00012"},
	{1.25e-7, 2, "1.2e-7"},
	{0.995, 2, "0.99"},
	{0.9999, 2, "1.0"},
	{9.9999e-7, 2, "0.0000010"},
	{0.5, 3, "0.500"},
	{0.123456, 3, "0.123"},
	{0.0001234567, 3, "0.000123"},
	{1e-9, 3, "1.00e-9"},
	{0.999, 3, "0.999"},
	{0.9995, 3, "1.00"},
	{0.00001, 2, "0.000010"},
	{1e-7, 2, "1.0e-7"},
	{1.5e-7, 2, "1.5e-7"},
	{0.0000123, 2, "0.000012"},
	{0.000001, 2, "0.0000010"},
	{9.999e-7, 2, "0.0000010"},
	{123.456, 2, "1.2e+2"},
	{5, 1, "5"},
	{0, 3, "0.00"},
	{-0.00123, 2, "-0.0012"},
	{99.5, 2, "1.0e+2"},
	{0.000012345, 2, "0.000012"},
	{0.15, 1, "0.1"},
	{1e+21, 3, "1.00e+21"},
	{math.NaN(), 2, "NaN"},
	{math.Inf(-1), 2, "-Infinity"},
	{0.00045, 1, "0.0004"},
	{0.0035, 2, "0.0035"},
	{1.23456e-7, 3, "1.23e-7"},
}

var stringCases = []struct {
	v    float64
	want string
}{
	{0, "0"},
	{neg0, "0"},
	{1, "1"},
	{-1, "-1"},
	{0.1, "0.1"},
	{1.5e-7, "1.5e-7"},
	{1e-7, "1e-7"},
	{0.000001, "0.000001"},
	{1e+21, "1e+21"},
	{100000000000000000000, "100000000000000000000"},
	{123.456, "123.456"},
	{1.7976931348623157e+308, "1.7976931348623157e+308"},
	{5e-324, "5e-324"},
	{0.30000000000000004, "0.30000000000000004"},
	{100, "100"},
	{0.000001, "0.000001"},
	{123456789012345680000, "123456789012345680000"},
	{math.NaN(), "NaN"},
	{math.Inf(1), "Infinity"},
	{math.Inf(-1), "-Infinity"},
	{1.5e+300, "1.5e+300"},
	{9007199254740992, "9007199254740992"},
	{45.3, "45.3"},
	{24, "24"},
	{-0.000001234, "-0.000001234"},
	{0.00001, "0.00001"},
	{12345678901234567000, "12345678901234567000"},
}

var groupedCases = []struct {
	v    float64
	frac int
	want string
}{
	{0, 3, "0"},
	{neg0, 3, "-0"},
	{1234, 3, "1,234"},
	{1234567.891, 3, "1,234,567.891"},
	{5e-7, 6, "0.000001"},
	{1.0000005, 6, "1.000001"},
	{2.5e-7, 6, "0"},
	{-1e-7, 6, "-0"},
	{1e+21, 3, "1,000,000,000,000,000,000,000"},
	{123456789.1234567, 6, "123,456,789.123457"},
	{999.9999995, 6, "1,000"},
	{0.30000000000000004, 6, "0.3"},
	{1234.5, 0, "1,235"},
	{-1234.5678, 2, "-1,234.57"},
	{math.NaN(), 3, "NaN"},
	{math.Inf(1), 3, "∞"},
	{math.Inf(-1), 3, "-∞"},
	{1000000, 6, "1,000,000"},
	{12.5, 0, "13"},
	{0.5, 0, "1"},
	{-0.5, 0, "-1"},
	{3690, 3, "3,690"},
	{0.1234565, 6, "0.123457"},
	{1.5e-7, 6, "0"},
}

var roundCases = []struct {
	v    float64
	want string
}{
	{2.5, "3"},
	{-2.5, "-2"},
	{0.49999999999999994, "0"},
	{-0.5, "-0"},
	{-0.4, "-0"},
	{-0.6, "-1"},
	{1.5, "2"},
	{-1.5, "-1"},
	{0, "0"},
	{neg0, "-0"},
	{4503599627370495.5, "4503599627370496"},
	{-4503599627370495.5, "-4503599627370495"},
	{math.NaN(), "NaN"},
	{1e+300, "1e+300"},
	{-3.7, "-4"},
	{159.99999999999997, "160"},
}

var numberCases = []struct {
	s    string
	want string
}{
	{" 72 ", "72"},
	{"0x10", "16"},
	{"1_0", "NaN"},
	{".5", "0.5"},
	{"5.", "5"},
	{".", "NaN"},
	{"", "0"},
	{" \t ", "0"},
	{"inf", "NaN"},
	{"Infinity", "Infinity"},
	{"-Infinity", "-Infinity"},
	{"+5", "5"},
	{"-5.5e3", "-5500"},
	{"1e400", "Infinity"},
	{"1e-400", "0"},
	{"0b101", "5"},
	{"0o17", "15"},
	{"-0x10", "NaN"},
	{"12px", "NaN"},
	{"0.1", "0.1"},
	{" 72　", "72"},
	{"1e", "NaN"},
	{"e5", "NaN"},
	{"+.5", "0.5"},
	{"5e+2", "500"},
	{"0x", "NaN"},
	{"00012", "12"},
	{"-0", "-0"},
	{"0x1F", "31"},
	{"1.5e-7", "1.5e-7"},
	{"  +Infinity", "Infinity"},
	{"NaN", "NaN"},
}

var lenCases = []struct {
	s    string
	want int
}{
	{"", 0},
	{"abc", 3},
	{"🚀MOON", 6},
	{"a🚀b", 4},
	{"ñandú", 5},
	{"🐸🐸🐸🐸🐸🐸🐸", 14},
}

var sliceCases = []struct {
	s          string
	start, end int
	want       string
}{
	{"🚀MOON", 0, 1, "�"},
	{"🚀MOON", 0, 2, "🚀"},
	{"🚀MOON", 1, 4, "�MO"},
	{"🚀MOON", -4, 6, "MOON"},
	{"a🚀b", 0, 2, "a�"},
	{"a🚀b", 2, 4, "�b"},
	{"GKfQYJPCF4a51QzHsvtBsyjisYtMRYQAbVvR9bnYpump", 0, 4, "GKfQ"},
	{"GKfQYJPCF4a51QzHsvtBsyjisYtMRYQAbVvR9bnYpump", -4, 44, "pump"},
	{"abc", 0, -1, "ab"},
	{"abc", 5, 9, ""},
	{"abc", 2, 1, ""},
	{"🐸🐸🐸🐸🐸🐸🐸", 0, 11, "🐸🐸🐸🐸🐸�"},
}

func TestFixed(t *testing.T) {
	for _, c := range fixedCases {
		if got := Fixed(c.v, c.digits); got != c.want {
			t.Errorf("Fixed(%v, %d) = %q, want %q", c.v, c.digits, got, c.want)
		}
	}
}

func TestPrecision(t *testing.T) {
	for _, c := range precisionCases {
		if got := Precision(c.v, c.p); got != c.want {
			t.Errorf("Precision(%v, %d) = %q, want %q", c.v, c.p, got, c.want)
		}
	}
}

func TestString(t *testing.T) {
	for _, c := range stringCases {
		if got := String(c.v); got != c.want {
			t.Errorf("String(%v) = %q, want %q", c.v, got, c.want)
		}
	}
}

func TestGrouped(t *testing.T) {
	for _, c := range groupedCases {
		if got := Grouped(c.v, c.frac); got != c.want {
			t.Errorf("Grouped(%v, %d) = %q, want %q", c.v, c.frac, got, c.want)
		}
	}
}

func TestRound(t *testing.T) {
	for _, c := range roundCases {
		if got := show(Round(c.v)); got != c.want {
			t.Errorf("Round(%v) = %s, want %s", c.v, got, c.want)
		}
	}
}

func TestNumber(t *testing.T) {
	for _, c := range numberCases {
		if got := show(Number(c.s)); got != c.want {
			t.Errorf("Number(%q) = %s, want %s", c.s, got, c.want)
		}
	}
}

func TestLenAndSlice(t *testing.T) {
	for _, c := range lenCases {
		if got := Len(c.s); got != c.want {
			t.Errorf("Len(%q) = %d, want %d", c.s, got, c.want)
		}
	}
	for _, c := range sliceCases {
		if got := Slice(c.s, c.start, c.end); got != c.want {
			t.Errorf("Slice(%q, %d, %d) = %q, want %q", c.s, c.start, c.end, got, c.want)
		}
	}
	if got := PadEnd("🚀MOON", 8); got != "🚀MOON  " {
		t.Errorf("PadEnd counts UTF-16 units: got %q", got)
	}
	if got := PadStart("—", 4); got != "   —" {
		t.Errorf("PadStart: got %q", got)
	}
}
