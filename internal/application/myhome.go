package application

import (
	"math"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/record"

	"infusica/internal/domain/own"
)

// first is the page before anything is written down.
func (b *Book) first() leaves.Leaf {
	return b.mine.First(back(Blends), []leaves.Item{
		{Name: "A jar on my shelf", Under: "what it is, where it came from and what is left", Act: b.mine.Beginning(MyJar)},
		{Name: "A blend of my own", Under: "its parts by weight, from nothing", Act: b.mine.Beginning(MyBlend)},
		{Name: "A copy of a blend held here", Under: "yours to change", Act: leaves.To(b.mine.Link(diary.HeldView, 0, ""))},
		{Name: "A day in the garden", Under: "sown, planted or picked", Act: b.mine.Beginning(MyGarden)},
		{Name: "A tasting", Under: "how one smells and tastes", Act: b.mine.Beginning(MyTasting)},
	}, b.mine.Bringing())
}

// see is a row of ways on; no block where there is none.
func see(ways ...leaves.Button) []leaves.Block {
	if len(ways) == 0 {
		return nil
	}
	return []leaves.Block{leaves.See{Ways: ways}}
}

// home is the page My herbs and spices opens on: the shelf, the garden, the blends and the tastings, each with the way
// to all of it (FR-100 to FR-103).
func (b *Book) home() leaves.Leaf {
	const wideRows, tallRows = 3, 2
	if b.mine.Empty() {
		return b.first()
	}
	out := b.mine.Leaf(subjects[Mine-1], "", back(Blends), b.begins("New jar", MyJar), b.begins("New blend", MyBlend), b.begins("Garden entry", MyGarden), b.begins("New tasting", MyTasting))
	shelf := b.homeShelf()
	if b.mine.Lost() {
		shelf = append([]leaves.Block{diary.Loud(diary.NotRead)}, shelf...)
	}
	var year []leaves.Button
	mixes, tasted := b.mine.Copying(), []leaves.Button{b.goes("A copy of it all", diary.CopyView, "")}
	if len(b.mine.All(MyGarden)) > 0 {
		year = append(year, b.goes("The whole year", yearView, ""))
	}
	if len(b.mine.All(MyBlend)) > 0 {
		mixes = b.goes("All my blends", mixesView, "")
	}
	if len(b.mine.All(MyTasting)) > 0 {
		tasted = append([]leaves.Button{b.goes("All my tastings", tastedView, "")}, tasted...)
	}
	out.Wide = []leaves.Column{
		{Share: 1.15, Blocks: flat(shelf, b.homeGarden(wideRows), see(year...))},
		{Share: 1, Blocks: flat(b.homeBlends(wideRows), see(mixes), b.homeTastings(wideRows), see(tasted...))},
	}
	out.Tall = flat(shelf, b.homeGarden(tallRows), b.homeBlends(tallRows), see(append(year, mixes)...), b.homeTastings(tallRows), see(tasted...))
	return out
}

// homeShelf are the first jars of the shelf.
func (b *Book) homeShelf() []leaves.Block {
	const jars, low = 6, 276
	all := b.onShelf("")
	if len(all) == 0 {
		return []leaves.Block{bar("My shelf", ""), says("There is no jar on it yet.")}
	}
	return flat([]leaves.Block{bar("My shelf", diary.Count(len(all), "jar", "jars")), leaves.Draw{What: b.jarsOn(all[:min(jars, len(all))], jars, 1, false), Low: low, Weight: 2}},
		see(b.goes("The whole shelf", shelfView, ""), b.goes("What can I make?", pantryView, "")))
}

// homeGarden is so much of the garden's last year.
func (b *Book) homeGarden(most int) []leaves.Block {
	const head, low = 56, 86
	years := b.yearsWritten()
	if len(years) == 0 {
		return []leaves.Block{bar("My garden", ""), says("Nothing sown, planted or picked is written down yet.")}
	}
	rows := b.plot(years[0])
	all := diary.Count(len(rows), "plant", "plants")
	rows = rows[:min(most, len(rows))]
	return []leaves.Block{bar("My garden in "+figure(years[0]), all), leaves.Draw{What: b.calendar(rows, years[0], 0), Low: head + low*len(rows), Weight: 1}, workKeyed(rows)}
}

