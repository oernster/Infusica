package application

import (
	"strings"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/record"
)

// The sorts of what the reader writes down.
const (
	MyBlend   = "blend"
	MyTrial   = "trial"
	MyJar     = "jar"
	MyGarden  = "garden"
	MyTasting = "tasting"
)

// The views of My herbs and spices beside those that every diary has; one of an entry is named by its sort.
const (
	mixesView   = "mixes"    // the blends of the reader's own
	trialsView  = "trials"   // all the trials
	shelfView   = "shelf"    // the jars, by name or by what is left
	pantryView  = "pantry"   // the blends of the app beside the shelf
	yearView    = "year"     // the garden through a year
	tastedView  = "tastings" // all the tastings
	marksView   = "marks"    // the words for a taste and a smell
	sideView    = "side"
	chosenView  = "which" // which herb or spice a part is
	byLeft      = "left"  // the shelf by what is left
	bestTasting = "rating"
)

// The fields of the entries.
const (
	grind   = "grind"
	toasted = "toasted"
	outcome = "outcome"
	next    = "next"

	what     = "what" // the herb or the spice in a jar
	inForm   = "form"
	cameFrom = "bought"
	opened1  = "opened"
	on       = "on"
	level    = "left"
	notice   = "notice"

	plant = "plant"
	work  = "work"
	much  = "much"
	saw   = "saw"

	tastedAs = "as"
	smell    = "smell"
	taste    = "taste"
	after    = "after"
)

// ofBlend and ofWhat are what an entry has the number of another under: a trial that of its blend, a tasting that of
// what was tasted.
const (
	ofBlend = diary.OfRecipe
	ofWhat  = "of"
)

// The works of the garden.
const (
	sown    = "sown"
	planted = "planted"
	picked  = "picked"
)

// The answers to whether a jar was opened.
const (
	wasOpened   = "yes"
	notOpened   = "not yet"
	daysUnknown = "yes, day not known"
)

const ground = "ground"

// forms are the forms a herb or a spice is kept and used in.
var forms = []string{"whole", "cut", "crushed", ground}

var itsName = record.Field{ID: diary.Name, Name: "Its name"}

var mySorts = []diary.Sort{
	{ID: MyBlend, One: "blend", Many: "blends", Title: "My blend", View: MyBlend, List: leaves.Place{View: mixesView}, File: "blends.csv", Fields: []record.Field{itsName, {ID: diary.How, Name: "How it is made"}}},
	{ID: MyTrial, One: "trial", Many: "trials", Title: "A trial", View: MyTrial, List: leaves.Place{View: trialsView}, Rated: true, File: "trials.csv", Fields: []record.Field{
		itsName, {ID: on, Name: "Made on", Kind: record.Day}, {ID: grind, Name: "Ground", Kind: record.Choice, Names: []string{"not at all", "coarse", "medium", "fine"}},
		{ID: toasted, Name: "Toasted first", Kind: record.Choice, Names: []string{"nothing", "some of it", "all of it"}},
		{ID: outcome, Name: "How it came out", Outcome: true}, {ID: next, Name: "Next time", Outcome: true},
	}},
	{ID: MyJar, One: "jar", Many: "jars", Title: "A jar of mine", View: MyJar, List: leaves.Place{View: shelfView}, File: "jars.csv", Fields: []record.Field{
		{ID: diary.Name, Name: "Its label, by hand"}, {ID: what, Name: "What is in it", Kind: record.Choice}, {ID: inForm, Name: "Whole or ground", Kind: record.Choice, Names: forms},
		{ID: cameFrom, Name: "Where it came from", Kind: record.Short}, {ID: opened1, Name: "Opened", Kind: record.Choice, Names: []string{wasOpened, notOpened, daysUnknown}}, {ID: on, Name: "Opened on", Kind: record.Day},
		{ID: level, Name: "What is left", Kind: record.Choice, Names: levelNames()}, {ID: notice, Name: "What you notice"},
	}},
	{ID: MyGarden, One: "garden entry", Many: "garden entries", Title: "In my garden", View: MyGarden, List: leaves.Place{View: yearView}, File: "garden.csv", Fields: []record.Field{
		{ID: plant, Name: "Plant", Kind: record.Choice}, {ID: work, Name: "Work", Kind: record.Choice, Names: []string{sown, planted, picked}}, {ID: on, Name: "Day", Kind: record.Day},
		{ID: much, Name: "How much", Kind: record.Short}, {ID: saw, Name: "What I saw"},
	}},
	{ID: MyTasting, One: "tasting", Many: "tastings", Title: "A tasting", View: MyTasting, List: leaves.Place{View: tastedView}, Rated: true, Marks: "Its words", File: "tastings.csv", Fields: []record.Field{
		{ID: diary.Name, Name: "What I tasted"}, {ID: on, Name: "Tasted on", Kind: record.Day}, {ID: tastedAs, Name: "Tasted", Kind: record.Choice, Names: []string{"dry", "in water", "in warm oil", "in a dish"}},
		{ID: smell, Name: "Smell"}, {ID: taste, Name: "Taste"}, {ID: after, Name: "A minute later"},
	}},
}

