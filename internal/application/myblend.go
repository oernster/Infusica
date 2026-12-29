package application

import (
	"cmp"
	"math"
	"slices"
	"strconv"
	"strings"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/record"
	"remarkablepro-common/domain/told"

	"infusica/internal/domain/own"
)

// partFills are the fills of the parts of the reader's blends, in their order. No two are the same in hue and pattern;
// past the last they begin again and the numbers tell them apart.
var partFills = slices.Concat(stripFills, []leaves.Fill{
	{Hue: leaves.Cyan}, {Hue: leaves.White, Pattern: "waves"}, {Hue: leaves.Green, Pattern: "upright"}, {Hue: leaves.Orange, Pattern: "checks"},
	{Hue: leaves.Red}, {Hue: leaves.Yellow, Pattern: "up"}, {Hue: leaves.Purple}, {Hue: leaves.Green, Pattern: "dots"}, {Hue: leaves.Cyan, Pattern: "grid"}, {Hue: leaves.Orange},
})

func fillOf(i int) leaves.Fill { return partFills[i%len(partFills)] }

// noWeight stands where the weight of a part is wanted.
const noWeight = "no weight yet"

// The figures of a part that are entered; its slot is as the diary has those of an ingredient.
const partGrams, partPrice = "grams", "price"

func partSlot(no int, part string) string { return "line/" + figure(no) + "/" + part }

// partCalledIn is what a part of an entry is called; its name may have been taken away.
func partCalledIn(i record.Ingredient) string { return cmp.Or(i.Name, diary.NoName) }

// calledParts are parts by what each is called, so that one whose name was taken away is told of too.
func calledParts(of []record.Ingredient) []record.Ingredient {
	out := slices.Clone(of)
	for i, p := range out {
		out[i].Name = partCalledIn(p)
	}
	return out
}

// How many parts stand in the jar on the page of a blend in each layout; more have a page of their own.
const partsWide, partsTall = 9, 8

// inLayers are the parts of an entry as they lie in its jar.
func (b *Book) inLayers(e record.Entry) (out []layer) {
	for no, s := range own.ByWeight(e.Lines) {
		i := e.Lines[no]
		l := layer{name: partCalledIn(i), under: i.Form, weight: noWeight, fill: fillOf(no), act: leaves.To(b.mine.Link(diary.LineView, e.No, figure(no)))}
		if s.Known {
			l.part = s.Percent / 100
			l.weight, l.share = diary.Weighed(i.Grams), percentOf(s.Percent)
		}
		out = append(out, l)
	}
	return out
}

// inAll is what the parts of an entry weigh together, for the end of a bar; empty where none is weighed.
func inAll(e record.Entry) string {
	t := e.Weight()
	switch {
	case len(t.Missing) == len(e.Lines):
		return ""
	case t.Whole():
		return diary.Grams(t.Sum) + " in all"
	}
	return diary.Grams(t.Sum) + ", " + count(len(t.Missing), "not weighed")
}

// inTheJar is a blend in its jar with its parts; else what to do while it has none.
func (b *Book) inTheJar(e record.Entry, title string, low, partsMost int) []leaves.Block {
	if len(e.Lines) == 0 {
		return []leaves.Block{bar(title, ""), says("Nothing is in the jar yet. Add the parts one by one; each has its weight and its share of the whole.")}
	}
	of := b.inLayers(e)
	if len(of) > partsMost {
		rest := layer{name: count(len(of)-partsMost+1, "more parts"), under: "on a page of their own", fill: white, act: leaves.To(b.mine.Link(diary.LinesView, e.No, ""))}
		for _, l := range of[partsMost-1:] {
			rest.part += l.part
		}
		of = append(of[:partsMost-1:partsMost-1], rest)
	}
	return []leaves.Block{bar(title, inAll(e)), leaves.Draw{What: layers(of), Low: max(low, len(of)*90), Weight: 3}}
}

