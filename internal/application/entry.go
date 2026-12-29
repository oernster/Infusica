package application

import (
	"fmt"
	"slices"
	"strings"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/told"

	"infusica/internal/domain/blends"
	"infusica/internal/domain/measured"
	"infusica/internal/domain/plants"
	"infusica/internal/domain/workings"
)

// inWords is what other languages call an entry.
func inWords(p plants.Plant) string {
	var out []string
	for _, c := range p.Called[:min(len(p.Called), wordsShown)] {
		out = append(out, c.Word+" ("+c.Language+")")
	}
	return "In other words: " + strings.Join(out, ", ") + "."
}

const wordsShown = 6

// ahead are the ways on that two entries begin with; those of the others are found by what they are tied to (FR-023).
var ahead = map[string][]told.Ref{
	"basil":  {"herb/thai-basil", "blend/pesto", "moment/boccaccio-s-pot-of-basil", "page/green"},
	"nutmeg": {"spice/mace", "place/banda-islands", "molecule/myristicin"},
}

// waysShown is how many ways on a page of an entry has besides that to all of them.
const waysShown = 4

// waysOn are the ways from an entry: to its twin, a place, a moment, a custom and a molecule, one of each, then to
// all that is tied to it.
func (b *Book) waysOn(s shelf, t *almanac.Thing) (out []leaves.Button) {
	refs := ahead[t.ID]
	if len(refs) == 0 {
		seen := map[string]bool{}
		for _, r := range append(slices.Clone(t.See), b.moleculesOf(t.ID)...) {
			if sort, _ := r.Of(); !seen[sort] && len(refs) < waysShown-1 {
				seen[sort] = true
				refs = append(refs, r)
			}
		}
	}
	for _, r := range refs {
		out = append(out, b.to("", r))
	}
	if n := len(blends.With(b.Blends, t.ID)); n > 0 && len(out) < waysShown {
		out = append(out, s.way("Blends with "+lowered(t), mixedView, t.ID))
	}
	if n := len(b.tiedTo(t)); n > len(out) {
		label := fmt.Sprintf("All %d pages it is on", n)
		if n == 2 {
			label = "Both pages it is on"
		}
		out = append(out, s.way(label, tiedView, t.ID))
	}
	return out
}

// moleculesOf are the molecules that are found in an entry.
func (b *Book) moleculesOf(id string) (out []told.Ref) {
	for _, m := range b.all(molecule) {
		if slices.Contains(m.See, b.refTo(id)) {
			out = append(out, told.Ref(molecule+"/"+m.ID))
		}
	}
	return out
}

// tiedTo are all that lead to an entry: what its sources name, the blends it goes into, its molecules, the recipes
// that use it.
func (b *Book) tiedTo(t *almanac.Thing) []told.Ref {
	out := slices.Clone(t.See)
	for _, x := range blends.With(b.Blends, t.ID) {
		out = append(out, told.Ref(blend+"/"+x.ID))
	}
	out = append(out, b.moleculesOf(t.ID)...)
	for _, l := range b.Led {
		if slices.Contains(l.Uses, t.ID) {
			out = append(out, told.Ref(almanac.RecipeSort+"/"+l.ID))
		}
	}
	return out
}

// waterOf is the water of the fresh and the dried of an entry; false where the table has not both.
func (b *Book) waterOf(id string) (workings.Water, bool) {
	name := b.entry(id).Name
	i := slices.IndexFunc(b.Waters, func(w workings.Water) bool { return w.Kind == name })
	if i < 0 {
		return workings.Water{}, false
	}
	return b.Waters[i], true
}

// lessThanWhole is how many entries the sources say little of.
func (b *Book) lessThanWhole() (n int) {
	for _, p := range b.Plants.All() {
		if p.Short {
			n++
		}
	}
	return n
}

// besideFacts are facts of single entries that no other has.
var besideFacts = map[string][2]string{"nutmeg": {"The red net round the seed", "mace, a spice of its own"}}

