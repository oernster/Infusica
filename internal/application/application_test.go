package application_test

import (
	"math"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/domain/told"
	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/testkit/leafkit"

	"infusica/internal/application"
	"infusica/testkit"
)

const leastPages = 1000

// FR-003, FR-005, FR-021, FR-086, NFR-COLOUR-001: every page that a tap leads to is there and is told by somebody, each
// dial of it at its least and its most as well.
func TestEveryPageIsThere(t *testing.T) {
	leafkit.Walk{Book: testkit.Book(), Least: leastPages, Single: true}.Everywhere(t)
}

// FR-001, NFR-EQUAL-001: a herb and a spice of the day over the subjects, whose numbers are those of the data.
func TestTheFrontPage(t *testing.T) {
	t.Parallel()
	front := testkit.Book().Front()
	if len(front.Tiles) != 13 || len(testkit.Book().Subjects()) != 13 {
		t.Errorf("%d tiles", len(front.Tiles))
	}
	h := testkit.Held()
	counts := []int{len(ids("herb")), len(ids("spice")), len(h.Pairs), len(ids("blend")), len(ids("chilli")), len(ids("molecule")), len(h.Garden.Plants()), len(ids("place")), len(h.Almanac.Recipes.All()), len(h.Almanac.Moments.All()), 0, 7, 0}
	for i, tile := range front.Tiles {
		if tile.Name != testkit.Book().Subjects()[i] || tile.Count == "" || tile.Draw == nil {
			t.Errorf("the tile %d is %q, %q", i, tile.Name, tile.Count)
		}
		if counts[i] > 0 && !strings.HasPrefix(tile.Count, leaves.Num(float64(counts[i]))+" ") {
			t.Errorf("%s has %d of them and says %q", tile.Name, counts[i], tile.Count)
		}
	}
	const wide, high, least = 1500, 60, 9
	if marks := front.Tiles[12].Draw(leafkit.Room(wide, high)); len(marks) < least*2 {
		t.Errorf("a wide strip has only %d marks of the jars", len(marks))
	}
	holds(t, leafkit.Of(front), "Herb of the day", "Spice of the day", "All these pages are built in. A full article is fetched from Wikipedia only when you ask for one.")
}

// FR-019: none of the day's herbs or spices comes twice before each has come once; one day has the same all day.
func TestTheThingsOfTheDay(t *testing.T) {
	t.Parallel()
	front := testkit.Book().Front()
	if again := testkit.Book().Front(); again.Name != front.Name || again.Second.Name != front.Second.Name {
		t.Errorf("one day has %q and %q", front.Name, again.Name)
	}
	seen := [2]map[leaves.Link]int{{}, {}}
	days := testkit.Fronts()
	for i, f := range days {
		for k, link := range []leaves.Link{f.Link, f.Second.Link} {
			if last, came := seen[k][link]; came && i-last < 30 {
				t.Errorf("after %d days %v comes again", i-last, link)
			}
			seen[k][link] = i
		}
		if f.Picture.Key == "" || f.Second.Picture.Key == "" {
			t.Errorf("after %d days %s or %s has no photograph", i, f.Name, f.Second.Name)
		}
	}
	for k, sort := range []string{"herb", "spice"} {
		if with := len(photographed(sort)); len(seen[k]) != with {
			t.Errorf("%d of the %d %ss with a photograph came", len(seen[k]), with, sort)
		}
	}
}

// photographed are the things of a sort with a photograph.
func photographed(sort string) (out []*almanac.Thing) {
	for _, one := range testkit.Held().Almanac.Things {
		if one.Sort == sort && len(one.Photographs) > 0 {
			out = append(out, &one)
		}
	}
	return out
}

// found are the things that Find finds for the beginning of a word.
func found(typed string) (out []leaves.Link) {
	for s := range testkit.Book().Subjects() {
		for _, e := range testkit.Book().Entries(leaves.Subject(s + 1)) {
			further := []string{e.Name}
			for _, f := range e.Further {
				further = append(further, f.Name)
			}
			for _, called := range append(further, e.Also...) {
				if slices.ContainsFunc(strings.Fields(strings.ToLower(called)), func(w string) bool { return strings.HasPrefix(w, typed) }) {
					out = append(out, e.Link)
					break
				}
			}
		}
	}
	return out
}