// myBlend is the page of a blend of the reader's own: its parts in a jar, how it is made and its trials (FR-100).
func (b *Book) myBlend(e record.Entry) leaves.Leaf {
	const nameLow, nameMost, howLow, howMost = 162, 190, 152, 420
	const wideTrials, tallTrials = 3, 2
	how := b.mine.SortOf(MyBlend).Some(diary.How)[0]
	name := []leaves.Block{b.mine.Pen(e, itsName, nameLow, nameMost)}
	made := []leaves.Block{b.mine.Pen(e, how, howLow, howMost)}
	if h, begun := b.begunFrom(e); begun {
		made = append(made, h)
	}
	foot := []leaves.Button{b.adding(e)}
	var see []leaves.Button
	if len(e.Lines) > 0 {
		foot = append(foot, b.trying(e))
		see = append(see, b.seen("What it costs", e, diary.CostView), leaves.Button{Label: "Make more or less", Act: leaves.To(b.mine.Link(diary.ScaleView, e.No, "0"))})
	}
	jar := func(most int) []leaves.Block { return b.inTheJar(e, "Its parts", 480, most) }
	trials := b.trialsOf(e)
	tried := func(shown int) (out []leaves.Block) {
		ways := see
		if len(trials) == 0 {
			out = []leaves.Block{bar("Its trials", ""), says("None yet. A trial keeps the blend as it is on the day, whatever you change here later.")}
		} else {
			out = []leaves.Block{bar("Its trials", figure(len(trials))), leaves.Entries{Rows: b.trialRows(trials[:min(shown, len(trials))], false), Low: entryLow, Most: 120}}
		}
		if len(trials) > shown {
			ways = append(slices.Clone(see), b.goes("All trials", trialsView, ""))
		}
		if len(ways) > 0 {
			out = append(out, leaves.See{Ways: ways})
		}
		return out
	}
	out := b.mine.Of(e, "My blend", append(foot, b.mine.Deleting(e)...)...)
	out.Wide = []leaves.Column{{Share: 1.2, Blocks: flat(name, jar(partsWide))}, {Share: 1, Blocks: flat(made, tried(wideTrials))}}
	out.Tall = flat(name, jar(partsTall), made, tried(tallTrials))
	return out
}

// begunFrom says which blend of the app one was copied from.
func (b *Book) begunFrom(e record.Entry) (leaves.Block, bool) {
	r := b.Almanac.Recipes.One(e.Facts[diary.FromHeld])
	if r == nil {
		return nil, false
	}
	return leaves.See{Ways: []leaves.Button{b.to("Copied from "+r.Name, told.Ref(almanac.RecipeSort+"/"+r.ID))}}, true
}

// adding is the button that adds a part.
func (b *Book) adding(e record.Entry) leaves.Button {
	return leaves.Button{Label: "Add a part", Act: leaves.To(b.mine.Link(chosenView, e.No, figure(len(e.Lines))))}
}

// partsAt is where the parts of an entry stand: a blend has them on its page.
func (b *Book) partsAt(e record.Entry) leaves.Link {
	if e.Sort == MyBlend {
		return b.mine.Page(e)
	}
	return b.mine.Link(diary.LinesView, e.No, "")
}

// allParts are all the parts of an entry on a page of their own.
func (b *Book) allParts(e record.Entry, from int) leaves.Leaf {
	const wide, tall = 9, 14
	title := "What is in it"
	if e.Sort == MyTrial {
		title = "What went in that day"
	}
	out := b.mine.Leaf(title, "", leaves.Button{Label: "Back to it", Act: leaves.To(b.mine.Page(e))}, b.adding(e))
	if len(e.Lines) == 0 {
		return both(out, leaves.Name{Name: "Nothing written down yet"})
	}
	page := func(each int) []leaves.Block {
		part := leaves.PartOf(len(e.Lines), each, from)
		of := b.inLayers(e)[part.From:part.To]
		return []leaves.Block{b.mine.Entitled(e, record.Said(e)), bar(diary.Count(len(e.Lines), "part", "parts"), inAll(e)), leaves.Draw{What: layers(of), Low: len(of) * 90, Weight: 1}}
	}
	out.Listing = leaves.Listing{Rows: len(e.Lines), Wide: wide, Tall: tall}
	out.Wide, out.Tall = []leaves.Column{{Share: 1, Blocks: page(wide)}}, page(tall)
	return out
}

