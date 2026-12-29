package application_test

import (
	"regexp"
	"strconv"
	"strings"
	"testing"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/testkit/leafkit"

	"infusica/internal/application"
	"infusica/testkit"
)

// FR-022: the shelves have every herb and every spice once, by their names or sorted in three more ways.
func TestTheShelves(t *testing.T) {
	t.Parallel()
	for s, sort := range map[leaves.Subject]string{application.Herbs: "herb", application.Spices: "spice"} {
		for _, view := range []string{"", "part", "place"} {
			on := ways(every(t, at(s, view)), sort)
			if len(on) != len(ids(sort)) {
				t.Errorf("%q has %d of the %d", view, len(on), len(ids(sort)))
			}
		}
	}
	holds(t, page(t, at(application.Herbs, "sort")), "By name", "By part eaten", "By family", "By place")
	holds(t, page(t, at(application.Herbs, "family")), "Of 84 herbs 29 are of the mint family; not one of our spices is.")
}

// FR-023: an entry leads to whatever is tied to it.
func TestAnEntryLeadsOn(t *testing.T) {
	t.Parallel()
	basil := see(t, "herb/basil")
	holds(t, basil, "Ocimum basilicum", "Fresh for 1 g dried, by dry matter", "11.3 g", "Goes into")
	on := basil
	for _, a := range basil.Acts { // what has no room on the page stands on that of everything tied to it
		if a.Kind == leaves.Goes && a.Link.View == "all" {
			on = page(t, a.Link)
		}
	}
	both := leafkit.Page{Words: append(basil.Words, on.Words...), Acts: append(basil.Acts, on.Acts...)}
	goes(t, both, "herb/thai-basil", "moment/boccaccio-s-pot-of-basil")
	reaches(t, page(t, leaves.At(application.Herbs, "blends", "basil")), leads("blend/pesto"))
	nutmeg := see(t, "spice/nutmeg")
	for _, a := range nutmeg.Acts {
		if a.Kind == leaves.Goes && a.Link.View == "all" {
			nutmeg.Acts = append(nutmeg.Acts, page(t, a.Link).Acts...)
			break
		}
	}
	goes(t, nutmeg, "spice/mace", "place/banda-islands", "molecule/myristicin")
}

// FR-020, FR-024: a page with few words says so; none has a place for a photograph that is not there.
func TestShortPages(t *testing.T) {
	t.Parallel()
	short := 0
	for _, p := range testkit.Held().Plants.All() {
		page := see(t, map[bool]string{true: "herb/", false: "spice/"}[testkit.Held().Almanac.Of("herb").One(p.ID) != nil]+p.ID)
		says := strings.Contains(page.Says(), "57 of the 173 are like it")
		if says != p.Short {
			t.Errorf("%s is short: %v and its page says so: %v", p.ID, p.Short, says)
		}
		if p.Short {
			short++
		}
	}
	if short != 57 {
		t.Errorf("%d pages are short", short)
	}
	lacks(t, see(t, "herb/yomogi"), "No photograph")
}

// FR-025: the rule counts every entry once.
func TestTheRule(t *testing.T) {
	t.Parallel()
	rule := page(t, at(application.Herbs, "rule"))
	holds(t, rule, "A rule of our own", "84 herbs", "89 spices", "leaf or leafy", "top: 81", "coriander")
	sum := 0
	for _, many := range regexp.MustCompile(`: (?:\| )?(\d+)`).FindAllStringSubmatch(rule.Says()[strings.Index(rule.Says(), "89 spices"):], -1) {
		n, _ := strconv.Atoi(many[1])
		sum += n
	}
	if sum == 0 || sum%(173-4) != 0 { // four are told beside the drawing: three bulbs and a lichen
		t.Errorf("the parts add up to %d, not to 169 in each drawing", sum)
	}
	holds(t, rule, "the 3 bulbs among the spices", "a lichen")
}

// FR-026: the names that Kew has changed stand with the old ones.
func TestChangedNames(t *testing.T) {
	t.Parallel()
	changed := page(t, at(application.Names, "changed"))
	holds(t, changed, "Murraya koenigii", "Bergera koenigii", "Brassica nigra", "Mutarda nigra")
	holds(t, see(t, "herb/curry-leaf"), "In most books", "Murraya koenigii")
	old := 0
	for _, p := range testkit.Held().Plants.All() {
		if p.Asked != "" && p.Accepted != "" && strings.Contains(changed.Says(), p.Asked+" | "+p.Accepted) {
			old++
		}
	}
	if old != 8 {
		t.Errorf("%d names are shown as changed", old)
	}
	holds(t, page(t, at(application.Names, "names")), "The Latin name", "Wikidata")
}

// FR-028: where a plant is wild by Kew and in the words of Wikipedia; one that people made has no wild home.
func TestWhereItGrows(t *testing.T) {
	t.Parallel()
	holds(t, page(t, leaves.At(application.Herbs, "grown", "basil")), "Trop. & Subtrop. Asia to N. Australia", "28", "102", "In the words of Wikipedia")
	made, maps := 0, 0
	for _, s := range []struct {
		of   leaves.Subject
		sort string
	}{{application.Herbs, "herb"}, {application.Spices, "spice"}} {
		for _, id := range ids(s.sort) {
			of, has := testkit.Book().Leaf(leaves.At(s.of, "grown", id), nil)
			if !has {
				continue
			}
			maps++
			if strings.Contains(leafkit.Of(of).Says(), "people made it") {
				made++
			}
		}
	}
	if made != 1 || maps < 160 { // that of the lime; the two others have no lands at all, so no map
		t.Errorf("%d of the %d maps say that people made the plant", made, maps)
	}
}

