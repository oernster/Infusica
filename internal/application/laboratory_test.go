package application_test

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/dials"
	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/testkit/leafkit"

	"infusica/internal/application"
	"infusica/internal/domain/workings"
	"infusica/testkit"
)

func lab(t *testing.T, view string, puts ...leaves.Preset) leafkit.Page {
	t.Helper()
	return page(t, at(application.Laboratory, view), puts...)
}

// FR-085: seven tools, each with how it is worked out and the way back to its first start.
func TestTheTools(t *testing.T) {
	t.Parallel()
	doors := lab(t, "")
	holds(t, doors, "7 tools")
	for _, view := range []string{"shares", "fresh", "spoon", "grind", "units", "hot-with-mild", "oil-and-water"} {
		reaches(t, doors, at(application.Laboratory, view))
		of, _ := testkit.Book().Leaf(at(application.Laboratory, view), nil)
		last := of.Foot[len(of.Foot)-1]
		if last.Label != "Start again" || last.Act.Kind != leaves.Resets || of.Kind != "Worked out" || of.Middle.Label != "Tools" {
			t.Errorf("%s ends with %q, of the kind %q", view, last.Label, of.Kind)
		}
	}
	turned := with(to("grind.whole", 1000), to("grind.ground", 10))
	if set := pressed(t, at(application.Laboratory, "grind"), turned, "Start again"); len(set) != 0 {
		t.Errorf("Start again leaves %v", set)
	}
}

// FR-086: a setting stays within its limits, which are written under it.
func TestLimits(t *testing.T) {
	t.Parallel()
	rack := testkit.Book().Rack()
	d := rack["mix.mild"]
	if d.Least != 0 || d.Most != 10_000 || rack.At(rack.With(dials.Set{}, "mix.mild", 20_000), "mix.mild") != 10_000 {
		t.Errorf("a mass runs from %d to %d", d.Least, d.Most)
	}
	holds(t, lab(t, "hot-with-mild"), "0 to 10,000 g", "0 to 3,000,000 SHU")
}

// FR-087: the shares of a blend and its masses for any total.
func TestByWeight(t *testing.T) {
	t.Parallel()
	holds(t, lab(t, "own-weights"), "20 g | 50.0%", "10 g | 25.0%")
	holds(t, lab(t, "own-weights", to("shares.want", 80)), "50.0% | 40 g", "25.0% | 20 g")
	holds(t, lab(t, "own-weights", to("own.gram.0", 10)), "33.3%", "The shares shown are rounded")
	holds(t, lab(t, "shares"), "33.3%", "4. Dried parsley", "56.7 g")
	of := testkit.Book()
	offered := lab(t, "shares-of")
	for _, a := range offered.Acts {
		if a.Kind == leaves.Goes && len(a.Sets) == 1 {
			one, _ := of.Leaf(a.Link, with(a.Sets...))
			if !strings.Contains(leafkit.Of(one).Says(), "Share") {
				t.Errorf("%v shows no shares", a.Sets)
			}
		}
	}
	holds(t, lab(t, "own-weights", to("own.many", 5), to("own.gram.3", 0)), "No weight yet", "part 4, clove")
	holds(t, lab(t, "own-weights", to("own.gram.0", 0), to("own.gram.1", 0), to("own.gram.2", 0)), "No weight yet", "part 1, ")
	holds(t, lab(t, "own-weights", to("own.many", 6)), "One part less")
}

// FR-088: shares that make no whole weigh out nothing until the reader stretches them.
func TestNoWhole(t *testing.T) {
	t.Parallel()
	link := at(application.Laboratory, "own-shares")
	missing := lab(t, "own-shares")
	holds(t, missing, "Missing", "5%", "nothing is weighed out yet", "Add a part")
	holds(t, page(t, link, to("own.share.0", 8000)), "Too much", "25%")
	set := pressed(t, link, nil, "Stretch to 100%")
	of, _ := testkit.Book().Leaf(link, set)
	holds(t, leafkit.Of(of), "The shares make", "100%", " g")
	set = pressed(t, link, with(to("own.share.0", 0), to("own.share.1", 0), to("own.share.2", 0)), "Add a part")
	if testkit.Book().Rack().At(set, "own.many") != 4 {
		t.Errorf("a part more is %v", set)
	}
	none, _ := testkit.Book().Leaf(link, with(to("own.share.0", 0), to("own.share.1", 0), to("own.share.2", 0)))
	if slices.ContainsFunc(none.Foot, func(b leaves.Button) bool { return b.Label == "Stretch to 100%" }) {
		t.Error("nothing can be stretched")
	}
	part := leaves.At(application.Laboratory, "own-part", "0")
	part.With = "own-shares"
	holds(t, page(t, part), "Choose part 1")
	chosen := false
	for _, p := range every(t, part) {
		chosen = chosen || strings.Contains(p.Says(), "chosen")
	}
	if !chosen {
		t.Error("the part in use is not marked in the list")
	}
	holds(t, page(t, link, to("own.many", 6)), "6. Nutmeg")
	of, _ = testkit.Book().Leaf(link, with(to("own.what.1", placeIn("yomogi"))))
	holds(t, leafkit.Of(of), "No photograph that may be shown was found.")
}

