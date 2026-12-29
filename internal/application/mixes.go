package application

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/told"

	"infusica/internal/domain/blends"
)

// The views of the blends.
const (
	blendView = "blend"
	holdsView = "holds"
	likeView  = "like"
	curryView = "curry"
)

func (b *Book) mixes(at leaves.Link, d leaves.Reckoner) (leaves.Leaf, bool) {
	switch at.View {
	case "":
		return b.blendCards(at.From), true
	case regionView:
		return b.blendsByPlace(at.From), true
	case holdsView:
		return b.whatGoesIn(d), true
	case blendView:
		return b.mix(at.ID)
	case likeView:
		return b.alike(at)
	case curryView:
		return b.curries(), true
	}
	return leaves.Leaf{}, false
}

func (b *Book) regions() int { return groupsOf(b.all(blend)) }

func (b *Book) blendCards(from int) leaves.Leaf {
	all, last := b.pictured(b.kept(blend))
	part := leaves.PartOf(len(all), cardsShown, from)
	var cards []leaves.Card
	for _, t := range all[part.From:part.To] {
		cards = append(cards, b.card(blend, t, t.Under))
	}
	said := fmt.Sprintf("%d blends, from %d parts of the world", len(all), b.regions())
	return leaves.Leaf{
		Title: subjects[Blends-1], Kind: compendium.Sourced, Credit: eachOwn, Listing: leaves.Listing{Rows: len(all), Wide: cardsShown, Tall: cardsShown},
		Wide: []leaves.Column{{Share: 1, Blocks: []leaves.Block{bar(said+"; no one mix is the true one", last), leaves.Grid{Cards: cards, Across: 4, Low: 270, Most: cardMost}}}},
		Tall: []leaves.Block{bar(said, last), leaves.Grid{Cards: cards, Across: 3, Low: 350, Most: cardMost}},
		Foot: []leaves.Button{way(byPlace, Blends, regionView, ""), way("By what is in them", Blends, holdsView, "")},
	}
}

// blendsByPlace are the blends by the part of the world they are of.
func (b *Book) blendsByPlace(from int) leaves.Leaf {
	all := b.kept(blend)
	slices.SortStableFunc(all, func(x, y *almanac.Thing) int { return cmp.Compare(x.Group, y.Group) })
	l := compendium.List{Title: "Blends by place", Credit: "Words: " + wiki + ". " + eachOwn, Rows: b.pages.Rows(blend, all), Wide: 14, Tall: deepRows, Middle: back(Blends),
		Foot: []leaves.Button{way(byName, Blends, "", ""), way("By what is in them", Blends, holdsView, "")}}
	for i, t := range all {
		l.Rows[i].Line = t.Group
	}
	return l.Leaf(from)
}

// holding is what goes into a blend; the zero one for none.
func (b *Book) holding(id string) blends.Blend {
	if i := slices.IndexFunc(b.Blends, func(x blends.Blend) bool { return x.ID == id }); i >= 0 {
		return b.Blends[i]
	}
	return blends.Blend{}
}

// recipeOf is the way to a recipe of a blend: to its weights where a recipe has them all.
func (b *Book) recipeOf(id string) (leaves.Button, bool) {
	var any *almanac.Recipe
	for _, r := range b.Almanac.Recipes.All() {
		if r.Of != told.Ref(blend+"/"+id) {
			continue
		}
		if i := slices.IndexFunc(b.whole, func(a weights) bool { return a.Recipe == r.ID }); i >= 0 {
			return leaves.Button{Label: "A recipe by weight", Act: leaves.To(leaves.At(Laboratory, sharesView, ""), leaves.Preset{Dial: blendDial, To: i})}, true
		}
		if any == nil {
			any = &r
		}
	}
	if any == nil {
		return leaves.Button{}, false
	}
	return leaves.Button{Label: "A recipe", Act: b.pages.Act(told.Ref(almanac.RecipeSort + "/" + any.ID))}, true
}

// alikeLeast is how many entries two blends have in common to be called alike.
const alikeLeast = 2

const smallCards = 12