// FR-030, FR-031: the pairs that are one plant, side by side.
func TestThePairs(t *testing.T) {
	t.Parallel()
	pairs := page(t, at(application.Names, ""))
	if on := ways([]leafkit.Page{pairs}, "pair"); len(on) != 10 {
		t.Errorf("%d pairs", len(on))
	}
	holds(t, page(t, leaves.At(application.Names, "pair", "coriander-leaf+coriander-seed")), "Coriander leaf and coriander seed", "cilantro", "30.3 mg in a kg", "the dried fruit, called a seed")
	for id := range ways([]leafkit.Page{pairs}, "pair") {
		holds(t, page(t, leaves.At(application.Names, "pair", id)), "Part eaten")
	}
}

// FR-031: a photograph that the two halves of a pair share stands once, on the page of the pair, on its card and where the two are
// compared.
func TestOnePhotographForBoth(t *testing.T) {
	t.Parallel()
	const shared, single = "fennel-leaf", "celery-leaf" // the second is of a pair with one photograph
	times := func(p leafkit.Page, of string) (n int) {
		for _, key := range p.Words {
			if key == of {
				n++
			}
		}
		return n
	}
	for what, p := range map[string]leafkit.Page{
		"the pair": page(t, leaves.At(application.Names, "pair", "fennel-leaf+fennel")),
		"compared": page(t, at(application.Compare, ""), to("compare.first", placeIn("fennel-leaf")), to("compare.second", placeIn("fennel"))),
	} {
		if n := times(p, shared); n != 2 { // once in each layout
			t.Errorf("%s shows it %d times in the two layouts", what, n)
		}
	}
	if all := page(t, at(application.Names, "")); times(all, shared) != times(all, single) {
		t.Errorf("among all pairs it is drawn %d times, one of a pair with a single photograph %d times", times(all, shared), times(all, single))
	}
}

// FR-020: in a list of photographs by name those without one come last; the list says so.
func TestPhotographsFirst(t *testing.T) {
	t.Parallel()
	for link, last := range map[leaves.Link]string{
		at(application.Herbs, ""): "3 without a photograph last", at(application.Spices, ""): "4 without a photograph last", at(application.Blends, ""): "12 without a photograph last", at(application.Chillies, ""): "9 without a photograph last",
		at(application.History, "customs"): "those with neither come last", leaves.At(application.History, "customs", "herb"): "those with neither come last", leaves.At(application.History, "customs", "spice"): "those with neither come last",
	} {
		ended, seen := false, 0
		for at := link; ; {
			of, has := testkit.Book().Leaf(at, nil)
			if !has {
				t.Fatalf("there is no page at %v", at)
			}
			holds(t, leafkit.Of(of), last)
			for _, block := range of.Wide[0].Blocks {
				grid, is := block.(leaves.Grid)
				if !is {
					continue
				}
				for _, c := range grid.Cards {
					if ended && c.Picture.Has() {
						t.Errorf("%v has %s with a photograph after one without", at, c.Name)
					}
					ended = ended || !c.Picture.Has()
					seen++
				}
			}
			if at.From += of.Listing.Wide; at.From >= of.Listing.Rows {
				if seen != of.Listing.Rows || !ended {
					t.Errorf("%v shows %d of %d", link, seen, of.Listing.Rows)
				}
				break
			}
		}
	}
}

// FR-032: any two side by side; what is not known of one says so.
func TestComparing(t *testing.T) {
	t.Parallel()
	holds(t, page(t, at(application.Compare, "")), "Rosemary beside thyme", "Lamiaceae", "subshrub", "67.77%", "65.11%", "about 3 feet", "They meet in 3 of our 54 blends")
	link := at(application.Compare, "")
	saffron := page(t, link, to("compare.first", placeIn("saffron")))
	holds(t, saffron, "Saffron beside thyme", "not known", "They meet in 0 of our 54 blends.")
	lacks(t, saffron, "Blends with both")
	holds(t, page(t, link, to("compare.first", placeIn("thyme"))), "This is one thing beside itself")
	holds(t, page(t, link, to("compare.second", placeIn("yomogi"))), "No photograph that may be shown was found.")
	made := 0
	for _, p := range testkit.Held().Plants.All() {
		if p.Homeless() {
			made++
			holds(t, page(t, link, to("compare.first", placeIn(p.ID))), "none: people made it")
		}
	}
	if made != 3 {
		t.Errorf("people made %d of the plants", made)
	}
	holds(t, page(t, leaves.At(application.Compare, "blends", "rosemary+thyme")), "Rosemary and thyme", "Herbes de Provence")
	herbs := leaves.At(application.Compare, "choose", "compare.second")
	herbs.With = "herb"
	of, _ := testkit.Book().Leaf(herbs, nil)
	if of.Listing.Rows != 84 {
		t.Errorf("%d herbs can be chosen", of.Listing.Rows)
	}
}