// part is the page of one part: which herb or spice it is, how much, its price and whether whole or ground (FR-100).
func (b *Book) part(e record.Entry, with string) (leaves.Leaf, bool) {
	no, err := strconv.Atoi(with)
	if err != nil || no < 0 || no >= len(e.Lines) {
		return leaves.Leaf{}, false
	}
	i, here := e.Lines[no], b.mine.Link(diary.LineView, e.No, with)
	ask := func(label, value, view, with string) leaves.Asked {
		return leaves.Asked{Label: label, Value: value, Act: leaves.To(b.mine.Link(view, e.No, with))}
	}
	lines := []leaves.Block{leaves.Lines{Title: "Tap a line to change it", Low: 92, Rows: []leaves.Asked{
		ask("What it is", i.Name, chosenView, with), ask("How much", diary.Weighed(i.Grams), diary.FigureView, partSlot(no, partGrams)), ask("The price of a kilogram", i.Price, diary.FigureView, partSlot(no, partPrice)),
	}}}
	form := leaves.Choices{Title: "Whole or ground?", Across: 2, Low: 96, Most: 120}
	for _, f := range forms {
		now := i
		if now.Form = f; i.Form == f {
			now.Form = ""
		}
		form.Of = append(form.Of, leaves.Button{Label: f, On: i.Form == f, Act: leaves.Write(func() leaves.Link { return b.mine.Change(e.Holding(no, now), here) })})
	}
	lines = append(lines, form)
	if s := own.ByWeight(e.Lines)[no]; s.Known {
		lines = append(lines, leaves.Big{Label: "Its share of all that is weighed", Value: percentOf(s.Percent), Fill: leaves.Yellow})
	}
	is := b.whatItIs(partCalledIn(i))
	out := b.mine.Leaf("What goes in", "", leaves.Button{Label: "Back to it", Act: leaves.To(b.partsAt(e))},
		leaves.Button{Label: "Take it out", Act: leaves.Write(func() leaves.Link { return b.mine.Change(e.Holding(no, record.Ingredient{}), b.partsAt(e)) })},
		leaves.Button{Label: "Done", Act: leaves.To(b.partsAt(e))})
	if whose := b.credited(i.Name); whose != "" {
		out.Credit = whose
	}
	out.Wide = []leaves.Column{{Share: 1, Blocks: is}, {Share: 1.1, Blocks: lines}}
	out.Tall = flat(is, lines)
	return out, true
}

// credited is whose the photograph of a thing is, before what every page of the reader's own says; no more than that
// for one of which there is none.
func (b *Book) credited(name string) string {
	t := b.meant(name)
	if t == nil || len(t.Photographs) == 0 {
		return ""
	}
	return b.pages.Credit(nil, t.Photographs[0]) + " " + diary.Stays
}

// whatItIs is a herb or spice that something of the reader's is of: its photograph, the way to its page and what of it
// is on the shelf. One that the app does not tell of says so.
func (b *Book) whatItIs(name string) []leaves.Block {
	t := b.meant(name)
	if t == nil {
		return []leaves.Block{leaves.Name{Name: name}, says("Infusica has no page of that name, so it does not know what is on your shelf of it.")}
	}
	out := []leaves.Block{leaves.Name{Name: t.Name, Under: t.Under}}
	if p := b.pages.Face(t); p.Has() {
		out = append(out, leaves.Shot{Picture: p, Low: 260, Weight: 1})
	}
	see := []leaves.Button{b.to("About "+lowered(t), b.refTo(t.ID))}
	for _, j := range b.mine.All(MyJar) {
		if b.meant(j.Facts[what]) == t {
			out = append(out, says("On your shelf: "+jarSays(j)+"."))
			see = append(see, b.seen("The jar", j, MyJar))
			break
		}
	}
	return append(out, leaves.See{Ways: see})
}

