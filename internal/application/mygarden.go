package application

import (
	"cmp"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/record"

	"infusica/internal/domain/own"
)

// works are the works of the garden with the mark of each: its shape tells it from the others without its hue.
var works = []struct {
	name, does string
	shape      leaves.Shape
	hue        string
}{
	{sown, "sown", leaves.Down, leaves.Yellow}, {planted, "planted", leaves.Square, leaves.Cyan}, {picked, "picked", leaves.Round, leaves.Green},
}

// noWork is the mark of a day of which nobody wrote down what was done.
const noWork = "not written"

// workMark is the mark of an entry about a place.
func workMark(e record.Entry, x, y, r float64) []leaves.Mark {
	for _, w := range works {
		if e.Facts[work] == w.name {
			return leaves.Dot(x, y, w.shape, w.hue, r)
		}
	}
	return leaves.Dot(x, y, leaves.Crossed, "", r)
}

// row is a plant of the garden with what was done with it in a year, the earliest first.
type row struct {
	plant string
	all   []record.Entry
}

// plot is what was done in the garden in a year by its plants, those begun first at the top.
func (b *Book) plot(year int) (out []row) {
	all := b.mine.All(MyGarden)
	slices.Reverse(all)
	slices.SortStableFunc(all, func(x, y record.Entry) int { return x.Day.Compare(y.Day) })
	for _, e := range all {
		if e.Day.Year != year {
			continue
		}
		name := cmp.Or(e.Facts[plant], "Plant "+leaves.NotWritten)
		at := slices.IndexFunc(out, func(r row) bool { return strings.EqualFold(r.plant, name) })
		if at < 0 {
			at = len(out)
			out = append(out, row{plant: name})
		}
		out[at].all = append(out[at].all, e)
	}
	return out
}

const monthsOfYear = 12

// calendar is some plants through a year, a line for each with a mark on every day that something was written of. ringed
// is the entry a page is about, 0 for none; a red line is where the year has come to, left out in one that is over
// (FR-102).
func (b *Book) calendar(rows []row, year, ringed int) leaves.Drawing {
	const (
		wide, part, head, r   = 270, .22, 56, 17 // how wide the names are at most and as a share of the drawing
		monthPx, namePx, down = 34, 38, 13
		ring, ringEdge, apart = 30, 6, 12
		thick                 = 4
	)
	beside := r + ringEdge // room for a mark on the first day of the year and on the last
	if ringed != 0 {
		beside = ring + ringEdge
	}
	today := b.today()
	return func(room leaves.Room) (out []leaves.Mark) {
		names := math.Min(wide, room.W*part)
		each := (room.W - names - float64(beside)) / monthsOfYear
		letters := 3
		if room.Width("May", leastPx, leaves.Bold) > each-apart/2 {
			letters = 1
		}
		step := (room.H - head) / float64(len(rows))
		at := func(d dates.Date) float64 { return names + each*own.Through(d) }
		for m := range monthsOfYear {
			x := names + each*float64(m)
			out = append(out, leaves.Line(x, head, x, room.H, 2, leaves.Grey), leaves.Text{Words: time.Month(m + 1).String()[:letters], X: x + each/2, Y: head - 18, Px: monthPx, Least: leastPx, Looks: leaves.Bold, Anchor: leaves.Middle, Room: each - apart/2})
		}
		if today.Year == year {
			out = append(out, leaves.Line(at(today), head, at(today), room.H, thick, leaves.Red))
		}
		for i, p := range rows {
			y := head + step*float64(i)
			mid := y + step/2
			out = append(out, leaves.Line(0, y, room.W, y, 2, ""),
				leaves.Text{Words: p.plant, X: 4, Y: mid + down, Px: namePx, Least: leastPx, Looks: leaves.Bold, Room: names - float64(beside) - apart/2, Cut: true},
				leaves.Line(at(p.all[0].Day), mid, at(p.all[len(p.all)-1].Day), mid, thick, ""))
			for _, e := range p.all {
				if e.No == ringed {
					out = append(out, leaves.Disc{X: at(e.Day), Y: mid, R: ring, Fill: white, Edge: ringEdge})
				}
				out = append(out, workMark(e, at(e.Day), mid, r)...)
			}
			if last := p.all[len(p.all)-1]; ringed == 0 { // on the page of an entry a tap would lead to where the reader is
				out = append(out, leaves.Tap{X: 0, Y: y, W: room.W, H: step, Act: b.mine.Opens(last)})
			}
		}
		return out
	}
}

