package application_test

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/harvests"

	"infusica/internal/application"
	"infusica/testkit"
)

// FR-057, FR-058, FR-059: the garden in the words and the figures of two old books.
func TestTheGarden(t *testing.T) {
	t.Parallel()
	garden := page(t, at(application.Garden, ""))
	holds(t, garden, "8 to 10 in", "1 to 1½ ft", "The 25 plants")
	basil := page(t, leaves.At(application.Garden, "bed", "basil"))
	holds(t, basil, "The book of 1946", "3 feet (91 cm)", "The book of 1912", "15 to 18 inches (38 to 46 cm)", "12 inches (30 cm)")
	bare := 0
	for _, id := range testkit.Held().Garden.Plants() {
		if strings.Contains(page(t, leaves.At(application.Garden, "bed", id)).Says(), "No bed is drawn: this book gives no distance between its rows.") {
			bare++
		}
	}
	if bare == 0 {
		t.Error("no book leaves out how far apart the rows are")
	}
	seeds := page(t, at(application.Garden, "seeds"))
	holds(t, seeds, "Each dot is a thousand seeds in an ounce")
	for _, o := range testkit.Held().Garden.Seeds {
		holds(t, seeds, o.Name+" | "+leaves.Exact(float64(o.Seeds)))
	}
	if on := ways(every(t, at(application.Garden, "plants")), "bed"); len(on) != 25 {
		t.Errorf("%d plants", len(on))
	}
	if on := ways(every(t, at(application.Garden, "works")), "work"); len(on) != 10 {
		t.Errorf("%d works", len(on))
	}
}

// FR-060: nobody is told how to know a wild plant nor given a month for a garden of their own.
func TestNoCalendar(t *testing.T) {
	t.Parallel()
	month := regexp.MustCompile(`\b(January|February|March|April|June|July|August|September|October|November|December)\b`)
	for _, view := range []string{"", "plants", "seeds", "works"} {
		if said := page(t, at(application.Garden, view)).Says(); month.MatchString(said) {
			t.Errorf("%q names a month: %.200s", view, said)
		}
	}
}

// FR-062, FR-063, FR-064: the places, told apart by what they were, with the islands on a map of their own.
func TestThePlaces(t *testing.T) {
	t.Parallel()
	world := page(t, at(application.World, ""))
	holds(t, world, "56 places", "Every mark stands for a town or an island, never for all of a country's fields.")
	if on := ways(every(t, at(application.World, "places")), "at"); len(on) != 56 {
		t.Errorf("the list has %d places", len(on))
	}
	for _, a := range world.Acts { // each tap opens a place or the list of those near it
		if a.Kind == leaves.Goes && a.Link.View == "places" && a.Link.ID != "" {
			holds(t, page(t, a.Link), "Places near ")
		}
	}
	holds(t, page(t, at(application.World, "islands")), "Ternate", "Tidore", "Ambon", "Banda", "Run", "they are not the way sailed", "1843")
	banda := see(t, "place/banda-islands")
	holds(t, banda, "1621", "The conquest of Banda", "The islands, mapped")
	goes(t, banda, "moment/the-conquest-of-banda")
}

// FR-065, FR-066: the harvests as FAO counts them, never added up by us.
func TestTheHarvests(t *testing.T) {
	t.Parallel()
	holds(t, page(t, at(application.World, "harvest")), "World harvest, 2024", "Nutmeg, mace, cardamom", "Saffron and turmeric have none")
	holds(t, page(t, at(application.World, "words")), "nutmeg, mace and green cardamom", "Ceylon cinnamon and cassia", "What is not counted is not known; it is not nothing.")
	for _, c := range testkit.Held().Crops {
		one := page(t, leaves.At(application.World, "crop", c.ID))
		holds(t, one, c.Item)
		estimated := strings.Trim(c.World.Flags, string(harvests.Official)) != ""
		if strings.Contains(one.Says(), "estimated or worked out") != estimated {
			t.Errorf("%s: an estimate is not marked", c.ID)
		}
		for _, g := range c.Top {
			if g.Name == "China" {
				t.Errorf("%s: China stands without which rows it is", c.ID)
			}
		}
	}
	holds(t, page(t, leaves.At(application.World, "crop", "pepper")), "Mainland China is a row by itself")
	old := changed(t, func(h *application.Held) {
		for i := range h.Crops {
			h.Crops[i].World.Flags = strings.Repeat(string(harvests.Official), len(h.Crops[i].World.Flags))
		}
	}, leaves.At(application.World, "crop", "cloves"))
	lacks(t, old, "estimated or worked out")
	names := 0
	for _, p := range every(t, at(application.World, "protected")) {
		for _, w := range p.Words {
			if strings.HasSuffix(w, ", designation of origin") || strings.HasSuffix(w, ", geographical indication") {
				names++
			}
		}
	}
	if want := 2 * len(testkit.Held().Protected); names != want { // in both layouts
		t.Errorf("%d rows of protected names, not %d", names, want)
	}
	holds(t, page(t, at(application.World, "protected")), "1 December 2009")
}

