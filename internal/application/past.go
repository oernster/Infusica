package application

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/told"
)

// The views of the history that are this app's own.
const (
	customView  = "custom"
	customsView = "customs"
	herbsView   = "herbs"
	slaveryView = "war-and-slavery"
)

// The regions of the line of time are not parts of the world here but what a moment is of.
const (
	ofHerbs  = "Herbs"
	ofSpices = "Spices"
	ofBoth   = "Both"
	whatOf   = "Herb or spice"
)

// told is the line of time with the pages behind it (FR-078, FR-080, FR-082).
func (b *Book) told() compendium.History {
	return compendium.History{
		Pages: b.pages, Subject: History, Credit: "Words: " + wiki + ". Each moment is credited on its own page.",
		Pace:    dates.Pace{{From: -8000, To: 0, Step: 2000, Share: 17}, {From: 0, To: 1500, Step: 500, Share: 27}, {From: 1500, To: 1800, Step: 100, Share: 31}, {From: 1800, To: 2030, Step: 50, Share: 25}},
		Regions: []compendium.Region{{Name: ofHerbs, Of: ofHerbs}, {Name: ofSpices, Of: ofSpices}, {Name: ofBoth, Of: ofBoth}},
		Ways:    []told.Ref{"page/herbs-alone", "page/war-and-slavery", "page/customs"},
	}
}

func (b *Book) past(at leaves.Link) (leaves.Leaf, bool) {
	switch at.View {
	case customsView:
		return b.customs(at), true
	case customView:
		return b.thing(custom, at.ID, b.all(custom), nil)
	case herbsView:
		return b.herbsAlone(at.From), true
	case slaveryView:
		return b.warAndSlavery(at.From), true
	case compendium.MomentView:
		if at.ID == conquest {
			return b.banda(), true
		}
		return b.momentPage(at)
	}
	out, has := b.history.Leaf(at)
	for i := range out.Foot {
		if out.Foot[i].Label == byPlace {
			out.Foot[i].Label = whatOf
		}
	}
	if at.View == compendium.PlacesView {
		out.Title = whatOf
	}
	if at.View == compendium.PeopleView {
		out.Credit = "Words: " + wiki + ". Each portrait is credited on its own page."
	}
	longDates(out)
	return out, has
}

// longDates sets what sort of moment it was under the name where the date before it needs both of its lines.
func longDates(of leaves.Leaf) {
	const most = 22 // letters that one line of a date has room for
	blocks := slices.Clone(of.Tall)
	for _, c := range of.Wide {
		blocks = append(blocks, c.Blocks...)
	}
	for _, block := range blocks {
		if items, is := block.(leaves.Items); is {
			for i, r := range items.Rows {
				if utf8.RuneCountInString(r.Before) > most && r.BeforeUnder != "" {
					items.Rows[i].Under, items.Rows[i].BeforeUnder = strings.Join(slices.DeleteFunc([]string{r.BeforeUnder, r.Under}, func(s string) bool { return s == "" }), ", "), ""
				}
			}
		}
	}
}

// wayBy is one of the two ways to choose among the moments.
func wayBy(label, view string) leaves.Button { return way(label, History, view, "") }

// picked are the moments of herbs that the page of them shows with a photograph.
const pickedEach = 8

// herbsAlone are the moments of herbs on a line and as cards (FR-079).
func (b *Book) herbsAlone(from int) leaves.Leaf {
	all := b.Almanac.Moments.Where(func(m *almanac.Moment) bool { return m.Region == ofHerbs })
	slices.SortStableFunc(all, func(x, y *almanac.Moment) int { return cmp.Compare(x.Year, y.Year) })
	spices := len(b.Almanac.Moments.Where(func(m *almanac.Moment) bool { return m.Region == ofSpices }))
	part := leaves.PartOf(len(all), pickedEach, from)
	var cards []leaves.Card
	for _, m := range all[part.From:part.To] {
		c := leaves.Card{Name: m.Name, Under: []string{m.Date}, Act: b.pages.Act(told.Ref(almanac.MomentSort + "/" + m.ID)), Picture: b.pages.Face(&m.Thing)}
		if !c.Picture.Has() {
			c.Picture = b.faceOf(m.See)
		}
		if !c.Picture.Has() {
			c.Says = []string{noPhotograph}
		}
		cards = append(cards, c)
	}
	say := says(fmt.Sprintf("Our sources tell %d moments of spices and %d of herbs. That is what the pages we read wrote down, not how much people used either.", spices, len(all)))
	note := leaves.Note{Words: "A bar is one moment, a number stands for that many close together; yellow holds one shown below. A photograph is of the plant where the moment has none of its own."}
	line := leaves.Draw{Low: 190, Most: 200, What: func(r leaves.Room) []leaves.Mark {
		return greenLine(r, b.told().Pace, all, part)
	}}
	return leaves.Leaf{
		Title: "Herbs alone", Kind: compendium.Sourced, Credit: "Words: " + wiki + ". Each moment is credited on its own page.", Middle: back(History), Listing: leaves.Listing{Rows: len(all), Wide: pickedEach, Tall: pickedEach},
		Wide: []leaves.Column{{Share: 1, Blocks: []leaves.Block{say, line, note, leaves.Grid{Cards: cards, Across: 4, Low: 290}}}}, Tall: []leaves.Block{say, line, note, leaves.Grid{Cards: cards, Across: 2, Low: 250}},
		Foot: []leaves.Button{wayBy(whatOf, compendium.PlacesView), wayBy("By sort", compendium.KindsView)},
	}
}

