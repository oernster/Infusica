package application

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/record"

	"infusica/internal/domain/own"
)

// trialsOf are the trials of a blend, the latest first.
func (b *Book) trialsOf(e record.Entry) (out []record.Entry) {
	for _, t := range b.mine.All(MyTrial) {
		if t.Refs[ofBlend] == e.No {
			out = append(out, t)
		}
	}
	return out
}

// blendOf is the blend that a trial is of; false where it was deleted.
func (b *Book) blendOf(t record.Entry) (record.Entry, bool) {
	e, has := b.mine.Numbered(t.Refs[ofBlend])
	return e, has && e.Sort == MyBlend
}

// trialRows are trials as rows by their days. Those that stand under no blend say which one they are of.
func (b *Book) trialRows(all []record.Entry, named bool) []leaves.Kept {
	rows := b.mine.Kept(all, outcome, b.mine.Opens)
	for i, e := range all {
		if !named {
			rows[i].Name = ink.Words{Typed: record.Said(e)}
			rows[i].Under = cmp.Or(inAll(e), "nothing weighed")
			if t := e.Weight(); !t.Whole() && t.Sum > 0 { // a row has no room to say how many are not weighed
				rows[i].Under = "over " + diary.Grams(t.Sum)
			}
		}
	}
	return rows
}

// trying begins a trial with the blend as it is today: the blend may change, the trial keeps this one (FR-100). What the
// pen wrote since the page was drawn is in it.
func (b *Book) trying(e record.Entry) leaves.Button {
	return leaves.Button{Label: "Make a trial", Act: leaves.Write(func() leaves.Link {
		now, _ := b.mine.Numbered(e.No)
		return b.mine.Page(b.mine.Add(record.Entry{Sort: MyTrial, Lines: now.Lines}.Writing(diary.Name, now.Words[diary.Name]).Linked(ofBlend, e.No)))
	})}
}

// weight is a weight of a change; what had none is said.
func weight(v float64, known bool) string {
	if !known {
		return "no weight"
	}
	return diary.Grams(v)
}

// noForm stands for a form that nobody wrote down.
const noForm = "in no form you wrote down"

// changed says in a few sentences what became of a blend since a trial of it.
func changed(c own.Changes) (out []string) {
	const most = 3 // sentences; what more there is to say is counted
	if len(c.In) > 0 {
		out = append(out, "New since: "+stopped(within(c.In)))
	}
	if len(c.Out) > 0 {
		out = append(out, "Taken out since: "+stopped(within(c.Out)))
	}
	for _, w := range c.Weighed {
		out = append(out, fmt.Sprintf("%s was %s and is %s now.", capital(shortName(w.Name)), weight(w.Then, w.ThenKnown), weight(w.Now, w.NowKnown)))
	}
	for _, f := range c.Formed {
		out = append(out, fmt.Sprintf("%s was %s and is %s now.", capital(shortName(f.Name)), cmp.Or(f.Then, noForm), cmp.Or(f.Now, noForm)))
	}
	if len(out) > most {
		out = append(out[:most-1], count(len(out)-most+1, "more parts weigh something else or go in in another form."))
	}
	return out
}

// trial is the page of one: the blend as it was that day beside the blend as it is now and how it came out (FR-100).
func (b *Book) trial(e record.Entry) leaves.Leaf {
	const nameMost, penLow, penMost, oneBar = 180, 180, 260, 130
	sort := b.mine.SortOf(MyTrial)
	wrote := sort.Some(outcome, next)
	name := []leaves.Block{b.mine.Pen(e, itsName, 160, nameMost)}
	lines := []leaves.Block{leaves.Lines{Title: "Tap a line to change it", Rows: b.mine.Asked(e, sort.Some(on, grind, toasted)...), Low: 74, Most: 96}}
	came := []leaves.Block{b.mine.Rating(e), b.mine.Pen(e, wrote[0], penLow, penMost), b.mine.Pen(e, wrote[1], penLow, penMost)}
	see := []leaves.Button{b.seen("Its parts", e, diary.LinesView)}
	if len(e.Lines) > 0 {
		see = append(see, b.seen("What it cost", e, diary.CostView))
	}
	out := b.mine.Of(e, sort.Title, append([]leaves.Button{b.tastes(e)}, b.mine.Deleting(e)...)...)
	of := []blended{{head: ink.Words{Typed: "On " + record.Said(e)}, says: inAll(e), parts: calledParts(e.Lines)}}
	heads, tell := []string{"That day"}, []string{"The blend it is a trial of is not here any more. What went in that day stays."}
	if now, has := b.blendOf(e); has {
		out.Middle = b.seen("Blend", now, MyBlend)
		if c := own.Since(calledParts(e.Lines), calledParts(now.Lines)); c.None() {
			tell = []string{"The parts of the blend are the same today."}
		} else {
			of = append(of, blended{head: ink.Words{Typed: "Your blend today"}, says: inAll(now), parts: calledParts(now.Lines)})
			heads = append(heads, "Today")
			tell = append([]string{"You have changed the blend since; this trial stays as it was."}, changed(c)...)
		}
	}
	const talk = 190 // letters that leave the room of a row
	rows := 8
	if len(namesIn(of)) > rows || len(strings.Join(tell, " ")) > talk {
		rows-- // the rest is counted
	}
	went := []leaves.Block{bar("What went in that day", ""), says("Nothing is written down yet of what went in.")}
	if len(e.Lines) > 0 {
		went = []leaves.Block{bar("What went in that day", ""), leaves.Draw{What: cutBars(of), Low: oneBar * len(of), Most: 250 * len(of), Weight: 1}, keyed(of, rows, heads...), says(tell...)}
	}
	went = append(went, leaves.See{Ways: see})
	out.Wide = []leaves.Column{{Share: 1, Blocks: flat(name, lines, came)}, {Share: 1.1, Blocks: went}}
	out.Tall = flat([]leaves.Block{pair(.8, name, lines)}, went, came[:1], []leaves.Block{pair(1, came[1:2], came[2:])})
	return out
}