// placeIn is where an entry stands on the dials that choose among all of them.
func placeIn(id string) int {
	of := testkit.Held().Almanac
	one := of.Of("herb").One(id)
	if one == nil {
		one = of.Of("spice").One(id)
	}
	for i := range len(ids("herb")) + len(ids("spice")) {
		at, _ := testkit.Book().Leaf(at(application.Compare, ""), with(to("compare.first", i), to("compare.second", 0)))
		if strings.HasPrefix(at.Title, one.Name+" beside ") || i == 0 && strings.HasPrefix(at.Title, one.Name) {
			return i
		}
	}
	return -1
}

// FR-089, FR-090: the fresh for the dried by dry matter; what has not both figures is not offered.
func TestFreshForDried(t *testing.T) {
	t.Parallel()
	holds(t, lab(t, "fresh"), "13.2 g", "It says nothing of flavour", "8 to choose")
	holds(t, lab(t, "fresh", to("fresh.way", 1), to("fresh.fresh", 132)), "Dried", "4.99 g")
	basil := 0
	for i := range 8 {
		one := lab(t, "fresh", to("fresh.herb", i))
		if strings.Contains(one.Says(), "Herb or spice | Basil") {
			basil++
			holds(t, one, "11.29 g")
		}
		lacks(t, one, "Saffron")
	}
	if basil != 1 {
		t.Errorf("basil is offered %d times", basil)
	}
}

// FR-092, NFR-ACCURATE-002: spoons by the American table, of that food in that form.
func TestSpoons(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		quarters int
		want     string
	}{"Cumin seed": {8, "4.2 g"}, "Turmeric": {2, "1.5 g"}, "Basil, dried, leaves": {6, "1.05 g"}} {
		i := slices.IndexFunc(testkit.Held().Spoons, func(s workings.Spoon) bool { return strings.HasPrefix(s.Name(), name) })
		if i < 0 {
			t.Fatalf("%s is not in the table", name)
		}
		holds(t, lab(t, "spoon", to("spoon.food", i), to("spoon.spoons", c.quarters)), "About | "+c.want)
	}
	holds(t, lab(t, "spoon"), "4.93 mL", "The table rests on a few weighings", "Thyme, leaves", "Thyme, ground")
	holds(t, lab(t, "spoon", to("spoon.way", 1)), "About | 3 teaspoons", "Spoons to grams")
	holds(t, lab(t, "spoon", to("spoon.spoons", 1)), "¼")
	bare := 0
	for i := range testkit.Held().Spoons {
		if of, _ := testkit.Book().Leaf(at(application.Laboratory, "spoon"), with(to("spoon.food", i))); len(of.Foot) == 3 {
			bare++
		}
	}
	if bare == 0 {
		t.Error("every food of the table has a page")
	}
}

// FR-093: how much the surface grows; what is ground is never wider than the whole.
func TestGrinding(t *testing.T) {
	t.Parallel()
	holds(t, lab(t, "grind"), "10 times as much", "Balls from one | 1,000", "Real powder is not balls")
	holds(t, lab(t, "grind", to("grind.ground", 1000)), "Surface | 1 times as much", "still 10 mm")
	holds(t, lab(t, "grind", to("grind.whole", 20)), "Ground to | 0.2 mm across")
	holds(t, lab(t, "grind", to("grind.ground", 1)), "drawn too large")
	if d := testkit.Book().Rack()["grind.ground"]; d.Least < 1 {
		t.Errorf("a width of %d can be set", d.Least)
	}
}

// FR-094: heat units from three contents; those of fresh fruit are refused until its water is given.
func TestHeatUnits(t *testing.T) {
	t.Parallel()
	holds(t, lab(t, "units"), "194,600 SHU", "194,591.9", "16.1 × 5,220 = 84,040")
	holds(t, lab(t, "units", to("units.basis", 1)), "Refused", "water?", "not given")
	holds(t, lab(t, "units", to("units.basis", 1), to("units.water", 90)), "1,946,000 SHU")
	holds(t, lab(t, "units", to("units.capsaicin", 0), to("units.dihydro", 0), to("units.nordihydro", 0)), "0 SHU")
	samples := lab(t, "units-of")
	holds(t, samples, "none of the three was detected, so there is nothing to work out")
	for _, a := range samples.Acts {
		if len(a.Sets) == 4 {
			holds(t, page(t, a.Link, a.Sets...), "The paper that measured it prints")
		}
	}
}

