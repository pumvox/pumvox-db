# Pumvox SDK for Go

Read any pump.fun coin the way Pumvox films it: the four screens, the reel of real trades, the cast worked out from
them and the funders behind the top holders. This is a port of the TypeScript SDK in `../typescript`: the same client,
the same cast engine, the same terminal film and the same CLI. Standard library only, Go 1.21 or newer.

The module path is `github.com/pumvox/pumvox-db/sdk/go`:

```sh
go get github.com/pumvox/pumvox-db/sdk/go
go install github.com/pumvox/pumvox-db/sdk/go/cmd/pumvox@latest
```

## The CLI

From this folder:

    go run ./cmd/pumvox board
    go run ./cmd/pumvox coin <mint|ticker>
    go run ./cmd/pumvox cast <mint|ticker>
    go run ./cmd/pumvox film <mint|ticker>
    go run ./cmd/pumvox funders <mint|ticker>
    go run ./cmd/pumvox quote <mint> buy 0.1
    go run ./cmd/pumvox search <text>
    go run ./cmd/pumvox license

`go build ./cmd/pumvox` gives a `pumvox` binary. Flags: `--api <url>` (or `PUMVOX_API`), `--key <vx_...>` (or
`PUMVOX_KEY`), `--json` for the raw answer, `--no-color`, `--color` to force colours, and for `film` `--static`,
`--seconds 8`, `--width 72` and `--height 16`. Colours are off when stdout is not a terminal or `NO_COLOR` is set. The
output is the TypeScript CLI's, byte for byte.

## The library

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	pumvox "github.com/pumvox/pumvox-db/sdk/go"
)

func main() {
	ctx := context.Background()
	px := pumvox.New() // the host and key come from PUMVOX_API and PUMVOX_KEY when they are set

	mint, err := px.Resolve(ctx, os.Args[1]) // a mint, or a ticker
	if err != nil {
		log.Fatal(err)
	}
	coin, err := px.Coin(ctx, mint)
	if err != nil {
		log.Fatal(err)
	}
	film, err := px.Film(ctx, mint, pumvox.FilmOptions{})
	if err != nil {
		log.Fatal(err)
	}
	dev := ""
	if coin.Dev != nil {
		dev = *coin.Dev
	}
	cast := pumvox.CastOf(film.Trades, dev, film.FromStart)
	if cast == nil {
		fmt.Println("no trades in this film yet")
		return
	}
	fmt.Println(coin.Symbol, pumvox.Plural(cast.Trades, "trade", ""))
	if cast.Winner != nil {
		fmt.Println("best exit", pumvox.Short(cast.Winner.Wallet), pumvox.Signed(cast.Winner.PnL))
	}
	for _, line := range pumvox.FrameOf(film.Trades, pumvox.FrameOptions{Roles: pumvox.RolesOf(cast).Map()}) {
		fmt.Println(line)
	}
}
```

Every network call takes a context. A refusal, a failure or no answer comes back as a `*pumvox.Error` with `Message`,
`Status` and `Code`; a 429, a 5xx or no answer is tried twice more after a short wait. `Get` reads any route, into a
`*json.RawMessage` when you want the answer exactly as it came.

## Next to the TypeScript SDK

- Options take their zero value as the TypeScript default: `FilmOptions` reads 12 pages a batch, `FrameOptions` draws
  72 by 16, `PeopleOf` and `ClustersOf` keep 50. A zero `MaxTrades` or `UpTo` means no limit.
- `FrameOptions.Color` is off unless you set it; `frameOf` colours by default.
- Times are `int64` milliseconds and every other number is a `float64`, with a pointer where the API can send null.
- `Search` and `Many` return the coins and `Sol` the price, without the `{ results }`, `{ coins }` and `{ usd }`
  wrappers.

## Tests

    go vet ./...
    go test ./...

`cast_test.go` checks `CastOf` and `RolesOf` against `../../spec/cast-vectors.json`, the reference answers every SDK in
this repository is tested against. The film, funders and formatter tests hold what the TypeScript functions return for
the same input, and `client_test.go` runs the client against a local test server.