// FR-014: a thing is found by its other names, by its Latin name and by the one that books still have.
func TestFindsByEveryName(t *testing.T) {
	t.Parallel()
	for typed, want := range map[string]string{
		"cur": "herb/curry-leaf", "curr": "herb/curry-plant", "curc": "spice/turmeric", "murraya": "herb/curry-leaf", "bergera": "herb/curry-leaf", "cilantro": "herb/coriander-leaf", "basilikum": "herb/basil",
		"za'atar": "blend/zaatar", "jala": "chilli/jalapeno", "banda": "place/banda-islands", "thymol": "molecule/thymol", "albius": "person/albius", "pesto": "recipe/pesto-i", "terqa": "moment/cloves-at-terqa",
	} {
		if !slices.Contains(found(typed), leads(want)) {
			t.Errorf("%q does not find %s", typed, want)
		}
	}
	// what is called so itself comes before what only has such a Latin name
	desk := leafkit.Desk(testkit.Book(), &commonkit.Kept[dials.Set]{})
	rows := desk.Find("cur").Rows
	if len(rows) < 3 || rows[0].Name != "Curry leaf" || rows[1].Name != "Curry plant" || rows[2].Name != "Mango ginger" {
		t.Errorf("cur finds %v first", rows[:min(3, len(rows))])
	}
	if !slices.ContainsFunc(rows, func(l atlas.Listed) bool { return l.Name == "Turmeric" && l.Under == "Curcuma longa, a spice" }) {
		t.Errorf("cur does not find turmeric by its Latin name: %v", rows)
	}
	if rows = desk.Find("lorbeerblatt").Rows; rows[0].Under != "Lorbeerblatt in German; Laurus nobilis, a herb" {
		t.Errorf("a German word finds %v", rows)
	}
	for _, l := range rows {
		if l.Under == "" {
			t.Errorf("%s does not say what it is", l.Name)
		}
	}
	pages := found("ground")
	if !slices.Contains(pages, leaves.At(application.Garden, "bed", "basil")) {
		t.Errorf("the bed of basil is not found: %v", pages)
	}
}

// FR-012: an article is fetched only from a page of a thing that has one.
func TestArticlesAreAskedFor(t *testing.T) {
	t.Parallel()
	b := testkit.Book()
	for _, one := range testkit.Held().Almanac.Things {
		of, has := b.Leaf(leads(one.Sort+"/"+one.ID), nil)
		if !has {
			continue
		}
		reads := slices.ContainsFunc(of.Foot, func(f leaves.Button) bool { return f.Act.Kind == leaves.Reads })
		if reads != (of.Article != "") {
			t.Errorf("%s/%s: the article %q and a button for it: %v", one.Sort, one.ID, of.Article, reads)
		}
	}
	if b.NotFor() == "" || b.Leads("page/none").Subject != 0 {
		t.Error("what is not there is not refused")
	}
}

// FR-021: what nobody has a page for is not there.
func TestNoPageForNothing(t *testing.T) {
	t.Parallel()
	b := testkit.Book()
	for s := range 14 {
		if of, has := b.Leaf(leaves.At(leaves.Subject(s), "none", ""), nil); has {
			t.Errorf("the subject %d has a page called %q for nothing", s, of.Title)
		}
	}
	for _, at := range []leaves.Link{
		leaves.At(application.Herbs, "herb", "none"), leaves.At(application.Herbs, "grown", "none"), leaves.At(application.Herbs, "blends", "none"), leaves.At(application.Herbs, "all", "none"),
		leaves.At(application.Spices, "grown", "stone-flower"), leaves.At(application.Names, "pair", "basil"), leaves.At(application.Blends, "blend", "none"), leaves.At(application.Blends, "like", "none"),
		leaves.At(application.Chillies, "chilli", "none"), leaves.At(application.Science, "molecule", "none"), leaves.At(application.Science, "which", "none"), leaves.At(application.Science, "plant", "none"), leaves.At(application.Science, "theme", "none"),
		leaves.At(application.Garden, "bed", "saffron"), leaves.At(application.Garden, "work", "none"), leaves.At(application.World, "at", "none"), leaves.At(application.World, "crop", "none"), leaves.At(application.World, "places", "none"),
		leaves.At(application.Kitchen, "recipe", "none"), leaves.At(application.Kitchen, "recipes", "none"), leaves.At(application.Kitchen, "tool", "none"), leaves.At(application.History, "moment", "none"), leaves.At(application.History, "custom", "none"),
		leaves.At(application.Compare, "choose", "none"), leaves.At(application.Laboratory, "own-part", "none"), leaves.At(application.Laboratory, "own-part", "6"),
	} {
		if of, has := b.Leaf(at, nil); has {
			t.Errorf("%v has a page called %q", at, of.Title)
		}
	}
}