// whichPart is the page a herb or a spice is chosen on for a part; the part is in the place's With.
func (b *Book) whichPart(e record.Entry, at leaves.Link) (leaves.Leaf, bool) {
	const each, wide, tall, low, most = 36, 4, 3, 60, 116
	no, err := strconv.Atoi(at.With)
	if err != nil || no < 0 || no > len(e.Lines) || e.Sort != MyBlend && e.Sort != MyTrial {
		return leaves.Leaf{}, false
	}
	var i record.Ingredient
	back := b.partsAt(e)
	if no < len(e.Lines) {
		i, back = e.Lines[no], b.mine.Link(diary.LineView, e.No, at.With)
	}
	part := leaves.PartOf(len(b.either), each, at.From)
	page := func(across int) []leaves.Block {
		of := leaves.Choices{Across: across, Low: low, Most: most}
		for _, t := range b.either[part.From:part.To] {
			now := i
			now.Name = t.Name
			of.Of = append(of.Of, leaves.Button{Label: t.Name, On: b.meant(i.Name) == t, Act: leaves.Write(func() leaves.Link {
				return b.mine.Change(e.Holding(no, now), b.mine.Link(diary.LineView, e.No, at.With))
			})})
		}
		return []leaves.Block{bar("Herbs and spices by name", b.either[part.From].Name+" to "+b.either[part.To-1].Name), of}
	}
	out := b.mine.Leaf("Which one goes in?", "", leaves.Button{Label: "Back to it", Act: leaves.To(back)},
		leaves.Button{Label: "Write another", Act: leaves.To(b.mine.Link(diary.TypeView, e.No, partSlot(no, diary.Name)))}, leaves.Button{Label: "Leave it", Act: leaves.To(back)})
	out.Listing = leaves.Listing{Rows: len(b.either), Wide: each, Tall: each}
	out.Wide, out.Tall = []leaves.Column{{Share: 1, Blocks: page(wide)}}, page(tall)
	return out, true
}

// copied is a blend of the reader's own begun from a recipe of the app. A line that the app has a weight for is in
// grams, by the herb or spice it is of where that is plain; any other stays as it is printed.
func (b *Book) copied(r *almanac.Recipe) record.Entry {
	const gramsTo = 10 // a tenth of a gram
	e := record.Entry{Sort: MyBlend}.Writing(diary.Name, ink.Words{Typed: r.Name}).With(diary.FromHeld, r.ID)
	at := slices.IndexFunc(b.Amounts, func(a weights) bool { return a.Recipe == r.ID })
	for no, printed := range r.Amounts {
		i := record.Ingredient{Name: printed}
		if at >= 0 {
			for _, l := range b.Amounts[at].Rows {
				if l.Line == printed {
					i = record.Ingredient{Name: partOnly(printed), Grams: strconv.FormatFloat(math.Round(l.Grams*gramsTo)/gramsTo, 'f', -1, 64)}
				}
			}
		}
		name, form := i.Name, ""
		if rest, is := strings.CutPrefix(strings.ToLower(name), ground+" "); is {
			name, form = rest, ground
		}
		if t := b.meant(strings.ReplaceAll(name, "-", " ")); t != nil {
			i.Name, i.Form = t.Name, form
		}
		e = e.Holding(no, i)
	}
	return e
}

// dryBlend is the kind of the recipes that can be copied.
const dryBlend = "dry blend"

// toCopy is the list of the blends of the app to copy one of (FR-100).
func (b *Book) toCopy(from int) leaves.Leaf {
	listed := b.Almanac.Recipes.Where(func(r *almanac.Recipe) bool { return r.Group == dryBlend })
	l := compendium.List{Tall: 16,
		Title: "Copy one held here", Kind: diary.Yours, Credit: fromWhere(listed), Middle: b.goes("My blends", mixesView, ""),
		Over: []leaves.Block{says("A tap makes a copy that is yours; the one here stays as it is.")},
	}
	for _, r := range listed {
		whose, _, _ := strings.Cut(r.Book, ", ") // who wrote it; its page has the book too
		row := leaves.Item{Name: r.Name, Under: whose, End: count(len(r.Amounts), "parts"), Act: leaves.Write(func() leaves.Link { return b.mine.Page(b.mine.Add(b.copied(r))) })}
		if slices.ContainsFunc(b.whole, func(a weights) bool { return a.Recipe == r.ID }) {
			row.End += ", weighed"
		}
		l.Rows = append(l.Rows, row)
	}
	return l.Leaf(from)
}