// workKey says what the marks of the garden are, for a line under a calendar; the cross of a day of which nobody wrote
// down what was done is told of where there is one.
func workKey(crossed bool) leaves.Drawing {
	return func(r leaves.Room) (out []leaves.Mark) {
		const size, after, apart, down, thick = 17, 34, 70, 12, 4
		x := float64(size + 4)
		for _, w := range works {
			out = append(out, leaves.Dot(x, r.H/2, w.shape, w.hue, size)...)
			out = append(out, leaves.Text{Words: w.does, X: x + after, Y: r.H/2 + down, Px: labelPx})
			x += after + r.Width(w.does, labelPx, leaves.Plain) + apart
		}
		if crossed {
			out = append(out, leaves.Dot(x, r.H/2, leaves.Crossed, "", size)...)
			out = append(out, leaves.Text{Words: noWork, X: x + after, Y: r.H/2 + down, Px: labelPx})
			x += after + r.Width(noWork, labelPx, leaves.Plain) + apart
		}
		return append(out, leaves.Line(x, 0, x, r.H, thick, leaves.Red), leaves.Text{Words: "today", X: x + after - size, Y: r.H/2 + down, Px: labelPx})
	}
}

// keyHigh is how high workKey is.
const keyHigh = 48

// workKeyed is the key of a calendar of some plants.
func workKeyed(of []row) leaves.Block {
	crossed := slices.ContainsFunc(of, func(r row) bool {
		return slices.ContainsFunc(r.all, func(e record.Entry) bool { return e.Facts[work] == "" })
	})
	return leaves.Draw{What: workKey(crossed), Low: keyHigh, Most: keyHigh}
}

// yearsWritten are the years of the garden there is something of, the latest first.
func (b *Book) yearsWritten() (out []int) {
	for _, e := range b.mine.All(MyGarden) {
		if !slices.Contains(out, e.Day.Year) {
			out = append(out, e.Day.Year)
		}
	}
	slices.Sort(out)
	slices.Reverse(out)
	return out
}

// gardenRows are entries of the garden as rows: the plant, what was done and when, then what the reader saw.
func (b *Book) gardenRows(all []record.Entry) []leaves.Kept {
	rows := b.mine.Kept(all, saw, b.mine.Opens)
	for i, e := range all {
		rows[i].Name.Typed = cmp.Or(e.Facts[plant], "Plant "+leaves.NotWritten)
		rows[i].Under = cmp.Or(e.Facts[work], noWork) + ", " + e.Day.Format("2 Jan")
	}
	return rows
}