// bare is 1 for a thing with no photograph of its own nor of what it leads to; it sorts such things last.
func (b *Book) bare(t *almanac.Thing) int {
	if b.pages.Face(t).Has() || b.faceOf(t.See).Has() {
		return 0
	}
	return 1
}

// faceOf is the photograph of the first of some things that has one.
func (b *Book) faceOf(refs []told.Ref) leaves.Picture {
	for _, r := range refs {
		if t := b.Almanac.One(r); t != nil {
			if p := b.pages.Face(t); p.Has() {
				return p
			}
		}
	}
	return leaves.Picture{}
}

// greenLine has the moments of herbs on one line of time; those of the page are yellow.
func greenLine(r leaves.Room, pace dates.Pace, all []*almanac.Moment, shown leaves.Part) (out []leaves.Mark) {
	const left, right, words, top, wide, apart = 4.0, 8.0, 26.0, 40.0, 14.0, 36.0
	span := r.W - left - right
	at := func(year int) float64 { return left + span*pace.At(year) }
	mid := top + (r.H-top)/2
	free := 0.0
	for _, s := range pace {
		for y := s.From; y < s.To; y += s.Step {
			x := at(y)
			name := figure(max(y, -y))
			if y < 0 {
				name += " BC"
			}
			out = append(out, leaves.Line(x, top, x, r.H, 2, leaves.Grey))
			if w := r.Width(name, leastPx, leaves.Plain); x >= free && x+w < r.W {
				out = append(out, leaves.Text{Words: name, X: x, Y: words, Px: leastPx})
				free = x + w + 14
			}
		}
	}
	out = append(out, leaves.Line(0, mid, r.W, mid, 4, ""))
	for i := 0; i < len(all); {
		from, to := i, i+1
		for to < len(all) && at(all[to].Year)-at(all[to-1].Year) < apart {
			to++
		}
		fill := herbFill
		if from < shown.To && to > shown.From {
			fill = yellow
		}
		a, z := at(all[from].Year), at(all[to-1].Year)
		if to-from == 1 {
			out = append(out, leaves.Box(a-wide/2, mid-34, wide, 68, fill, 2))
		} else {
			half := max(24, (z-a)/2+wide/2)
			middle := max(half, min((a+z)/2, r.W-half))
			out = append(out, leaves.Box(middle-half, mid-23, half+half, 46, fill, 4), leaves.Text{Words: figure(to - from), X: middle, Y: mid + 11, Px: leastPx, Looks: leaves.Bold, Anchor: leaves.Middle})
		}
		i = to
	}
	return out
}

// warAndSlavery are the moments of war, slavery and killing together (FR-081).
func (b *Book) warAndSlavery(from int) leaves.Leaf {
	l := compendium.List{Title: "War and slavery", Credit: "Words: " + wiki + ". Each moment is credited on its own page.", First: dateWide, Wide: 12, Tall: 12, Middle: back(History),
		Over: []leaves.Block{says("What the trade in spices cost people. Each stands on its page in the plain words of its source; where the counts of the dead differ, each has its own article.")}}
	hard := b.Almanac.Moments.Where(func(m *almanac.Moment) bool {
		return strings.Contains(m.Kind, "slavery") || strings.Contains(m.Kind, "war")
	})
	slices.SortStableFunc(hard, func(x, y *almanac.Moment) int { return cmp.Compare(x.Year, y.Year) })
	for _, m := range hard {
		l.Rows = append(l.Rows, b.moment(m))
	}
	return l.Leaf(from)
}

// conquest is the moment whose page has a drawing of its own; bandaMap is the photograph on it.
const conquest, bandaMap = "the-conquest-of-banda", "place-banda-islands-3"

// The numbers of the article on nutmeg: how many people there were, how many were left; and of that on Coen.
const (
	peopleHad, peopleLeft = 15_000, 1_000
	killed, enslaved      = 2_800, 1_700
	livesEach, livesRow   = 100, 30
)

// lives has a square for a hundred people of one historian's estimate; those left are black.
func lives(r leaves.Room) (out []leaves.Mark) {
	const many, left, air = peopleHad / livesEach, peopleLeft / livesEach, 3
	step := min(r.W/livesRow, r.H/(many/livesRow))
	for i := range many {
		fill := white
		if i < left {
			fill = black
		}
		out = append(out, leaves.Box(step*float64(i%livesRow)+air, step*float64(i/livesRow)+air, step-air-air, step-air-air, fill, 3))
	}
	return out
}