// kitchenFacts are what the tables of food have of an entry and what it goes into.
func (b *Book) kitchenFacts(id string) (out [][2]string, whose string) {
	if own, has := besideFacts[id]; has {
		out = append(out, own)
	}
	if p := b.Plants.One(id); p.Renamed() {
		out = append(out, [2]string{"In most books", p.Asked})
	}
	if w, has := b.waterOf(id); has {
		out, whose = append(out, [2]string{"Fresh for 1 g dried, by dry matter", oneTenth(w.Ratio()) + " g"}), "water"
	}
	if label, says, has := b.spoonOf(id); has {
		out = append(out, [2]string{label, says})
		if whose != "" {
			whose += " and "
		}
		whose += "spoon"
	}
	if n := len(blends.With(b.Blends, id)); n > 0 {
		out = append(out, [2]string{"Goes into", fmt.Sprintf("%d of our %d blends", n, len(b.Blends))})
	}
	return out, whose
}

// spoonOf is what an American teaspoon of an entry weighs, of its leaves where the table has them.
func (b *Book) spoonOf(id string) (label, says string, has bool) {
	for _, s := range b.Spoons {
		if s.Of != id || s.Food == "White pepper" || has && s.Form != "leaves" {
			continue
		}
		label, says, has = "A US teaspoon", leaves.Exact(s.Grams)+" g", true
		if s.Form != "" {
			label += ", " + s.Form
		}
		if _, form, cut := strings.Cut(s.Food, ", "); cut {
			label += ", " + form
		}
	}
	return label, says, has
}

// single is the page of a herb or of a spice (FR-023, FR-024).
func (b *Book) single(s shelf, id string) (leaves.Leaf, bool) {
	p := b.Plants.One(id)
	return b.thing(s.sort, id, b.kept(s.sort), func(t *almanac.Thing, page *paged) {
		facts, whose := b.kitchenFacts(id)
		page.after, page.credit = facts, "Plant: "+kew+"."
		if whose != "" {
			page.credit += " " + capital(whose) + ": " + usda + "."
		}
		if len(p.Called) > 0 {
			page.more = append(page.more, leaves.Note{Words: inWords(p)})
		}
		if p.Short {
			page.more = append(page.more, leaves.Note{Words: fmt.Sprintf("A short page: our sources say little of this one as a food. %d of the %d are like it.", b.lessThanWhole(), len(b.Plants.All()))})
		}
		page.ways = b.waysOn(s, t)
		page.foot = []leaves.Button{b.compareWith("Compare", id)}
		if p.Mapped() {
			page.foot = append(page.foot, s.way("Where it grows", grownView, id))
		}
	})
}

// goesInto are the blends that an entry goes into.
func (b *Book) goesInto(s shelf, id string, from int) (leaves.Leaf, bool) {
	t := b.one(s.sort, id)
	if t == nil {
		return leaves.Leaf{}, false
	}
	var of []*almanac.Thing
	for _, x := range blends.With(b.Blends, id) {
		of = append(of, b.one(blend, x.ID))
	}
	out := b.list("Blends with "+lowered(t), blend, of, from, leaves.Button{Label: t.Name, Act: b.pages.Act(b.refTo(id))}, bar("Blends whose sources name it", figure(len(of))))
	return out, len(of) > 0
}

// tied is all that leads to an entry, as rows.
func (b *Book) tied(s shelf, id string, from int) (leaves.Leaf, bool) {
	t := b.one(s.sort, id)
	if t == nil {
		return leaves.Leaf{}, false
	}
	refs := b.tiedTo(t)
	l := compendium.List{Title: "All about " + lowered(t), Credit: "What our sources tie it to. Words: " + wiki + ". " + eachOwn, Wide: 14, Tall: 14, Middle: leaves.Button{Label: t.Name, Act: b.pages.Act(b.refTo(id))}}
	for _, r := range refs {
		room, has := b.pages.Link(r)
		sort, _ := r.Of()
		if has {
			l.Rows = append(l.Rows, leaves.Item{Name: room.Name, Under: sort, Act: leaves.To(room.Link)})
		}
	}
	return l.Leaf(from), len(l.Rows) > 0
}

// oilOf is how much of a molecule a named oil held, as its table prints it.
func oilOf(o measured.Oil) string {
	unit := o.Unit
	if strings.HasPrefix(unit, "%") {
		return leaves.Exact(o.Value) + unit
	}
	return leaves.Exact(o.Value) + " " + unit
}