// year is the garden through a year; which one is in the place's With, the latest there is anything of where it is not
// (FR-102).
func (b *Book) year(at leaves.Link) (leaves.Leaf, bool) {
	const wide, tall, low, rowMost, shown = 7, 8, 92, 130, 5
	years := b.yearsWritten()
	begin := b.begins("New entry", MyGarden)
	if len(years) == 0 {
		return both(b.mine.Leaf("The garden's year", "", leaves.Button{}, begin), leaves.Name{Name: "Nothing written down yet"},
			says("Write down what you sowed, planted and picked, each on its day. They then stand here along the year. Infusica reminds you of nothing.")), true
	}
	year := years[0]
	if at.With != "" {
		n, err := strconv.Atoi(at.With)
		if err != nil || !slices.Contains(years, n) {
			return leaves.Leaf{}, false
		}
		year = n
	}
	foot := []leaves.Button{begin}
	now := slices.Index(years, year)
	for _, beside := range []int{now + 1, now - 1} { // the year before and the one after of which there is something
		if beside >= 0 && beside < len(years) {
			foot = append(foot, b.goes(figure(years[beside]), yearView, figure(years[beside])))
		}
	}
	rows := b.plot(year)
	var last []record.Entry
	for _, r := range rows {
		last = append(last, r.all...)
	}
	slices.SortStableFunc(last, func(x, y record.Entry) int { return y.Day.Compare(x.Day) })
	out := b.mine.Leaf("The garden's year", "", leaves.Button{}, foot...)
	page := func(each int) []leaves.Block {
		part := leaves.PartOf(len(rows), each, at.From)
		here := rows[part.From:part.To]
		return []leaves.Block{bar("What you did in "+figure(year), diary.Count(len(rows), "plant", "plants")), leaves.Draw{What: b.calendar(here, year, 0), Low: 56 + low*len(here), Most: 56 + rowMost*len(here), Weight: 1}, workKeyed(here)}
	}
	recent := []leaves.Block{bar("The last entries", ""), leaves.Entries{Low: entryLow, Rows: b.gardenRows(last[:min(shown, len(last))])}, says("Every day here is one you wrote down.")}
	out.Listing = leaves.Listing{Rows: len(rows), Wide: wide, Tall: tall}
	out.Wide = []leaves.Column{{Share: 1.5, Blocks: page(wide)}, {Share: 1, Blocks: recent}}
	out.Tall = flat(page(tall), recent)
	return out, true
}

// inMyGarden is the page of one entry of the garden (FR-102).
func (b *Book) inMyGarden(e record.Entry) leaves.Leaf {
	const sawLow, sawMost, high = 260, 420, 210
	sort := b.mine.SortOf(MyGarden)
	did := b.chooses(e, work, len(works), "What did you do?")
	facts := leaves.Lines{Title: "Tap a line to change it", Low: 84, Most: 104, Rows: b.mine.Asked(e, sort.Some(plant, on, much)...)}
	pen := b.mine.Pen(e, sort.Some(saw)[0], sawLow, sawMost)
	left := []leaves.Block{did, facts, pen}
	var right []leaves.Block
	t := b.meant(e.Facts[plant])
	for _, r := range b.plot(e.Day.Year) {
		if b.mine.IsKept(e) && slices.ContainsFunc(r.all, func(o record.Entry) bool { return o.No == e.No }) {
			title := "All of " + figure(e.Day.Year)
			if t != nil {
				title = "Your " + lowered(t) + " in " + figure(e.Day.Year)
			}
			right = append(right, bar(title, "this entry is ringed"), leaves.Draw{What: b.calendar([]row{r}, e.Day.Year, e.No), Low: high, Most: high + 40}, workKeyed([]row{r}))
		}
	}
	if t != nil {
		ways := []leaves.Button{b.to("About "+lowered(t), b.refTo(t.ID))}
		if slices.Contains(b.Garden.Plants(), t.ID) {
			ways = append(ways, way("How the old books grow it", Garden, bedView, t.ID))
		}
		if p := b.pages.Face(t); p.Has() {
			right = append(right, leaves.Shot{Picture: p, Low: 300, Weight: 1, Says: t.Name})
		}
		right = append(right, leaves.See{Ways: ways})
	}
	out := b.mine.Of(e, sort.Title, b.mine.Deleting(e)...)
	out.Middle = leaves.Button{Label: "The year", Act: leaves.To(b.mine.Link(yearView, 0, ""))}
	if t != nil && len(t.Photographs) > 0 {
		out.Credit = b.pages.Credit(nil, t.Photographs[0]) + " " + diary.Stays
	}
	if len(right) == 0 {
		return both(out, left...)
	}
	return beside(out, 1, left, right)
}
