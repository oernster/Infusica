package heat

import (
	"errors"
	"math"
	"testing"
)

const near = 1e-9

func same(t *testing.T, what string, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > near*math.Max(1, math.Abs(want)) {
		t.Errorf("%s: %v, not %v", what, got, want)
	}
}

var (
	jalapeno = Chilli{ID: "jalapeno", Samples: []Sample{{SHU: 303602.5}, {SHU: 263, Low: true}}, Low: 4000, High: 8500}
	within   = Chilli{ID: "within", Samples: []Sample{{SHU: 9000}, {SHU: 5000}}, Low: 4000, High: 8500}
	sweet    = Chilli{ID: "sweet", Samples: []Sample{{None: true}}}
	quoted   = Chilli{ID: "quoted", Low: 10, High: 20}
)

// FR-040, FR-041: what is measured, what is quoted and whether every sample lies outside.
func TestAChilli(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		of                        Chilli
		quoted, measured, outside bool
	}{{jalapeno, true, true, true}, {within, true, true, false}, {sweet, false, true, false}, {quoted, true, false, false}} {
		if c.of.Quoted() != c.quoted || c.of.Measured() != c.measured || c.of.Outside() != c.outside {
			t.Errorf("%s: quoted %v, measured %v, outside %v", c.of.ID, c.of.Quoted(), c.of.Measured(), c.of.Outside())
		}
	}
	of := []Chilli{jalapeno, quoted}
	if One(of, "quoted").High != quoted.High || One(of, "none").ID != "" {
		t.Error("a chilli is not found by its ID")
	}
}

// FR-094, NFR-ACCURATE-002: the cases worked out in two ways apart from the app, de árbol among them; each molecule adds its own.
func TestUnits(t *testing.T) {
	t.Parallel()
	same(t, "Don Julio", Amounts{Capsaicin: 8.03, Dihydro: 9.39, Nordihydro: 2.48}.Units(), 303526)
	same(t, "Don Matias", Amounts{Capsaicin: .29, Dihydro: .77, Nordihydro: .25}.Units(), 19391)
	same(t, "chiltepín", Amounts{Capsaicin: 15.36, Dihydro: 13.39, Nordihydro: 2.17}.Units(), 483056)
	of := Amounts{Capsaicin: 5.22, Dihydro: 6.25, Nordihydro: 1.07}
	same(t, "de árbol", of.Units(), 194618)
	added := of.Added()
	same(t, "capsaicin", added[0], 84042)
	same(t, "all", added[0]+added[1]+added[2], of.Units())
	same(t, "none", Amounts{}.Units(), 0)
}

// FR-094: a fresh fruit is reckoned again as a dry one by its water, which has to be given.
func TestDry(t *testing.T) {
	t.Parallel()
	dry, err := Amounts{Capsaicin: 1, Dihydro: 2, Nordihydro: 3}.Dry(90)
	if err != nil {
		t.Fatal(err)
	}
	same(t, "capsaicin", dry.Capsaicin, 10)
	same(t, "dihydrocapsaicin", dry.Dihydro, 20)
	same(t, "nordihydrocapsaicin", dry.Nordihydro, 30)
	for _, water := range []float64{0, -1, 100, 101} {
		if _, err := (Amounts{Capsaicin: 1}).Dry(water); !errors.Is(err, ErrWater) {
			t.Errorf("%v%% of water: %v", water, err)
		}
	}
}

// FR-095, NFR-ACCURATE-002: a mixture by the weight of its parts; nothing has no heat.
func TestMixed(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		of   []Part
		want float64
	}{
		{[]Part{{Grams: 90}, {Grams: 10, SHU: 30000}}, 3000}, {[]Part{{Grams: 50}, {Grams: 30}, {Grams: 20, SHU: 194591.9}}, 38918.38}, {[]Part{{Grams: 1, SHU: 2500}, {Grams: 1, SHU: 50000}}, 26250},
	} {
		got, err := Mixed(c.of...)
		if err != nil {
			t.Fatal(err)
		}
		same(t, "a mixture", got, c.want)
	}
	if _, err := Mixed(Part{SHU: 5}); !errors.Is(err, ErrNothing) {
		t.Errorf("nothing at all: %v", err)
	}
}

// FR-096: one that no paper measured and one that burns by another molecule are refused in words of their own.
func TestTakes(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		of    Chilli
		other bool
		want  error
	}{{jalapeno, false, nil}, {quoted, false, ErrNotMeasured}, {sweet, false, ErrNotMeasured}, {Chilli{ID: "pepper"}, true, ErrOtherBurn}} {
		if err := Takes(c.of, c.other); !errors.Is(err, c.want) {
			t.Errorf("%s: %v, not %v", c.of.ID, err, c.want)
		}
	}
}
