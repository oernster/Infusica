package packed

import (
	"errors"
	"regexp"
	"slices"
	"testing"
	"testing/fstest"

	"remarkablepro-common/infrastructure/compendium"
)

// What is built in reads and holds together, as many of each as the research has; every photograph is there in
// both sizes and every source of a figure has its terms.
func TestWhatIsBuiltIn(t *testing.T) {
	t.Parallel()
	h, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	a := h.Almanac
	sorts := map[string]int{}
	for _, one := range a.Things {
		sorts[one.Sort]++
	}
	for what, want := range map[string]int{
		"herb": 84, "spice": 89, "blend": 54, "chilli": 37, "place": 56, "custom": 34, "molecule": 64, "theme": 15, "method": 11, "tool": 6, "fault": 11, "law": 4, "growing": 10,
	} {
		if sorts[what] != want {
			t.Errorf("%d of the sort %s, not %d", sorts[what], what, want)
		}
	}
	for what, c := range map[string]struct{ got, want int }{
		"moments": {len(a.Moments.All()), 110}, "people": {len(a.People.All()), 25}, "recipes": {len(a.Recipes.All()), 103}, "photographs": {len(a.Gallery.All()), 356}, "warnings": {len(a.Warnings.All()), 5},
		"plants": {len(h.Plants.All()), 173}, "blends of parts": {len(h.Blends), 54}, "chillies": {len(h.Heat), 37}, "places on the map": {len(h.Dots), 56}, "harvests": {len(h.Crops), 9}, "protected names": {len(h.Protected), 44},
		"oils": {len(h.Oils), 60}, "molecules": {len(h.Molecules), 64}, "tables": {len(h.Tables), 18}, "waters": {len(h.Waters), 8}, "spoons": {len(h.Spoons), 45}, "weighed recipes": {len(h.Amounts), 30}, "pairs": {len(h.Pairs), 10},
	} {
		if c.got != c.want {
			t.Errorf("%d %s, not %d", c.got, what, c.want)
		}
	}
	for _, p := range a.Gallery.All() {
		for _, small := range []bool{true, false} {
			if _, err := Picture(p.ID, small); err != nil {
				t.Errorf("%s: %v", p.ID, err)
			}
		}
	}
	if _, err := Picture("none", true); err == nil {
		t.Error("a photograph of nothing")
	}
	if n := len(Beside(h)); n < len(h.Outside)+len(h.Garden.Beds) {
		t.Errorf("%d passages stand outside the almanac", n)
	}
	for _, s := range Figures(h) {
		if s.Name == "" || s.Address == "" || s.Licence == "" {
			t.Errorf("a source of a figure is %+v", s)
		}
	}
}

// folder is a whole set of lists with some files in the place of its own.
func folder(files map[string]string) fstest.MapFS {
	in := fstest.MapFS{}
	put := func(name, body string) { in[name] = &fstest.MapFile{Data: []byte(body)} }
	for _, f := range append(slices.Clone(Lists), compendium.Lists...) {
		put(f, "[]")
	}
	put(LawsFile, "{}")
	put(GardenFile, "{}")
	for name, body := range files {
		put(name, body)
	}
	return in
}

const (
	dill   = `[{"ID": "dill", "Name": "Dill", "Sort": "herb"}, {"ID": "anise", "Name": "Anise", "Sort": "spice"}]`
	served = `[{"ID": "soup", "Name": "Soup", "Group": "dish", "Book": "A book", "Steps": ["Boil it."]}]`
)

// with is the two entries and one more file.
func with(name, body string) map[string]string {
	return map[string]string{compendium.ThingsFile: dill, name: body}
}

