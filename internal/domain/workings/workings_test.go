package workings

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"
	"testing"
)

const near = 1e-9

func same(t *testing.T, what string, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > near*math.Max(1, math.Abs(want)) {
		t.Errorf("%s: %v, not %v", what, got, want)
	}
}

func all(t *testing.T, what string, got, want []float64) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s: %v, not %v", what, got, want)
	}
	for i := range got {
		same(t, fmt.Sprint(what, " ", i+1), got[i], want[i])
	}
}

// given are the numbers a case is given, one or a list, written as numbers or as words.
type given map[string]any

func (g given) of(t *testing.T, name string) []float64 {
	t.Helper()
	list, is := g[name].([]any)
	if !is {
		list = []any{g[name]}
	}
	var out []float64
	for _, x := range list {
		v, err := strconv.ParseFloat(fmt.Sprint(x), 64)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		out = append(out, v)
	}
	return out
}

func (g given) one(t *testing.T, name string) float64 { return g.of(t, name)[0] }

//go:embed testdata/calculators.json
var calculated []byte

// NFR-ACCURATE-002: every case that was worked out in two ways apart from the app.
func TestTheReferenceCases(t *testing.T) {
	t.Parallel()
	var held struct {
		Cases []struct {
			Tool, Unit string
			Given      given
			Result     any
		}
	}
	if err := json.Unmarshal(calculated, &held); err != nil {
		t.Fatal(err)
	}
	checked := map[string]int{}
	for i, c := range held.Cases {
		what := fmt.Sprintf("case %d, %s, %s", i+1, c.Tool, c.Unit)
		want := given{"of": c.Result}.of(t, "of")
		var got []float64
		var err error
		switch c.Tool {
		case "shares":
			got, err = Shares(c.Given.of(t, "grams"))
			if c.Given["shown_with_decimals"] != nil { // what the shares as they are shown lack of a whole
				for i := range got {
					got[i] = math.Round(got[i]*10) / 10
				}
				got = []float64{Missing(got)}
			}
		case "percentages":
			got, err = Weighed(c.Given.of(t, "shares"), c.Given.one(t, "wanted_g"))
		case "scale":
			var shares []float64
			if shares, err = Shares(c.Given.of(t, "grams")); err == nil {
				got, err = Weighed(shares, c.Given.one(t, "wanted_g"))
			}
		case "dry-matter":
			var one float64
			one, err = Fresh(c.Given.one(t, "water_fresh"), c.Given.one(t, "water_dried"))
			got = []float64{one}
		case "between-oil-and-water":
			var one float64
			one, err = InOil(c.Given.one(t, "logP"), c.Given.one(t, "oil_mL"), c.Given.one(t, "water_mL"))
			got = []float64{one}
		case "sphere":
			if c.Given["density_g_per_cm3"] != nil {
				continue // the tool asks for no density
			}
			var one float64
			one, err = Surface(c.Given.one(t, "d_mm"))
			got = []float64{one}
		default:
			continue // the heat units have their own test; the rest is of no tool of this release
		}
		if err != nil {
			t.Errorf("%s: %v", what, err)
			continue
		}
		checked[c.Tool]++
		all(t, what, got, want)
	}
	for tool, n := range map[string]int{"shares": 4, "percentages": 3, "scale": 3, "dry-matter": 4, "between-oil-and-water": 4, "sphere": 3} {
		if checked[tool] != n {
			t.Errorf("%d cases of %s were checked, not %d", checked[tool], tool, n)
		}
	}
}

// FR-087, FR-088: shares that make no whole say what they lack and give no weights.
func TestSharesThatMakeNoWhole(t *testing.T) {
	t.Parallel()
	if _, err := Shares([]float64{0, 0}); !errors.Is(err, ErrNothing) {
		t.Errorf("no weight at all: %v", err)
	}
	for _, c := range []struct {
		of   []float64
		want float64
	}{{[]float64{50, 25, 20}, 5}, {[]float64{50, 25, 25.05}, 0}, {[]float64{33.3, 33.3, 33.3}, .1}, {[]float64{60, 60}, -20}} {
		same(t, fmt.Sprint(c.of), Missing(c.of), c.want)
	}
	if _, err := Weighed([]float64{50, 25, 20}, 60); !errors.Is(err, ErrNotWhole) {
		t.Errorf("95%% are weighed: %v", err)
	}
}

// FR-088: stretched shares keep their proportions and make a whole to the last hundredth.
func TestStretched(t *testing.T) {
	t.Parallel()
	for _, of := range [][]float64{{50, 25, 20}, {1, 1, 1}, {99, 2, 3, 4, 5, 6, 7}, {.1}} {
		got, err := Stretched(of)
		if err != nil {
			t.Fatal(err)
		}
		same(t, fmt.Sprint(of), sum(got), whole)
		for i := range got {
			if want := whole * of[i] / sum(of); math.Abs(got[i]-want) > 1./Finest {
				t.Errorf("%v: %v, not near %v", of, got[i], want)
			}
		}
	}
	got, _ := Stretched([]float64{1, 1, 1})
	all(t, "three alike", got, []float64{33.34, 33.33, 33.33})
	if _, err := Stretched([]float64{0}); !errors.Is(err, ErrNothing) {
		t.Errorf("nothing is stretched: %v", err)
	}
}

// FR-089: no water below none, none that is all; a kind of the table has its ratio.
func TestFresh(t *testing.T) {
	t.Parallel()
	for _, w := range [][2]float64{{100, 10}, {-1, 10}, {90, 100}, {90, -1}} {
		if _, err := Fresh(w[0], w[1]); !errors.Is(err, ErrWater) {
			t.Errorf("water of %v: %v", w, err)
		}
	}
	same(t, "thyme", Water{Fresh: 65.11, Dried: 7.79}.Ratio(), (100-7.79)/(100-65.11))
}

// FR-093: no ball has a width of none.
func TestNoWidth(t *testing.T) {
	t.Parallel()
	if _, err := Surface(0); !errors.Is(err, ErrWidth) {
		t.Errorf("a surface of none: %v", err)
	}
	for _, w := range [][2]float64{{0, 1}, {1, 0}} {
		if _, _, err := Ground(w[0], w[1]); !errors.Is(err, ErrWidth) {
			t.Errorf("ground from %v: %v", w, err)
		}
	}
	surface, balls, err := Ground(5, .5)
	if err != nil {
		t.Fatal(err)
	}
	same(t, "the surface", surface, 10)
	same(t, "the balls", balls, 1000)
}

// FR-097: with no oil and no water there is nothing to share out in; with one of them it is all in that.
func TestInOil(t *testing.T) {
	t.Parallel()
	if _, err := InOil(3, 0, 0); !errors.Is(err, ErrNothing) {
		t.Errorf("an empty pan: %v", err)
	}
	for _, c := range [][3]float64{{10, 0, 1}, {0, 10, 0}} {
		got, err := InOil(3, c[0], c[1])
		if err != nil {
			t.Fatal(err)
		}
		same(t, fmt.Sprint(c), got, c[2])
	}
}

// FR-092: the name of a spoon has its form where the table gives one.
func TestASpoon(t *testing.T) {
	t.Parallel()
	for want, s := range map[string]Spoon{"Cumin, whole": {Food: "Cumin", Form: "whole"}, "Saffron": {Food: "Saffron"}} {
		if s.Name() != want {
			t.Errorf("%q, not %q", s.Name(), want)
		}
	}
}