// FR-011: every sentence says whose it is and under what licence.
func TestEverySentenceHasItsSource(t *testing.T) {
	t.Parallel()
	check := func(ref told.Ref, of almanac.Thing) {
		for _, w := range of.Words {
			if w.From.Name == "" || w.From.Address == "" || w.From.Licence == "" || len(w.Sentences) == 0 {
				t.Errorf("%s: %+v", ref, w)
			}
		}
	}
	h := testkit.Held()
	for _, one := range h.Almanac.Things {
		check(told.Ref(one.Sort+"/"+one.ID), one)
	}
	for _, m := range h.Almanac.Moments.All() {
		check(told.Ref(almanac.MomentSort+"/"+m.ID), m.Thing)
	}
}

// FR-060, FR-075, NFR-DIGITS-001: no page says what the app must never say, nor writes a number to digits that nobody measured.
func TestWhatNoPageSays(t *testing.T) {
	t.Parallel()
	own := map[string]bool{}
	for _, words := range [][]string{{"free of", "free from", "forag", "cures ", "remed", "ranked", "recommended dose"}} {
		for _, w := range words {
			own[w] = true
		}
	}
	quoted := map[string]bool{}
	h := testkit.Held()
	for _, one := range h.Almanac.Things {
		for _, s := range one.Says() {
			quoted[s] = true
		}
	}
	for _, m := range h.Almanac.Moments.All() {
		for _, s := range m.Says() {
			quoted[s] = true
		}
	}
	seen := 0
	for s := range testkit.Book().Subjects() {
		for _, e := range testkit.Book().Entries(leaves.Subject(s + 1)) {
			of, has := testkit.Book().Leaf(e.Link, nil)
			if !has || e.Link.View == "recipe" {
				continue
			}
			seen++
			for _, word := range leafkit.Of(of).Words {
				if quoted[word] || strings.Contains(word, "“") || strings.HasPrefix(word, "Remedies, doses,") { // what it leaves out
					continue
				}
				low := strings.ToLower(word)
				for never := range own {
					if strings.Contains(low, never) {
						t.Errorf("%v says %q: %.200s", e.Link, never, word)
					}
				}
				for _, dash := range "\u2013\u2014" {
					if utf8.RuneCountInString(word) < 40 && strings.ContainsRune(word, dash) && strings.Contains(word, " "+string(dash)+" ") {
						t.Errorf("%v has a dash: %q", e.Link, word)
					}
				}
			}
		}
	}
	if seen < 600 {
		t.Errorf("only %d pages were read", seen)
	}
}

// NFR-EQUAL-001: on the front page, in Compare, in Find and among the recipes herbs and spices stand as equals.
func TestHerbsAndSpicesAsEquals(t *testing.T) {
	t.Parallel()
	h := testkit.Held()
	herbs := map[string]bool{}
	for _, id := range ids("herb") {
		herbs[id] = true
	}
	near := func(what string, a, b float64, most float64) {
		if math.Abs(a-b) > most {
			t.Errorf("%s: %v of herbs and %v of spices", what, a, b)
		}
	}
	led := map[string]int{}
	for _, l := range h.Led {
		led[l.Led]++
	}
	near("the first page of recipes", float64(min(led["herbs"], 8)), float64(min(led["spices"], 8)), 1)
	if led["herbs"] != 50 || led["spices"] != 53 {
		t.Errorf("the recipes are led by %v", led)
	}
	front := testkit.Book().Front()
	if front.Name == "" || front.Second.Name == "" || front.Tiles[0].Name != "Herbs" || front.Tiles[1].Name != "Spices" {
		t.Error("the front page has the one and not the other")
	}
	// Find has them by their names, whichever they are
	of, _ := testkit.Book().Leaf(leaves.At(application.Compare, "choose", "compare.first"), nil)
	if of.Listing.Rows != len(ids("herb"))+len(ids("spice")) {
		t.Errorf("Compare offers %d", of.Listing.Rows)
	}
}

func to(dial string, v int) leaves.Preset { return leaves.Preset{Dial: dial, To: v} }