// banda is the page of the conquest of 1621, each count with the article that gives it.
func (b *Book) banda() leaves.Leaf {
	m := b.Almanac.Moments.One(conquest)
	const map1600 = "The islands on a map of about 1600"
	shot := func(low int) []leaves.Block {
		return []leaves.Block{leaves.Shot{Picture: b.pages.Picture(bandaMap), Says: map1600, Low: low, Weight: 1}}
	}
	coen, nutmeg := m.Words[0].Sentences, m.Words[1].Sentences
	drawn := []leaves.Block{bar("The article on nutmeg", "one square: 100 people"), leaves.Draw{What: lives, Low: 210, Most: 270},
		leaves.Key{Across: 1, Rows: []leaves.Keyed{{Fill: black, Words: "left afterwards"}, {Fill: white, Words: "killed, starved while fleeing, exiled or sold"}}}, leaves.Say{Words: nutmeg}}
	who := []leaves.Block{bar("The article on Coen", ""), leaves.Say{Words: append([]string{"Jan Pieterszoon Coen was governor-general of the Dutch East Indies."}, coen...), Whole: true}, leaves.Facts{Rows: [][2]string{{"Killed", leaves.Exact(killed)}, {"Enslaved", leaves.Exact(enslaved)}}}}
	note := leaves.Note{Words: "The counts differ and the sources do not agree. Each stands here with the article that gives it."}
	see := b.pages.See("See also", "place/banda-islands", "person/coen", "place/run-island", "spice/nutmeg")
	name := leaves.Name{Name: m.Date, Under: m.Place}
	like, _ := b.history.Leaf(leaves.At(History, compendium.MomentView, conquest))
	out := leaves.Leaf{
		Title: m.Name, Called: m.Name, Kind: compendium.Sourced, Credit: b.pages.Credit(m.Words, bandaMap), Middle: back(History), Foot: like.Foot,
		Article: like.Article, Matter: like.Matter, Arrows: like.Arrows, Before: like.Before, After: like.After,
		Wide: []leaves.Column{{Share: 1, Blocks: flat(shot(300), drawn)}, {Share: 1, Blocks: flat([]leaves.Block{name}, who, []leaves.Block{note}, see)}},
		Tall: flat([]leaves.Block{pair(1, []leaves.Block{name}, shot(200))}, who, drawn, []leaves.Block{note}, see),
	}
	return out
}

// firstCustoms are the customs that the page begins with.
var firstCustoms = []string{"kinome", "pesto-mortar", "bouquet-garni", "polish-dill", "wasabi-sharkskin", "kentos", "haldi", "yule-cardamom"}

// customs are what people do with herbs and spices, all or those of the one (FR-082). ID chooses.
func (b *Book) customs(at leaves.Link) leaves.Leaf {
	place := func(t *almanac.Thing) int {
		if i := slices.Index(firstCustoms, t.ID); i >= 0 {
			return i
		}
		return len(firstCustoms)
	}
	all := b.Almanac.Of(custom).Where(func(t *almanac.Thing) bool { return at.ID == "" || t.Group == at.ID || t.Group == "both" })
	slices.SortStableFunc(all, func(x, y *almanac.Thing) int {
		return cmp.Or(cmp.Compare(b.bare(x), b.bare(y)), cmp.Compare(place(x), place(y)))
	})
	part := leaves.PartOf(len(all), pickedEach, at.From)
	var cards []leaves.Card
	for _, t := range all[part.From:part.To] {
		c := b.card(custom, t, factOf(t, "Where"), factOf(t, "What"))
		if !c.Picture.Has() {
			if c.Picture = b.faceOf(t.See); c.Picture.Has() {
				c.Says = nil
			}
		}
		cards = append(cards, c)
	}
	say := says(fmt.Sprintf("%d ways people have with herbs and spices. Each is told in the words of its source. Where no photograph of the custom is held, the one shown is of the plant; those with neither come last.", len(all)))
	out := leaves.Leaf{
		Title: "Customs", Kind: compendium.Sourced, Credit: "Words: " + wiki + ". " + eachOwn, Middle: back(History), Listing: leaves.Listing{Rows: len(all), Wide: pickedEach, Tall: pickedEach},
		Wide: []leaves.Column{{Share: 1, Blocks: []leaves.Block{say, leaves.Grid{Cards: cards, Across: 4, Low: 380, Most: 2 * cardMost}}}}, Tall: []leaves.Block{say, leaves.Grid{Cards: cards, Across: 2, Low: 280, Most: cardMost}},
	}
	for _, c := range []struct{ label, id string }{{"All", ""}, {"Herbs", herb}, {"Spices", spice}} {
		if c.id == at.ID {
			out.Foot = append(out.Foot, leaves.Button{Label: c.label, On: true})
			continue
		}
		out.Foot = append(out.Foot, way(c.label, History, customsView, c.id))
	}
	return out
}