// diary is the reader's own pages.
func (b *Book) diary(keeps diary.Deps) *diary.Diary {
	const each, low, most = 36, 60, 116
	const fewLow, fewMost = 120, 230 // the height of a row where there are few
	few := func(title string, across int, under ...leaves.Block) diary.Choosing {
		return diary.Choosing{Title: title, Wide: across, Tall: 2, Low: fewLow, Most: fewMost, Under: under}
	}
	var plants, all []string
	for _, id := range b.Garden.Plants() {
		plants = append(plants, b.entry(id).Name)
	}
	for _, t := range b.either {
		all = append(all, t.Name)
	}
	return diary.Open(diary.App{
		Name: Name, Called: subjects[Mine-1], Short: shortly[Mine-1], Subject: Mine, Sorts: mySorts, Covers: unnamed,
		Place: func(e record.Entry, _ string) leaves.Place { return leaves.Place{View: e.Sort, ID: figure(e.No)} },
		Choosing: map[string]diary.Choosing{
			what:     {Title: "What is in it", Bar: "Herbs and spices by name", Names: all, Wide: 4, Tall: 3, EachWide: each, EachTall: each, Low: low, Most: most, Other: true},
			plant:    {Title: "The plant", Bar: "Those with a page in The herb garden", Names: plants, Wide: 4, Tall: 3, Low: low, Most: most, Other: true},
			inForm:   few("Whole or ground", len(forms)),
			opened1:  few("Opened?", 3),
			grind:    few("How it was ground", 4),
			toasted:  few("Toasted first?", 3),
			tastedAs: few("How it was tasted", 4),
		},
		Recipes: diary.Recipes{Sort: MyBlend, Batch: MyTrial, Fixed: "Toasting times and pans"},
	}, keeps)
}

// unnamed is what stands for the name of an entry that has none: a jar is called what is in it and a day of the garden
// what was done with which plant.
func unnamed(e record.Entry) string {
	switch {
	case !e.Words[diary.Name].Empty():
		return ""
	case e.Sort == MyJar:
		return e.Facts[what]
	case e.Sort == MyGarden && e.Facts[work] != "":
		return strings.TrimPrefix(e.Facts[plant]+", "+e.Facts[work], ", ")
	}
	return e.Facts[plant]
}

// meant is the herb or spice of the app that a name is of, whatever its capitals; nil for none.
func (b *Book) meant(name string) *almanac.Thing {
	for _, t := range b.either {
		if strings.EqualFold(t.Name, strings.TrimSpace(name)) {
			return t
		}
	}
	return nil
}

// Unwrites has the notes of an entry that is deleted removed by what else knows of them, as the desk does.
func (b *Book) Unwrites(by func(key string) error) { b.mine.Unwrites(by) }

// Penned, Put and Keep are what the desk asks of pages that are written on.
func (b *Book) Penned(of leaves.Subject) bool { return b.mine.Penned(of) }
func (b *Book) Put(slot string, w ink.Words)  { b.mine.Put(slot, w) }
func (b *Book) Keep() (says bool)             { return b.mine.Keep() }

