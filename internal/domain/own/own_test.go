package own

import (
	"math"
	"slices"
	"testing"
	"time"

	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/record"
)

func part(name, grams, price string) record.Ingredient {
	return record.Ingredient{Name: name, Grams: grams, Price: price}
}

// A part with no weight has no share and is no part of the whole that the others are shares of.
func TestTheSharesOfABlend(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		of   []record.Ingredient
		want []Share
	}{
		"all weighed":     {[]record.Ingredient{part("Cumin", "30", ""), part("Clove", "10", "")}, []Share{{75, true}, {25, true}}},
		"one not weighed": {[]record.Ingredient{part("Cumin", "30", ""), part("Bay leaf", "", ""), part("Clove", "10", "")}, []Share{{75, true}, {}, {25, true}}},
		"none weighed":    {[]record.Ingredient{part("Cumin", "", "")}, []Share{{}}},
		"nothing":         {nil, []Share{}},
	} {
		if got := ByWeight(c.of); !slices.Equal(got, c.want) {
			t.Errorf("%s: %v", name, got)
		}
	}
	dear := []record.Ingredient{part("Saffron", "1", "3000"), part("Salt", "100", "10"), part("Sumac", "5", "")}
	if got := Priced(dear); len(got) != 2 || len(dear) != 3 {
		t.Errorf("priced: %v of %v", got, dear)
	}
}

// Two parts of one name, one whole and one ground, count together beside another blend.
func TestBlendsTogether(t *testing.T) {
	t.Parallel()
	a := []record.Ingredient{part("Cumin", "10", ""), part("Clove", "10", ""), part("cumin", "20", "")}
	b := []record.Ingredient{part("Clove", "", ""), part("Ginger", "5", "")}
	if got := Together(a, b); !slices.Equal(got, []string{"Cumin", "Clove", "Ginger"}) {
		t.Errorf("together: %v", got)
	}
	if got := ShareOf("cumin", a); got != (Share{75, true}) {
		t.Errorf("cumin: %v", got)
	}
	if ShareOf("clove", b).Known || !Holds("clove", b) || Holds("cumin", b) {
		t.Error("what is not weighed is told wrongly")
	}
}

func TestWhatChangedSince(t *testing.T) {
	t.Parallel()
	then := []record.Ingredient{part("Cumin", "30", ""), part("Salt", "5", ""), part("Clove", "", ""), part("Ginger", "4", "")}
	now := []record.Ingredient{part("Cumin", "20", ""), part("Clove", "2", ""), part("Ginger", "4", ""), part("Nutmeg", "1", "")}
	got := Since(then, now)
	want := []Change{{Name: "Cumin", Then: 30, Now: 20, ThenKnown: true, NowKnown: true}, {Name: "Clove", Now: 2, NowKnown: true}}
	if !slices.Equal(got.In, []string{"Nutmeg"}) || !slices.Equal(got.Out, []string{"Salt"}) || !slices.Equal(got.Weighed, want) {
		t.Errorf("changed: %+v", got)
	}
	if !Since(then, then).None() || got.None() || len(got.Formed) > 0 {
		t.Error("what did not change is told wrongly")
	}
}

// FR-100: a part that goes in in another form is a change, though it weighs the same.
func TestAnotherForm(t *testing.T) {
	t.Parallel()
	formed := func(name, form string) record.Ingredient {
		return record.Ingredient{Name: name, Grams: "5", Form: form}
	}
	then := []record.Ingredient{formed("Cumin", "whole"), formed("Clove", ""), formed("Ginger", "cut"), formed("ginger", "ground"), formed("Ginger", "cut")}
	now := []record.Ingredient{formed("Cumin", "ground"), formed("Clove", ""), formed("Ginger", "cut"), formed("Ginger", "cut"), formed("Ginger", "cut")}
	want := []Formed{{"Cumin", "whole", "ground"}, {"Ginger", "cut and ground", "cut"}}
	if got := Since(then, now); !slices.Equal(got.Formed, want) || got.None() || len(got.Weighed) > 0 {
		t.Errorf("formed: %+v", got)
	}
}

func TestADayThroughItsYear(t *testing.T) {
	t.Parallel()
	const near = 1e-9
	for day, want := range map[dates.Date]float64{
		{Year: 2026, Month: time.January, Day: 1}: 0, {Year: 2026, Month: time.July, Day: 1}: 6,
		{Year: 2028, Month: time.February, Day: 29}: 1 + 28./29, {Year: 2026, Month: time.December, Day: 31}: 11 + 30./31,
	} {
		if got := Through(day); math.Abs(got-want) > near {
			t.Errorf("%v is %v months through, not %v", day, got, want)
		}
	}
}
