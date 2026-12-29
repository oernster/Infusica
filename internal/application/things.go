package application

import (
	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/told"
)

// noPhotograph stands where a photograph would be beside another that is held.
const noPhotograph = "No photograph that may be shown was found."

// paged is the page of a thing with what its subject adds to it.
type paged struct {
	ref    told.Ref
	thing  *almanac.Thing
	beside []told.Ref // what the arrows go through
	// before and after stand round the thing's own facts, first over its words and more under them.
	before, after [][2]string
	first, more   []leaves.Block
	// see are the ways on; ways stand in their place where there are any.
	see    []told.Ref
	ways   []leaves.Button
	foot   []leaves.Button
	credit string
	shots  []string
	// of says whose the photograph is that a thing without one has borrowed.
	of string
}

// thing is the page of one of a sort, with what stands beside it in the list it is from.
func (b *Book) thing(sort, id string, beside []*almanac.Thing, more func(*almanac.Thing, *paged)) (leaves.Leaf, bool) {
	t := b.one(sort, id)
	if t == nil {
		return leaves.Leaf{}, false
	}
	p := paged{ref: told.Ref(sort + "/" + id), thing: t, beside: compendium.Refs(sort, beside), see: t.See, shots: t.Photographs}
	if more != nil {
		more(t, &p)
	}
	return b.laid(p), true
}

// The room of the photographs of a page: of one alone and of two, one over the other in landscape.
const (
	mostShots          = 2
	oneShot, oneTall   = 420, 820
	firstShot, nextLow = 310, 240
	pairLow            = 400
	wordsLarger        = 2
	toldShare          = 1.1
)

// laid sets a page out: its photographs with the ways on under them, beside its name, its words and its facts. One
// without a photograph has no place for one (FR-020).
func (b *Book) laid(p paged) leaves.Leaf {
	of := *p.thing
	of.Photographs = p.shots[:min(len(p.shots), mostShots)]
	out := b.pages.Leaf(compendium.Page{Ref: p.ref, Thing: &of, Beside: p.beside, Credit: p.credit})
	if out.Credit == "" { // a place of which no sentence is quoted
		out.Credit = placeCredit
	}
	out.Foot = nil
	if out.Article != "" {
		out.Foot = []leaves.Button{{Label: compendium.ReadAbout, Act: leaves.Read()}}
	}
	out.Foot = append(out.Foot, p.foot...)

	facts := p.before
	for _, f := range of.Facts {
		facts = append(facts, [2]string{f.Name, f.Value})
	}
	facts = append(facts, p.after...)
	name := []leaves.Block{leaves.Name{Name: of.Name, Under: of.Under}}
	var say, known, see []leaves.Block
	if words := of.Says(); len(words) > 0 {
		say = []leaves.Block{leaves.Say{Words: words, Plus: wordsLarger}}
	}
	if len(facts) > 0 {
		known = []leaves.Block{leaves.Facts{Rows: facts}}
	}
	if len(p.ways) > 0 {
		see = []leaves.Block{leaves.See{Title: "See also", Ways: p.ways}}
	} else {
		see = b.pages.See("See also", p.see...)
	}
	words := flat(p.first, say)
	out.Tall = flat(name, words, known, p.more, see)
	shot := func(id string, low, tall int) []leaves.Block {
		says := p.of
		if says == "" {
			says = b.Almanac.Gallery.One(id).Shows
		}
		return []leaves.Block{leaves.Shot{Picture: b.pages.Picture(id), Says: says, Low: low, Tall: tall, Weight: 1}}
	}
	switch shots := of.Photographs; len(shots) {
	case 0:
		right := flat(words, p.more)
		out.Wide = []leaves.Column{{Share: 1, Blocks: flat(name, known, see)}, {Share: toldShare, Blocks: right}}
		if len(right) == 0 {
			out.Wide = out.Wide[:1]
		}
	case 1:
		out.Wide = []leaves.Column{{Share: 1, Blocks: flat(shot(shots[0], oneShot, 0), see)}, {Share: toldShare, Blocks: flat(name, words, known, p.more)}}
		out.Tall = flat(shot(shots[0], oneShot, oneTall), out.Tall)
	default:
		out.Wide = []leaves.Column{{Share: 1, Blocks: flat(shot(shots[0], firstShot, 0), shot(shots[1], nextLow, 0), see)}, {Share: toldShare, Blocks: flat(name, words, known, p.more)}}
		two := leaves.Split{Weight: 1, Parts: []leaves.Column{{Share: 1, Blocks: shot(shots[0], pairLow, 0)}, {Share: 1, Blocks: shot(shots[1], pairLow, 0)}}}
		out.Tall = flat([]leaves.Block{two}, out.Tall)
	}
	return out
}