// everyTrial is the list of them all.
func (b *Book) everyTrial(from int) leaves.Leaf {
	const each = 9
	all := b.mine.All(MyTrial)
	out := b.mine.Leaf("All my trials", "", b.goes("My blends", mixesView, ""))
	if len(all) == 0 {
		return both(out, leaves.Name{Name: "No trial yet"}, says("A trial begins on the page of a blend of yours."))
	}
	part := leaves.PartOf(len(all), each, from)
	out.Listing = leaves.Listing{Rows: len(all), Wide: each, Tall: each}
	return both(out, bar("Trials, the latest first", figure(len(all))), leaves.Entries{Rows: b.trialRows(all[part.From:part.To], true)})
}

// compares says that entries of a sort can stand side by side.
func compares(sort string) bool { return sort == MyBlend || sort == MyTasting }

// some is a page of some entries of a sort by their numbers.
func some(view, sort, numbers string) leaves.Link {
	return leaves.Link{Subject: Mine, Place: leaves.Place{View: view, ID: sort, With: numbers}}
}

// pick is the page that blends or tastings are chosen on to stand side by side (FR-103).
func (b *Book) pick(at leaves.Link) (leaves.Leaf, bool) {
	if !compares(at.ID) {
		return leaves.Leaf{}, false
	}
	other, shows := leaves.Button{Label: "Tastings", Act: leaves.To(b.mine.Picking(MyTasting, ""))}, diary.How
	if at.ID == MyTasting {
		other, shows = leaves.Button{Label: "Blends", Act: leaves.To(b.mine.Picking(MyBlend, ""))}, taste
	}
	return b.mine.Pick(b.mine.All(at.ID), at.ID, at, shows, func(with string) leaves.Link { return some(sideView, at.ID, with) }, other), true
}

// mineBeside are blends as bars of their parts or tastings in words (FR-103).
func (b *Book) mineBeside(at leaves.Link) (leaves.Leaf, bool) {
	const low, most, rows = 170, 280, 18
	of := b.mine.Chosen(at.ID, at.With)
	if !compares(at.ID) || len(of) == 0 {
		return leaves.Leaf{}, false
	}
	out := b.mine.Leaf("Side by side", "", leaves.Button{}, leaves.Button{Label: "Choose others", Act: leaves.To(b.mine.Picking(at.ID, at.With))})
	if at.ID == MyTasting {
		return both(out, b.tastingsBeside(of), says("What one of them lacks says so. An empty place is never taken for a no.")), true
	}
	var all []blended
	var heads []string
	bare := 0
	for i, e := range of {
		if len(e.Weight().Missing) == len(e.Lines) {
			bare++
			continue
		}
		all = append(all, blended{head: b.mine.Head(e), says: inAll(e), parts: calledParts(e.Lines)})
		heads = append(heads, []string{"First", "Second", "Third"}[i])
	}
	if len(all) == 0 {
		return both(out, leaves.Name{Name: "Nothing weighed yet"}, says("Blends stand side by side by the shares of their parts. Weigh the parts first.")), true
	}
	tell := []string{"Each bar is the whole of a blend, whatever it weighs. A part has the same number and look in all of them."}
	if bare > 0 {
		tell = append(tell, diary.Count(bare, "blend has no part that is weighed, so it has no bar.", "blends have no part that is weighed, so they have no bar."))
	}
	drawn := leaves.Draw{What: cutBars(all), Low: low * len(all), Most: most * len(all), Weight: 1}
	key := keyed(all, rows, heads...)
	out.Wide = []leaves.Column{{Share: 1.25, Blocks: []leaves.Block{drawn, says(tell...)}}, {Share: 1, Blocks: []leaves.Block{key}}}
	out.Tall = []leaves.Block{drawn, key, says(tell...)}
	return out, true
}

// tastingsBeside are tastings in the words of the reader.
func (b *Book) tastingsBeside(of []record.Entry) leaves.Side {
	sort := b.mine.SortOf(MyTasting)
	side := b.mine.Compare(of, false, sort.Some(on, tastedAs)...)
	side.Rows = append(side.Rows, b.mine.Compare(of, true, sort.Some(smell, taste, after)...).Rows...)
	for _, f := range families {
		row := leaves.Compared{Label: f.name}
		for _, e := range of {
			row.Cells = append(row.Cells, leaves.Cell{Words: ink.Words{Typed: leaves.Joined(f.chosen(e.Marks))}})
		}
		if slices.ContainsFunc(row.Cells, leaves.Cell.Has) {
			side.Rows = append(side.Rows, row)
		}
	}
	return side
}