// FR-095, FR-096: the heat of a mixture; what has no heat units is refused with why.
func TestHotWithMild(t *testing.T) {
	t.Parallel()
	holds(t, lab(t, "hot-with-mild"), "3,000 SHU", "not of what a tongue feels", "10 in 100")
	holds(t, lab(t, "hot-with-mild", to("mix.added", 1)), "the third: 9 in 100", "Without the third", "3,182 SHU")
	holds(t, lab(t, "hot-with-mild", to("mix.mild", 0), to("mix.hot", 0)), "Refused", "There is nothing in the bowl.")
	holds(t, lab(t, "hot-with-mild", to("mix.heat", 0)), "it adds none")
	var all strings.Builder
	for _, p := range every(t, at(application.Laboratory, "hot-of")) {
		all.WriteString(p.Says())
	}
	for _, want := range []string{"Pasilla | refused: no paper that we read measured its heat", "Black pepper | refused: it burns by another molecule, so it has no Scoville units"} {
		if !strings.Contains(all.String(), want) {
			t.Errorf("%q is not in the list", want)
		}
	}
}

// FR-097: how much of a molecule settles in the oil.
func TestOilAndWater(t *testing.T) {
	t.Parallel()
	holds(t, lab(t, "oil-and-water"), "for octanol", "worked out by PubChem", "62 with a figure", "95%")
	holds(t, lab(t, "oil-and-water", to("water.oil", 0), to("water.water", 0)), "Refused", "The pan is empty.")
	offered := map[string]leaves.Act{}
	for _, p := range every(t, at(application.Laboratory, "oil-of")) {
		for _, a := range p.Acts {
			if len(a.Sets) == 1 {
				one := page(t, a.Link, a.Sets...)
				for _, w := range one.Words {
					if strings.HasPrefix(w, "XLogP3 of ") {
						offered[strings.TrimPrefix(w, "XLogP3 of ")] = a
					}
				}
			}
		}
	}
	if len(offered) != 62 {
		t.Errorf("%d molecules are offered", len(offered))
	}
	holds(t, page(t, at(application.Laboratory, "oil-and-water"), offered["beta-carotene"].Sets...), "over 99%")
	holds(t, page(t, at(application.Laboratory, "oil-and-water"), offered["tartaric acid"].Sets...), "under 1%")
	link := at(application.Laboratory, "oil-and-water")
	set := dials.Set{}
	for _, want := range []int{100, 500, 10} {
		set = pressed(t, link, set, "Change the pan")
		if got := testkit.Book().Rack().At(set, "water.oil"); got != want {
			t.Errorf("the pan has %d mL of oil, not %d", got, want)
		}
	}
}

// FR-072: a recipe made more or less turns no spoon into a mass and grows neither time nor heat.
func TestMoreOrLess(t *testing.T) {
	t.Parallel()
	times := lab(t, "times")
	holds(t, times, "The time and the heat do not grow with them")
	twice := false
	for i := range testkit.Held().Almanac.Recipes.All() {
		for by := range 4 {
			of, _ := testkit.Book().Leaf(at(application.Laboratory, "times"), with(to("times.recipe", i), to("times.over", by)))
			said := leafkit.Of(of).Says()
			twice = twice || regexp.MustCompile(`(^|\| )4 cups`).MatchString(said)
		}
	}
	if !twice {
		t.Error("no two cups become four")
	}
}

// NFR-DIGITS-001: a result shows at most four digits that mean anything.
func TestDigitsOfResults(t *testing.T) {
	t.Parallel()
	number := regexp.MustCompile(`\d[\d,]*\.?\d*`)
	for view, puts := range map[string][][]leaves.Preset{
		"fresh": {{to("fresh.dried", 37)}, {to("fresh.dried", 99_999)}}, "spoon": {{to("spoon.spoons", 7)}}, "grind": {{to("grind.whole", 733), to("grind.ground", 41)}}, "units": {{to("units.capsaicin", 1234)}}, "hot-with-mild": {{to("mix.mild", 77), to("mix.hot", 13)}},
	} {
		for _, put := range puts {
			of, _ := testkit.Book().Leaf(at(application.Laboratory, view), with(put...))
			for _, block := range of.Tall {
				big, is := block.(leaves.Big)
				if !is {
					continue
				}
				digits := strings.Trim(strings.NewReplacer(",", "", ".", "").Replace(number.FindString(big.Value)), "0")
				if len(digits) > 4 {
					t.Errorf("%s shows %q", view, big.Value)
				}
			}
		}
	}
}

// FR-009: a setting stays while other pages are looked at.
func TestASettingStays(t *testing.T) {
	t.Parallel()
	kept := &commonkit.Kept[dials.Set]{}
	desk := leafkit.Desk(testkit.Book(), kept)
	for _, a := range []leaves.Act{leaves.To(at(application.Laboratory, "fresh")), leaves.Put(to("fresh.dried", 200)), leaves.To(at(application.Herbs, "")), leaves.To(at(application.Laboratory, "fresh"))} {
		desk.Do(a)
	}
	if now := testkit.Book().Rack().At(kept.State, "fresh.dried"); now != 200 {
		t.Errorf("the dried is %d", now)
	}
}