// homeBlends are the last blends.
func (b *Book) homeBlends(most int) []leaves.Block {
	const low, high = 100, 150
	all := b.mine.All(MyBlend)
	if len(all) == 0 {
		return []leaves.Block{bar("My blends", ""), says("There is none yet.")}
	}
	n := min(most, len(all))
	return []leaves.Block{bar("My blends", figure(len(all))), leaves.Draw{What: b.mixRows(all[:n]), Low: low * n, Most: high * n, Weight: 1}}
}

// entryLow is the least height of an entry in a list: its day keeps clear of the line under it.
const entryLow = 108

// homeTastings are the last tastings.
func (b *Book) homeTastings(most int) []leaves.Block {
	const high = 130
	all := b.mine.All(MyTasting)
	if len(all) == 0 {
		return []leaves.Block{bar("My tastings", ""), says("There is none yet.")}
	}
	return []leaves.Block{bar("My tastings", figure(len(all))), leaves.Entries{Rows: b.mine.Kept(all[:min(most, len(all))], taste, b.mine.Opens), Low: entryLow, Most: high}}
}

// mixRows are blends of the reader's own as rows, each with the bar of its parts in small. A tap opens the blend.
func (b *Book) mixRows(all []record.Entry) leaves.Drawing {
	const (
		namePx, wide, from    = 40, .5, .52 // shares of the width: of the name and to the bar
		up, down, rule        = 8, 36, 2
		barPart, least, reach = .45, 46, 6 // how much of a row the bar takes; the least it is high
		end, edge, middle     = 34, 3, 12
	)
	return func(r leaves.Room) (out []leaves.Mark) {
		each := r.H / float64(len(all))
		deep := math.Max(least, each*barPart)
		for i, e := range all {
			y := each * float64(i)
			mid := y + each/2
			parts := diary.Count(len(e.Lines), "part", "parts")
			if inAll(e) != "" {
				parts += ", " + diary.Grams(e.Weight().Sum)
			}
			out = append(out, headed(b.mine.Head(e), 0, mid-up, r.W*wide, namePx), leaves.Text{Words: parts, X: 0, Y: mid + down, Px: smallPx, Least: leastPx, Room: r.W * wide},
				leaves.Line(0, y+each, r.W, y+each, rule, leaves.Grey), chevron(r.W-reach, mid))
			x, long, weighed := r.W*from, r.W*(1-from)-end, false
			for no, s := range own.ByWeight(e.Lines) {
				if s.Known {
					w := long * s.Percent / 100
					out = append(out, leaves.Box(x, mid-deep/2, w, deep, fillOf(no), edge))
					x, weighed = x+w, true
				}
			}
			if !weighed {
				out = append(out, leaves.Text{Words: "nothing weighed yet", X: x, Y: mid + middle, Px: smallPx, Looks: leaves.Slanted})
			}
			out = append(out, leaves.Tap{X: 0, Y: y, W: r.W, H: each, Act: b.mine.Opens(e)})
		}
		return out
	}
}

// mixed is the list of the reader's own blends (FR-100).
func (b *Book) mixed(from int) leaves.Leaf {
	const each, low, most, shown = 8, 100, 230, 4
	all := b.mine.All(MyBlend)
	out := b.mine.Leaf("My blends", "", leaves.Button{}, b.begins("New blend", MyBlend), b.mine.Copying())
	if len(all) == 0 {
		return both(out, leaves.Name{Name: "No blend yet"}, says("Begin one with nothing in it or copy one that Infusica holds and change it as you like."))
	}
	if len(all) > 1 {
		out.Foot = append(out.Foot, leaves.Button{Label: "Side by side", Act: leaves.To(b.mine.Picking(MyBlend, ""))})
	}
	part := leaves.PartOf(len(all), each, from)
	here := all[part.From:part.To]
	out.Listing = leaves.Listing{Rows: len(all), Wide: each, Tall: each}
	rows := []leaves.Block{bar("Blends, the latest first", figure(len(all))), leaves.Draw{What: b.mixRows(here), Low: low * len(here), Most: most * len(here), Weight: 1}}
	tell := []leaves.Block{says("Each bar is a whole blend cut into the shares of its parts. Its own page says which is which.")}
	if trials := b.mine.All(MyTrial); len(trials) > 0 {
		tried := []leaves.Block{bar("The last trials", figure(len(trials))), leaves.Entries{Rows: b.trialRows(trials[:min(shown, len(trials))], true), Low: entryLow, Most: 150}}
		tell = flat(tried, see(b.goes("All my trials", trialsView, "")), tell)
	}
	return beside(out, 1.15, rows, tell)
}