// Files that are missing, are no data or name what is not there are refused.
func TestBadDataIsRefused(t *testing.T) {
	t.Parallel()
	for _, good := range []map[string]string{nil, with(PlantsFile, `[{"ID": "dill", "Accepted": "a", "Home": ["GB"]}]`)} {
		if _, err := Read(folder(good)); err != nil {
			t.Errorf("good data: %v", err)
		}
	}
	for what, files := range map[string]map[string]string{
		"no data":                     {PairsFile: "{"},
		"a misspelt field":            {OilsFile: `[{"Nmae": "a"}]`},
		"a thing with no name":        {compendium.ThingsFile: `[{"ID": "a", "Sort": "herb"}]`},
		"a plant of no entry":         {PlantsFile: `[{"ID": "a"}]`},
		"a home that is no land":      with(PlantsFile, `[{"ID": "dill", "Home": ["QQ"]}]`),
		"a pair that is two plants":   {compendium.ThingsFile: dill, PlantsFile: `[{"ID": "dill", "Accepted": "a"}, {"ID": "anise", "Accepted": "b"}]`, PairsFile: `[["dill", "anise"]]`},
		"a pair of no entry":          {PairsFile: `[["a", "b"]]`},
		"a blend there is not":        {BlendsFile: `[{"ID": "a"}]`},
		"a blend of no entry":         {compendium.ThingsFile: `[{"ID": "a", "Name": "A", "Sort": "blend"}]`, BlendsFile: `[{"ID": "a", "Holds": ["b"]}]`},
		"a heat of no chilli":         {HeatFile: `[{"ID": "a"}]`},
		"a place there is not":        {PlacesFile: `[{"ID": "a"}]`},
		"a year without its letter":   {HarvestsFile: `[{"Name": "A", "World": {"Years": [2000], "Values": [1]}}]`},
		"a land's year without one":   {HarvestsFile: `[{"Name": "A", "Top": [{"Name": "B", "Series": {"Years": [2000], "Values": [1]}}]}]`},
		"a harvest of nothing here":   {HarvestsFile: `[{"Name": "A", "Of": ["spice/none"]}]`},
		"a protected name of none":    {ProtectedFile: `[{"Name": "A", "See": ["spice/none"]}]`},
		"what leads no recipe":        {LedFile: `[{"ID": "a"}]`},
		"a recipe that nothing leads": {compendium.RecipesFile: served},
		"a recipe of no entry":        {compendium.RecipesFile: served, LedFile: `[{"ID": "soup", "Uses": ["none"]}]`},
		"amounts of no recipe":        {AmountsFile: `[{"Recipe": "a"}]`},
		"a bed of no entry":           {GardenFile: `{"Beds": [{"ID": "a"}]}`},
		"a spoonful of no entry":      {SpoonsFile: `[{"Food": "A", "Of": "a"}]`},
		"a molecule not drawn":        {compendium.ThingsFile: `[{"ID": "a", "Name": "A", "Sort": "molecule"}]`},
		"a row longer than its head":  {TablesFile: `[{"ID": "a", "Heads": ["c"], "Rows": [{"Cells": [{"Printed": "d"}, {"Printed": "e"}]}]}]`},
	} {
		_, err := Read(folder(files))
		if !errors.Is(err, compendium.ErrData) {
			t.Errorf("%s: answered %v", what, err)
		}
		t.Logf("%s: %v", what, err)
	}
	if _, err := Read(fstest.MapFS{}); err == nil {
		t.Error("nothing at all is read")
	}
}

// FR-003: a maker is named as a person is, with no label, file name or mark of a page round it; a day is written in words.
func TestMakersAndDaysAreWords(t *testing.T) {
	t.Parallel()
	h, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	label := regexp.MustCompile(`(?i)(user|creator|author|artist|file|photo|photograph|uploader|talk):|\b(unknown|own work)\b|\.(jpe?g|png|svg|tiff?)\b|https?:|[<>\[\]{}|@=]|\( | \)|^[^\pL]*$|[,;:]$|^\s|\s$|  `)
	for _, p := range h.Almanac.Gallery.All() {
		if label.MatchString(p.Picture.Maker) {
			t.Errorf("%s is by %q", p.ID, p.Picture.Maker)
		}
	}
	day := regexp.MustCompile(`^[1-9]\d? (January|February|March|April|May|June|July|August|September|October|November|December) \d{4}$`)
	for _, p := range h.Protected {
		if !day.MatchString(p.Since) {
			t.Errorf("%s is protected since %q", p.Name, p.Since)
		}
	}
}
