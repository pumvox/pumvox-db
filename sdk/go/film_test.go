package pumvox

import (
	"strings"
	"testing"
)

// The lines the TypeScript frameOf draws for the same trades and options. "negative" and "fraction" were drawn with
// width -5 by height 2.9 and 7.5 by 3, which frameOf floors to whole cells, at least one: 1 by 2 and 7 by 3.
var wantFrames = map[string][]string{
	"negative": {
		" $0.000050 │■",
		"$0.0000080 │█",
	},
	"fraction": {
		" $0.000050 │  ▪█   ",
		"           │█■■ █  ",
		"$0.0000080 │■    ▪·",
	},
	"plain40x8": {
		" $0.000050 │                ▪T+                     ",
		"           │                     D                  ",
		"           │            ■                           ",
		"           │                                        ",
		"           │      ▪ ▪                █              ",
		"           │   ▪ W                               ·  ",
		"           │▪ ·                              ·      ",
		"$0.0000080 │                             B ·        ",
	},
	"color72x16": {
		"\u001b[38;2;160;168;233m $0.000050\u001b[0m │                              \u001b[38;2;255;59;78m▪\u001b[0m\u001b[38;2;95;248;80mT\u001b[0m  \u001b[38;2;95;248;80m+\u001b[0m                                     ",
		"\u001b[38;2;160;168;233m          \u001b[0m │                                                                        ",
		"\u001b[38;2;160;168;233m          \u001b[0m │                                     \u001b[38;2;95;248;80mD\u001b[0m                                  ",
		"\u001b[38;2;160;168;233m          \u001b[0m │                                                                        ",
		"\u001b[38;2;160;168;233m          \u001b[0m │                      \u001b[38;2;63;155;255m■\u001b[0m                                                 ",
		"\u001b[38;2;160;168;233m          \u001b[0m │                                                                        ",
		"\u001b[38;2;160;168;233m          \u001b[0m │                                                                        ",
		"\u001b[38;2;160;168;233m          \u001b[0m │                                                                        ",
		"\u001b[38;2;160;168;233m          \u001b[0m │               \u001b[38;2;63;155;255m▪\u001b[0m                             \u001b[38;2;255;59;78m█\u001b[0m                          ",
		"\u001b[38;2;160;168;233m          \u001b[0m │           \u001b[38;2;63;155;255m▪\u001b[0m\u001b[38;2;255;59;78m▪\u001b[0m                                                           ",
		"\u001b[38;2;160;168;233m          \u001b[0m │         \u001b[38;2;95;248;80mW\u001b[0m                                                              ",
		"\u001b[38;2;160;168;233m          \u001b[0m │                                                                        ",
		"\u001b[38;2;160;168;233m          \u001b[0m │   \u001b[38;2;63;155;255m·\u001b[0m  \u001b[38;2;63;155;255m▪\u001b[0m                                                             \u001b[38;2;63;155;255m·\u001b[0m   ",
		"\u001b[38;2;160;168;233m          \u001b[0m │\u001b[38;2;63;155;255m▪\u001b[0m                                                           \u001b[38;2;255;59;78m·\u001b[0m           ",
		"\u001b[38;2;160;168;233m          \u001b[0m │                                                                        ",
		"\u001b[38;2;160;168;233m$0.0000080\u001b[0m │                                                     \u001b[38;2;95;248;80mB\u001b[0m  \u001b[38;2;63;155;255m·\u001b[0m               ",
	},
	"upTo30x6": {
		" $0.000050 │                              ",
		"           │         ■                    ",
		"           │                              ",
		"           │   █▪▪▪                       ",
		"           │▪·▪                           ",
		"$0.0000080 │                              ",
	},
	"noRoles20x5": {
		" $0.000050 │        █■▪         ",
		"           │      ■             ",
		"           │   ▪▪       █       ",
		"           │ ▪█             · · ",
		"$0.0000080 │▪             ▪·    ",
	},
	"flat": {
		"     $2.00 │      ",
		"           │      ",
		"     $2.00 │█     ",
	},
	"big": {
		"  $1234.57 │█       ",
		"           │        ",
		"           │        ",
		"   $1.2e-7 │       ▪",
	},
	"unpriced": {
		"(no priced trades in this film)",
	},
}

func price(v float64) *float64 { return &v }

func TestFrameOf(t *testing.T) {
	var pd vectorCase
	for _, c := range loadVectors(t) {
		if c.Name == "pump-and-dump" {
			pd = c
		}
	}
	if len(pd.Trades) == 0 {
		t.Fatal("the pump-and-dump vector is missing")
	}
	roles := RolesOf(CastOf(pd.Trades, pd.Options.Dev, pd.Options.FromStart)).Map()
	t0 := pd.Trades[0].Time
	got := map[string][]string{
		"plain40x8":   FrameOf(pd.Trades, FrameOptions{Width: 40, Height: 8, Roles: roles}),
		"color72x16":  FrameOf(pd.Trades, FrameOptions{Width: 72, Height: 16, Color: true, Roles: roles}),
		"upTo30x6":    FrameOf(pd.Trades, FrameOptions{Width: 30, Height: 6, UpTo: t0 + 30000}),
		"noRoles20x5": FrameOf(pd.Trades, FrameOptions{Width: 20, Height: 5}),
		"flat": FrameOf([]Trade{
			{Time: 1, Buy: true, USD: 5, Price: price(2), Amount: 1, Wallet: "a"},
			{Time: 1, USD: 7, Price: price(2), Amount: 1, Wallet: "b"},
		}, FrameOptions{Width: 6, Height: 3}),
		"big": FrameOf([]Trade{
			{Time: 0, Buy: true, USD: 5, Price: price(1234.5678), Amount: 1, Wallet: "a"},
			{Time: 9, Buy: true, USD: 1, Price: price(0.00000012345), Amount: 1, Wallet: "b"},
		}, FrameOptions{Width: 8, Height: 4}),
		"unpriced": FrameOf([]Trade{{Time: 1, Buy: true, USD: 5, Amount: 1, Wallet: "a"}}, FrameOptions{}),
		"negative": FrameOf(pd.Trades, FrameOptions{Width: -5, Height: 2}),
		"fraction": FrameOf(pd.Trades, FrameOptions{Width: 7, Height: 3}),
	}
	if len(got) != len(wantFrames) {
		t.Fatalf("%d frames drawn for %d expected", len(got), len(wantFrames))
	}
	for name, want := range wantFrames {
		if g := got[name]; strings.Join(g, "\n") != strings.Join(want, "\n") {
			t.Errorf("%s:\n%s\nwant\n%s", name, strings.Join(g, "\n"), strings.Join(want, "\n"))
		}
	}
}

func TestFrameDefaults(t *testing.T) {
	var pd vectorCase
	for _, c := range loadVectors(t) {
		if c.Name == "pump-and-dump" {
			pd = c
		}
	}
	lines := FrameOf(pd.Trades, FrameOptions{})
	if len(lines) != 16 {
		t.Fatalf("default height: %d lines, want 16", len(lines))
	}
	for _, l := range lines {
		if n := len([]rune(l)); n != 10+2+72 {
			t.Errorf("default width: a line of %d runes, want 84: %q", n, l)
		}
		if strings.Contains(l, "\x1b[") {
			t.Errorf("the zero value draws without colour: %q", l)
		}
	}
}
