package pumvox

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"reflect"
	"sort"
	"testing"
)

// The reference answers every SDK in the repository is tested against.
const vectorsPath = "../../spec/cast-vectors.json"

type vectorCase struct {
	Name    string `json:"name"`
	Options struct {
		Dev       string `json:"dev"`
		FromStart bool   `json:"fromStart"`
	} `json:"options"`
	Trades []Trade         `json:"trades"`
	Cast   json.RawMessage `json:"cast"`
	Roles  json.RawMessage `json:"roles"`
}

func loadVectors(t *testing.T) []vectorCase {
	t.Helper()
	b, err := os.ReadFile(vectorsPath)
	if err != nil {
		t.Fatalf("read the vectors: %v", err)
	}
	var spec struct {
		Cases []vectorCase `json:"cases"`
	}
	if err := json.Unmarshal(b, &spec); err != nil {
		t.Fatalf("parse the vectors: %v", err)
	}
	if len(spec.Cases) == 0 {
		t.Fatal("the vectors hold no cases")
	}
	return spec.Cases
}

// within compares numbers with the vectors' relative tolerance of 1e-9.
func within(a, b float64) bool {
	return a == b || math.Abs(a-b) <= 1e-9*math.Max(math.Abs(a), math.Abs(b))
}

// same compares decoded JSON: the same keys, nulls where the vector has nulls, numbers within the tolerance.
func same(path string, got, want any) error {
	switch w := want.(type) {
	case nil:
		if got != nil {
			return fmt.Errorf("%s = %v, want null", path, got)
		}
	case float64:
		if g, ok := got.(float64); !ok || !within(g, w) {
			return fmt.Errorf("%s = %v, want %v", path, got, w)
		}
	case []any:
		g, ok := got.([]any)
		if !ok || len(g) != len(w) {
			return fmt.Errorf("%s = %v, want %v", path, got, w)
		}
		for i := range w {
			if err := same(fmt.Sprintf("%s[%d]", path, i), g[i], w[i]); err != nil {
				return err
			}
		}
	case map[string]any:
		g, ok := got.(map[string]any)
		if !ok {
			return fmt.Errorf("%s = %v, want an object", path, got)
		}
		keys := make([]string, 0, len(w))
		for k := range w {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			gv, ok := g[k]
			if !ok {
				return fmt.Errorf("%s.%s is missing", path, k)
			}
			if err := same(path+"."+k, gv, w[k]); err != nil {
				return err
			}
		}
		if len(g) != len(w) {
			return fmt.Errorf("%s has keys the vector does not: %v", path, g)
		}
	default:
		if got != want {
			return fmt.Errorf("%s = %v, want %v", path, got, want)
		}
	}
	return nil
}

// keys lists every object key of a JSON document in document order, with its path, so key order can be compared.
func keys(t *testing.T, raw []byte) []string {
	t.Helper()
	var out []string
	var walk func(path string, v json.RawMessage)
	walk = func(path string, v json.RawMessage) {
		d := json.NewDecoder(bytes.NewReader(v))
		tok, err := d.Token()
		if err != nil {
			t.Fatalf("read %s: %v", path, err)
		}
		switch tok {
		case json.Delim('{'):
			for d.More() {
				k, _ := d.Token()
				var sub json.RawMessage
				if err := d.Decode(&sub); err != nil {
					t.Fatalf("read %s: %v", path, err)
				}
				out = append(out, path+"."+k.(string))
				walk(path+"."+k.(string), sub)
			}
		case json.Delim('['):
			for i := 0; d.More(); i++ {
				var sub json.RawMessage
				if err := d.Decode(&sub); err != nil {
					t.Fatalf("read %s: %v", path, err)
				}
				walk(fmt.Sprintf("%s[%d]", path, i), sub)
			}
		}
	}
	walk("", raw)
	return out
}

func TestCastVectors(t *testing.T) {
	for _, c := range loadVectors(t) {
		c := c
		t.Run(c.Name, func(t *testing.T) {
			cast := CastOf(c.Trades, c.Options.Dev, c.Options.FromStart)
			raw, err := json.Marshal(cast)
			if err != nil {
				t.Fatal(err)
			}
			var got, want any
			if err := json.Unmarshal(raw, &got); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(c.Cast, &want); err != nil {
				t.Fatal(err)
			}
			if err := same("cast", got, want); err != nil {
				t.Error(err)
			}
			// the keys come out in the TypeScript order too, so `pumvox cast --json` prints the same document
			if g, w := keys(t, raw), keys(t, c.Cast); !reflect.DeepEqual(g, w) {
				t.Errorf("key order\n got %v\nwant %v", g, w)
			}

			// the vector's roles object is read key by key, because the order a wallet takes its role matters
			var wantRoles Roles
			d := json.NewDecoder(bytes.NewReader(c.Roles))
			if _, err := d.Token(); err != nil {
				t.Fatal(err)
			}
			for d.More() {
				k, _ := d.Token()
				v, _ := d.Token()
				wantRoles = append(wantRoles, WalletRole{Wallet: k.(string), Role: Role(v.(string))})
			}
			gotRoles := RolesOf(cast)
			if len(gotRoles) != len(wantRoles) || (len(wantRoles) > 0 && !reflect.DeepEqual(gotRoles, wantRoles)) {
				t.Errorf("roles\n got %v\nwant %v", gotRoles, wantRoles)
			}
			m := gotRoles.Map()
			if len(m) != len(wantRoles) {
				t.Errorf("role map has %d wallets, want %d", len(m), len(wantRoles))
			}
			for _, r := range wantRoles {
				if m[r.Wallet] != r.Role {
					t.Errorf("role map: %s is %q, want %q", r.Wallet, m[r.Wallet], r.Role)
				}
			}
		})
	}
}

func TestResultOf(t *testing.T) {
	var pd vectorCase
	for _, c := range loadVectors(t) {
		if c.Name == "pump-and-dump" {
			pd = c
		}
	}
	rows := map[string]WalletRow{}
	for _, r := range WalletsOf(pd.Trades) {
		rows[r.Wallet] = r
	}
	if got := ResultOf(rows["B"], nil); got == nil || !within(*got, 95) {
		t.Errorf("a round trip needs no price: got %v, want 95", got)
	}
	if got := ResultOf(rows["H"], nil); got != nil {
		t.Errorf("a holder with no price has no result: got %v", *got)
	}
	p := 0.00001
	// H bought 1,650,000 tokens for $20 in two buys and never sold; resultOf in the TS engine gives -3.5 here
	if got := ResultOf(rows["H"], &p); got == nil || !within(*got, -3.5) {
		t.Errorf("a holder at a price: got %v, want -3.5", got)
	}
	if CastOf(nil, "dev", true) != nil {
		t.Error("no trades should give no cast")
	}
}