// ours is a page of the reader's own.
func (b *Book) ours(at leaves.Link) (leaves.Leaf, bool) {
	if of, lost := b.mine.Shared(leaves.Link{}); lost { // only what could not be saved answers for no place at all
		return of, true
	}
	if of, has, own := b.instead(at); own {
		return of, has
	}
	if of, shared := b.mine.Shared(at); shared {
		return of, true
	}
	switch at.View {
	case "":
		return b.home(), true
	case mixesView:
		return b.mixed(at.From), true
	case trialsView:
		return b.everyTrial(at.From), true
	case shelfView:
		return b.shelved(at), true
	case pantryView:
		return b.pantry(at.From), true
	case yearView:
		return b.year(at)
	case tastedView:
		return b.everyTasting(at), true
	case diary.PickView:
		return b.pick(at)
	case sideView:
		return b.mineBeside(at)
	}
	e, has := b.mine.One(at.ID)
	if !has {
		return leaves.Leaf{}, false
	}
	switch at.View {
	case marksView:
		return b.tasteWords(e), e.Sort == MyTasting
	case chosenView:
		return b.whichPart(e, at)
	case e.Sort:
		return b.page(e), true
	}
	return leaves.Leaf{}, false
}

// page is that of an entry.
func (b *Book) page(e record.Entry) leaves.Leaf {
	switch e.Sort {
	case MyBlend:
		return b.myBlend(e)
	case MyTrial:
		return b.trial(e)
	case MyJar:
		return b.jar(e)
	case MyGarden:
		return b.inMyGarden(e)
	}
	return b.tasting(e)
}

// instead are the pages of the app's own that stand in place of those every diary has: a blend has parts in forms and a
// trial, where a recipe has ingredients and a batch. own is false for all others.
func (b *Book) instead(at leaves.Link) (of leaves.Leaf, has, own bool) {
	if at.View == diary.HeldView {
		return b.toCopy(at.From), true, true
	}
	e, is := b.mine.One(at.ID)
	if !is || e.Sort != MyBlend && e.Sort != MyTrial {
		return leaves.Leaf{}, false, false
	}
	switch at.View {
	case diary.LineView:
		of, has = b.part(e, at.With)
	case diary.LinesView:
		of, has = b.allParts(e, at.From), true
	case diary.CostView:
		of, has = b.cost(e, at.From)
	default:
		return leaves.Leaf{}, false, false
	}
	return of, has, true
}

// goes is a button to a page of My herbs and spices.
func (b *Book) goes(label, view, with string) leaves.Button {
	return leaves.Button{Label: label, Act: leaves.To(b.mine.Link(view, 0, with))}
}

// seen is a button to a page of an entry.
func (b *Book) seen(label string, e record.Entry, view string) leaves.Button {
	return leaves.Button{Label: label, Act: leaves.To(b.mine.Link(view, e.No, ""))}
}

// begins is a button that begins an entry of a sort.
func (b *Book) begins(label, sort string) leaves.Button {
	return leaves.Button{Label: label, Act: b.mine.Beginning(sort)}
}

// chooses are the names of a field as buttons on the page of an entry; a tap on the chosen one takes it back.
func (b *Book) chooses(e record.Entry, id string, across int, title string) leaves.Choices {
	const low, most = 90, 104
	f, _ := b.mine.SortOf(e.Sort).Field(id)
	out := leaves.Choices{Title: title, Across: across, Low: low, Most: most}
	for _, n := range f.Names {
		out.Of = append(out.Of, b.puts(e, id, n))
	}
	return out
}

// puts is a button that chooses a fact of an entry or takes it back.
func (b *Book) puts(e record.Entry, id, fact string) leaves.Button {
	chosen := e.Facts[id] == fact
	return leaves.Button{Label: fact, On: chosen, Act: leaves.Write(func() leaves.Link {
		now, _ := b.mine.Numbered(e.No)
		if chosen {
			return b.mine.Change(now.With(id, ""), b.mine.Page(e))
		}
		return b.mine.Change(now.With(id, fact), b.mine.Page(e))
	})}
}