// FR-068, FR-069, FR-070, FR-076: ways, tools and faults in the kitchen.
func TestTheKitchen(t *testing.T) {
	t.Parallel()
	holds(t, page(t, at(application.Kitchen, "")), "103, each whole", "11 ways: steep, temper, dry")
	temper := see(t, "method/temper")
	goes(t, temper, "spice/cumin", "herb/curry-leaf", "blend/panch-phoron")
	holds(t, page(t, at(application.Kitchen, "tools")), "Mortar and pestle", "Burr mill", "Nutmeg grater", "Grind and surface")
	for _, id := range ids("fault") {
		holds(t, see(t, "fault/"+id), "None is certain")
	}
	for view, want := range map[string]string{"methods": "method", "faults": "fault", "all-tools": "tool"} {
		if on := ways(every(t, at(application.Kitchen, view)), want); len(on) != len(ids(want)) {
			t.Errorf("%q has %d of %d", view, len(on), len(ids(want)))
		}
	}
}

// FR-071, FR-072: each recipe is in the list once and is whole, with what it is led by.
func TestTheRecipes(t *testing.T) {
	t.Parallel()
	list := page(t, at(application.Kitchen, "recipes"))
	holds(t, list, "Led by herbs", "50", "Led by spices", "53")
	on := map[string]int{}
	for from := 0; from < 53; from += 8 {
		at := at(application.Kitchen, "recipes")
		at.From = from
		seen := map[string]bool{}
		for _, a := range page(t, at).Acts {
			if a.Link.View == "recipe" && !seen[a.Link.ID] {
				seen[a.Link.ID] = true
				on[a.Link.ID]++
			}
		}
	}
	for _, r := range testkit.Held().Almanac.Recipes.All() {
		if on[r.ID] != 1 {
			t.Errorf("%s is in the list %d times", r.ID, on[r.ID])
		}
		whole := page(t, leads(almanac.RecipeSort+"/"+r.ID))
		for _, a := range r.Amounts {
			if !strings.Contains(whole.Says(), strings.TrimSpace(a)) && len(r.Amounts) < 12 {
				t.Errorf("%s has no line %q", r.ID, a)
			}
		}
	}
	if len(on) != 103 {
		t.Errorf("%d recipes are listed", len(on))
	}
	holds(t, page(t, at(application.Kitchen, "kinds")), "Dry blends", "31 recipes")
	holds(t, see(t, "recipe/pesto-i"), "Pesto, the blend")
	holds(t, page(t, leaves.At(application.Kitchen, "recipes", "curry")), "Recipes for curry powder")
	holds(t, page(t, leaves.At(application.Kitchen, "recipes", "drink")), "Drinks")
}

var (
	oil      = regexp.MustCompile(`(?i)\b(oils?|ghee)\b`)
	aromatic = regexp.MustCompile(`(?i)\b(garlic|herbs?|italian seasoning|basil|parsley|cilantro|coriander lea|mint|rosemary|thyme|oregano|dill|sage|tarragon|chives?|culantro|marjoram|curry leaves)\b`)
)

// FR-073, FR-074: the words of the CDC stand whole on every recipe that keeps or serves garlic or a herb in oil. One that
// has both and not the words has its reason written down; no other has a reason.
func TestTheWarningOnOil(t *testing.T) {
	t.Parallel()
	const words = "Refrigerate homemade oils made with garlic or herbs. Throw the oils away after 4 days."
	h := testkit.Held()
	reasons := map[string]string{}
	for _, l := range h.Led {
		reasons[l.ID] = l.Apart
	}
	warned, apart := 0, 0
	for _, r := range h.Almanac.Recipes.All() {
		of := strings.Join(append(slices.Clone(r.Amounts), r.Steps...), " ")
		both := oil.MatchString(of) && aromatic.MatchString(of)
		said, why := strings.Contains(see(t, "recipe/"+r.ID).Says(), words), reasons[r.ID] != ""
		if both != (said != why) || said && why {
			t.Errorf("%s: oil with garlic or a herb %v, warned %v, a reason %v", r.ID, both, said, why)
		}
		if said {
			warned++
		}
		if why {
			apart++
		}
	}
	if warned != 23 || apart != 5 || reasons["rosemary-bread"] == "" {
		t.Errorf("%d recipes carry the warning, %d have a reason not to", warned, apart)
	}
	holds(t, page(t, at(application.Kitchen, "safety")), words, "The FDA is not recommending", "Food Standards Agency")
	if on := ways(every(t, leaves.At(application.Kitchen, "recipes", "oil")), "recipe"); len(on) != warned {
		t.Errorf("%d recipes are listed as having oil", len(on))
	}
}

