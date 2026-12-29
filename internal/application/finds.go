package application

import (
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
)

// finds are the sorts that Find finds under each subject.
var finds = map[leaves.Subject][]string{
	Herbs: {herb}, Spices: {spice}, Blends: {blend}, Chillies: {chilli}, Science: {molecule, theme}, Garden: {growth}, World: {place}, Kitchen: {method, tool, fault, law, almanac.RecipeSort},
	History: {almanac.MomentSort, almanac.PersonSort, custom},
}

// alone are the pages under each subject that are of no one thing, which Find finds by their titles.
var alone = map[leaves.Subject][]string{
	Herbs: {ruleView}, Names: {changedView, howNamedView}, Blends: {holdsView, curryView}, Chillies: {heatsView, howHotView, feelView},
	Science: {smellView, moleculesView, mirrorView, greenView, oilweekView, insideView, fakeView}, Garden: {seedsView}, World: {islandsView, harvestView, protectedView, wordsView},
	Kitchen: {safetyView, lawsView, recipesView}, History: {herbsView, slaveryView}, Laboratory: {sharesView, freshView, spoonView, grindView, unitsView, hotmixView, waterView, ownView, weighView}, Compare: {""}, Mine: {"", mixesView, shelfView, pantryView, yearView, tastedView},
}

// called is what Find says a thing is; a recipe says so already.
var called = map[string]string{
	herb: "a herb", spice: "a spice", blend: "a blend", chilli: "a chilli", molecule: "a molecule", theme: "words of the subject", place: "a place", method: "a way with them", tool: "a tool",
	fault: "what goes wrong", law: "a law", custom: "a custom", almanac.MomentSort: "a moment", almanac.PersonSort: "a person",
}

// Entries are what Find finds under a subject (FR-014).
func (b *Book) Entries(of leaves.Subject) []leaves.Entry {
	out := leaves.PagesOf(b, of, alone[of]...)
	if of == Mine {
		return append(out, b.mine.Entries()...)
	}
	if of == Garden {
		out = append(out, b.bedEntries()...)
	}
	return append(out, b.named(of, b.pages.Entries(finds[of]...))...)
}

// named are entries with what each is. Herbs and spices come first; they are found too by their Latin names, by those
// that books still have and by their names in other languages.
func (b *Book) named(of leaves.Subject, all []leaves.Entry) []leaves.Entry {
	plant := slices.ContainsFunc(shelves, func(s shelf) bool { return s.of == of })
	for i, e := range all {
		sort, _, _ := strings.Cut(e.Key, "/")
		switch what := called[sort]; {
		case sort == fault: // told in a sentence, too long for a line
			all[i].Under = what
		case what != "":
			all[i].Under = strings.TrimPrefix(e.Under+", "+what, ", ")
		}
		if !plant {
			continue
		}
		p := b.Plants.One(e.Link.ID)
		all[i].Leads = true
		all[i].Further = append(all[i].Further, atlas.Further{Name: e.Under})
		if p.Renamed() {
			all[i].Further = append(all[i].Further, atlas.Further{Name: p.Asked, Says: inBooks(p.Asked, p.Accepted)})
		}
		for _, c := range p.Called {
			all[i].Further = append(all[i].Further, atlas.Further{Name: c.Word, Says: c.Word + " in " + c.Language})
		}
	}
	return all
}

// inBooks is the name that books still have, by its genus alone where Kew has another: a line has no room for more.
func inBooks(asked, accepted string) string {
	old, _, _ := strings.Cut(asked, " ")
	if now, _, _ := strings.Cut(accepted, " "); now == old {
		old = asked
	}
	return old + " in books"
}
