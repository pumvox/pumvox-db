// Watches the four screens and prints a coin the first time it shows up on one of them.
//
//	cd examples/board_watch && go run . [seconds between reads, default 30]
package main

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"time"

	pumvox "github.com/pumvox/pumvox-db/sdk/go"
)

func main() {
	every := 30 * time.Second
	if len(os.Args) > 1 {
		if s, err := strconv.Atoi(os.Args[1]); err == nil && s >= 10 {
			every = time.Duration(s) * time.Second
		}
	}
	c := pumvox.New()
	seen := map[string]bool{}
	for first := true; ; first = false {
		b, err := c.Board(context.Background())
		if err != nil {
			fmt.Fprintln(os.Stderr, "the board did not answer:", err)
		} else {
			screens := []struct {
				name  string
				coins []pumvox.Coin
			}{{"now showing", b.Lists.Now}, {"premieres", b.Lists.Premieres}, {"opening soon", b.Lists.Soon}, {"box office", b.Lists.BoxOffice}}
			for _, s := range screens {
				for _, coin := range s.coins {
					key := s.name + ":" + coin.Mint
					if seen[key] {
						continue
					}
					seen[key] = true
					if !first {
						fmt.Printf("%s  %-13s %-12s %s\n", time.Now().Format("15:04:05"), s.name, coin.Symbol, coin.Mint)
					}
				}
			}
			if first {
				fmt.Printf("watching %d coins on four screens, every %s\n", len(seen), every)
			}
		}
		time.Sleep(every)
	}
}