// FR-075, FR-083: the allergens and the laws in the words of the authorities.
func TestTheLaws(t *testing.T) {
	t.Parallel()
	holds(t, see(t, "law/allergens-uk"), "Celery", "Mustard", "Sesame", "says of nothing that none of them is in it")
	labels := page(t, at(application.Kitchen, "laws"))
	holds(t, labels, "21 CFR 101.22", "garlic", "35 names", "29 December 2026")
	goes(t, labels, "law/vanilla-us")
	for _, id := range ids("law") {
		see(t, "law/"+id)
	}
}

// FR-078, FR-079: the moments in their order, herbs, spices and both on lines of their own.
func TestThroughTime(t *testing.T) {
	t.Parallel()
	by := map[string]int{}
	for _, m := range testkit.Held().Almanac.Moments.All() {
		by[m.Region]++
	}
	if by["Herbs"] != 27 || by["Spices"] != 79 || by["Both"] != 4 {
		t.Errorf("the moments are of %v", by)
	}
	if on := ways(every(t, at(application.History, "")), "moment"); len(on) != 110 {
		t.Errorf("%d moments are listed", len(on))
	}
	herbs := every(t, at(application.History, "herbs"))
	if on := ways(herbs, "moment"); len(on) != 27 {
		t.Errorf("%d moments are of herbs", len(on))
	}
	holds(t, herbs[0], "79 moments of spices and 27 of herbs")
	for _, view := range []string{"places", "kinds"} {
		page(t, at(application.History, view))
	}
}

// FR-080: a moment that is not agreed on says what is not.
func TestContestedMoments(t *testing.T) {
	t.Parallel()
	contested := 0
	for _, m := range testkit.Held().Almanac.Moments.All() {
		if m.Contested == "" {
			continue
		}
		contested++
		if m.ID != "the-conquest-of-banda" {
			holds(t, see(t, "moment/"+m.ID), "Not agreed")
		}
	}
	if contested != 16 {
		t.Errorf("%d moments are contested", contested)
	}
	goes(t, see(t, "moment/the-last-silphium"), "place/cyrene-libya", "spice/asafoetida", "person/pliny")
	holds(t, see(t, "moment/nutmeg-on-grenada"), "1817", "1843")
}

// FR-081: war, slavery and killing in the plain words of their sources, each count with its own.
func TestWarAndSlavery(t *testing.T) {
	t.Parallel()
	banda := see(t, "moment/the-conquest-of-banda")
	holds(t, banda, "2,800", "1,700", "15,000", "1,000", "The article on Coen", "The article on nutmeg", "The counts differ")
	goes(t, banda, "person/coen", "place/banda-islands")
	hard := page(t, at(application.History, "war-and-slavery"))
	goes(t, hard, "moment/the-conquest-of-banda", "moment/edmond-albius-and-the-vanilla-flower", "moment/cloves-and-slavery-on-zanzibar")
	holds(t, see(t, "person/albius"), "slavery")
}

// FR-082: the people in the order they lived and the customs, herbs and spices apart.
func TestPeopleAndCustoms(t *testing.T) {
	t.Parallel()
	if on := ways(every(t, at(application.History, "people")), "person"); len(on) != 25 {
		t.Errorf("%d people", len(on))
	}
	if on := ways(every(t, at(application.History, "customs")), "custom"); len(on) != 34 {
		t.Errorf("%d customs", len(on))
	}
	herbs, spices := ways(every(t, leaves.At(application.History, "customs", "herb")), "custom"), ways(every(t, leaves.At(application.History, "customs", "spice")), "custom")
	for id := range ways(every(t, at(application.History, "customs")), "custom") {
		if herbs[id]+spices[id] == 0 {
			t.Errorf("the custom %s is of neither", id)
		}
		holds(t, see(t, "custom/"+id), "Where")
	}
}