// own makes a page that of a thing: its arrows, its article, its notes and its way back.
func (b *Book) own(sort string, of *almanac.Thing, beside []*almanac.Thing, out leaves.Leaf) leaves.Leaf {
	like := b.pages.Leaf(compendium.Page{Ref: told.Ref(sort + "/" + of.ID), Thing: of, Beside: compendium.Refs(sort, beside)})
	out.Called, out.Matter, out.Article, out.Arrows, out.Before, out.After = like.Called, like.Matter, like.Article, like.Arrows, like.Before, like.After
	if !out.Middle.Act.Does() {
		out.Middle = like.Middle
	}
	if of.Article() != "" {
		out.Foot = append([]leaves.Button{{Label: compendium.ReadAbout, Act: leaves.Read()}}, out.Foot...)
	}
	return out
}

// list is a page of things as rows.
func (b *Book) list(title, sort string, of []*almanac.Thing, from int, middle leaves.Button, over ...leaves.Block) leaves.Leaf {
	return compendium.List{Title: title, Credit: "Words: " + wiki + ". " + eachOwn, Rows: b.pages.Rows(sort, of), Wide: 14, Tall: 14, Over: over, Middle: middle}.Leaf(from)
}

// firstOf are the first photographs of some things, of those that have one.
func firstOf(of ...*almanac.Thing) (out []string) {
	for _, t := range of {
		out = append(out, t.Photographs[:min(1, len(t.Photographs))]...)
	}
	return out
}

// toMoments is what leads to each moment: places first, then what stands on the shelves and the rest.
func (b *Book) toMoments() map[told.Ref][]told.Ref {
	out := map[told.Ref][]told.Ref{}
	for _, sort := range []string{place, herb, spice, blend, chilli, molecule, custom} {
		for _, t := range b.all(sort) {
			for _, r := range t.See {
				if of, _ := r.Of(); of == almanac.MomentSort {
					out[r] = append(out[r], told.Ref(sort+"/"+t.ID))
				}
			}
		}
	}
	return out
}

// The ways on and the rows of the same kind that the page of a moment has at the most.
const waysOfMoment, sameKind = 5, 4

// momentPage is the page of one moment: when and where, what is not agreed and whom and what it leads to (FR-080). One
// without a photograph of its own shows that of what it is about, named as such.
func (b *Book) momentPage(at leaves.Link) (leaves.Leaf, bool) {
	like, has := b.history.Leaf(at)
	if !has {
		return leaves.Leaf{}, false
	}
	m := b.Almanac.Moments.One(at.ID)
	p := paged{ref: told.Ref(almanac.MomentSort + "/" + m.ID), thing: &m.Thing, before: [][2]string{{"When", m.Date}}, shots: m.Photographs}
	for _, f := range [][2]string{{"Where", m.Place}, {"Kind", m.Kind}, {"Not agreed", m.Contested}} {
		if f[1] != "" {
			p.before = append(p.before, f)
		}
	}
	for _, id := range m.People {
		p.see = append(p.see, told.Ref(almanac.PersonSort+"/"+id))
	}
	p.see = append(append(p.see, b.ofMoment[p.ref]...), m.See...)
	p.see = p.see[:min(len(p.see), waysOfMoment)]
	for _, r := range append(m.See[:len(m.See):len(m.See)], p.see...) {
		if t := b.Almanac.One(r); len(p.shots) == 0 && t != nil && len(t.Photographs) > 0 {
			p.shots, p.of = t.Photographs[:1], t.Name
		}
	}
	if len(p.shots) == 0 {
		same := b.Almanac.Moments.Where(func(o *almanac.Moment) bool { return o.Kind == m.Kind && o != m })
		if len(same) > 0 {
			rows := leaves.Items{First: dateWide, Low: 80}
			for _, o := range same[:min(len(same), sameKind)] {
				rows.Rows = append(rows.Rows, b.moment(o))
			}
			p.more = []leaves.Block{bar("Of the same kind", count(len(same)+1, "in all")), rows}
		}
	}
	out := b.laid(p)
	out.Arrows, out.Before, out.After, out.Middle = like.Arrows, like.Before, like.After, like.Middle
	return out, true
}