// mix is a blend opened (FR-034).
func (b *Book) mix(id string) (leaves.Leaf, bool) {
	t := b.one(blend, id)
	if t == nil {
		return leaves.Leaf{}, false
	}
	of := b.holding(id)
	entries := make([]*almanac.Thing, len(of.Holds))
	for i, e := range of.Holds {
		entries[i] = b.entry(e)
	}
	slices.SortStableFunc(entries, func(x, y *almanac.Thing) int { return cmp.Compare(x.Name, y.Name) })
	entries, _ = b.pictured(entries)
	var cards []leaves.Card
	for _, e := range entries[:min(len(entries), smallCards)] {
		cards = append(cards, orNone(leaves.Card{Name: e.Name, Picture: b.pages.Face(e), Act: b.pages.Act(b.refTo(e.ID))}))
	}
	var note []string
	if len(of.Unsure) > 0 {
		note = append(note, "Its sources also name "+leaves.Joined(of.Unsure)+" without saying which kind.")
	}
	if len(of.Others) > 0 {
		note = append(note, "With no page here: "+leaves.Joined(of.Others)+".")
	}
	say := []leaves.Block{leaves.Say{Words: t.Says()}}
	var notes, holds []leaves.Block
	if len(note) > 0 {
		notes = []leaves.Block{leaves.Note{Words: strings.Join(note, " ")}}
	}
	if len(cards) > 0 {
		holds = []leaves.Block{bar("What the sources put in it", count(len(entries), "named")), nil}
	}
	if rest := entries[len(cards):]; len(rest) > 0 {
		var ways []leaves.Button
		for _, e := range rest {
			ways = append(ways, b.to("", b.refTo(e.ID)))
		}
		notes = append([]leaves.Block{leaves.See{Title: "Also in it", Ways: ways}}, notes...)
	}
	grid := func(across int, low int) []leaves.Block {
		if len(cards) == 0 {
			return nil
		}
		holds := slices.Clone(holds)
		holds[1] = leaves.Grid{Cards: cards, Across: min(across, max(2, len(cards))), Low: low, Px: smallPx, Most: 420}
		return holds
	}
	name := []leaves.Block{leaves.Name{Name: t.Name, Under: t.Under + ", " + t.Group, Px: 52}}
	var shot []leaves.Block
	if len(t.Photographs) > 0 {
		shot = b.pages.Shot(t.Photographs[0], 380, 0, 1)
	}
	out := leaves.Leaf{
		Title: t.Name + ", opened", Kind: compendium.Sourced, Credit: b.pages.Credit(t.Words, t.Photographs[:min(1, len(t.Photographs))]...) + " The small photographs are credited on their own pages.",
		Wide: []leaves.Column{{Share: 1, Blocks: flat(shot, name, say)}, {Share: 1.15, Blocks: flat(grid(4, 220), notes)}},
		Tall: flat(name, say, grid(4, 240), notes),
	}
	if len(shot) > 0 {
		out.Tall = flat([]leaves.Block{leaves.Split{Weight: 1, Parts: []leaves.Column{{Share: 1.1, Blocks: shot}, {Share: 1, Blocks: flat(name, say)}}}}, grid(4, 240), notes)
	}
	if button, has := b.recipeOf(id); has {
		out.Foot = append(out.Foot, button)
	}
	if len(blends.Like(b.Blends, of, alikeLeast)) > 0 {
		out.Foot = append(out.Foot, way("Blends like it", Blends, likeView, id))
	}
	return b.own(blend, t, b.kept(blend), out), true
}

// firstFew are things by their names, those that a row has room for; the rest are counted.
func firstFew(of []*almanac.Thing) string {
	const room = 32
	var names []string
	long := 0
	for i, t := range of {
		name := lowered(t)
		if long += len(name) + 2; long > room && i > 0 {
			names = append(names, fmt.Sprintf("%d more", len(of)-i))
			break
		}
		names = append(names, name)
	}
	return leaves.Joined(names)
}

// alike are the blends that share the most with one.
func (b *Book) alike(at leaves.Link) (leaves.Leaf, bool) {
	t := b.one(blend, at.ID)
	if t == nil {
		return leaves.Leaf{}, false
	}
	one := b.holding(at.ID)
	l := compendium.List{Title: "Blends like " + lowered(t), Credit: "Counted by us in what the sources of each blend name: " + wiki + ". " + eachOwn, Wide: 14, Tall: 14, Middle: leaves.Button{Label: "The blend", Act: b.pages.Act(told.Ref(blend + "/" + at.ID))},
		Over: []leaves.Block{bar("With two or more things in common", "in common")}}
	for _, x := range blends.Like(b.Blends, one, alikeLeast) {
		other := b.one(blend, x.ID)
		var same []*almanac.Thing
		for _, e := range one.Holds {
			if x.Has(e) {
				same = append(same, b.entry(e))
			}
		}
		l.Rows = append(l.Rows, leaves.Item{Name: other.Name, Line: firstFew(same), End: figure(len(same)), Picture: b.pages.Face(other), Act: b.pages.Act(told.Ref(blend + "/" + x.ID))})
	}
	return l.Leaf(at.From), len(l.Rows) > 0
}
