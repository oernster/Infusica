package fit

import (
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/record"
	"remarkablepro-common/domain/surface"
	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/testkit/leafkit"
	"remarkablepro-common/testkit/leafkit/ledger"
	"remarkablepro-common/ui/leaf"
	"remarkablepro-common/ui/screens"

	"infusica/internal/application"
	"infusica/internal/ui/shot"
	"infusica/testkit"
)

// longest is more than any line holds: what a reader types may be of any length.
var longest = testkit.Typed(strings.TrimSpace(strings.Repeat("WIDE WORDS ", 9)))

// oneWord is a name with no place to part it.
var oneWord = testkit.Typed(strings.Repeat("W", 14))

// The numbers of the wordy entries begin at these.
const (
	wordyBlend = 1000 * (iota + 1)
	wordyTrial
	wordyJar
	wordyGarden
	wordyTasting
)

// written is an entry of a sort with the same words in some boxes and with its facts, given as pairs.
func written(no int, sort string, words ink.Words, boxes []string, facts ...string) record.Entry {
	e := record.Entry{No: no, Sort: sort, Day: testkit.Today}
	for _, box := range boxes {
		e = e.Writing(box, words)
	}
	for i := 0; i < len(facts); i += 2 {
		e = e.With(facts[i], facts[i+1])
	}
	return e
}

// parts are so many of a blend, each with the widest name and figures; the first few have less written of them.
func parts(many int) (out []record.Ingredient) {
	forms := []string{"whole", "crushed", "", "ground"}
	for i := range many {
		out = append(out, record.Ingredient{Name: figure(i) + " " + longest.Typed, Grams: "9999.9", Price: "9999.99", Form: forms[i%len(forms)]})
	}
	if many > 4 {
		out[1].Grams, out[2].Price, out[3].Name = "", "", ""
		out[4].Name = oneWord.Typed
	}
	return out
}

func figure(n int) string { return strconv.Itoa(n) }

// full are entries in which everything is as long as it gets, written with the same words in every box; more jars,
// plants and years than a page has.
func full(words ink.Words) (all []record.Entry) {
	const jars, plants, years = 15, 13, 4
	name := []string{diary.Name}
	forms, levels := []string{"whole", "crushed", ""}, []string{"three quarters", "", "full", "empty", "a little"}
	works, held := []string{"sown", "planted", "picked", ""}, []string{longest.Typed, "Ceylon cinnamon", oneWord.Typed, "Coriander seed", ""}
	for i, many := range []int{0, 1, 5, 8, 9, 14, 22} {
		blend := written(wordyBlend+i, application.MyBlend, words, []string{diary.Name, diary.How}, diary.FromHeld, "beeton-curry-powder")
		blend.Lines = parts(many)
		trial := written(wordyTrial+i, application.MyTrial, words, []string{diary.Name, "outcome", "next"}, "grind", "not at all", "toasted", "some of it").Linked(diary.OfRecipe, blend.No).Rated(5)
		trial.Lines = parts(max(0, many-2))
		for k := range trial.Lines {
			trial.Lines[k].Grams, trial.Lines[k].Form = "8.5", "cut"
		}
		same := trial
		same.No, same.Lines = trial.No+100, blend.Lines
		all = append(all, blend, trial, same)
	}
	for i := range jars {
		e := written(wordyJar+i, application.MyJar, words, []string{diary.Name, "notice"}, "what", held[i%len(held)], "form", forms[i%len(forms)], "left", levels[i%len(levels)], "bought", longest.Typed, "opened", "yes")
		if i%2 == 1 {
			e = e.Writing(diary.Name, ink.Words{})
		}
		all = append(all, e)
	}
	for i := range plants {
		e := written(wordyGarden+i, application.MyGarden, words, []string{"saw"}, "plant", figure(i)+" "+longest.Typed, "work", works[i%len(works)], "much", longest.Typed)
		all = append(all, e)
	}
	for i := range years {
		e := written(wordyGarden+plants+i, application.MyGarden, words, nil, "plant", "Coriander leaf", "work", "picked")
		e.Day = dates.Date{Year: testkit.Today.Year - i, Month: time.January, Day: 1}
		all = append(all, e)
	}
	marked := written(wordyTasting, application.MyTasting, words, append(name, "smell", "taste", "after"), "as", "in warm oil").Linked("of", wordyJar).Rated(5)
	for _, w := range strings.Fields("minty lemony grassy rose lavender hay aniseed vanilla honey woody nutty toasted pine camphor smoky mossy mushroom dusty sour bitter onion hot cooling numbing") {
		marked = marked.Marked(w)
	}
	other := marked
	other.No, other.Refs = marked.No+1, map[string]int{"of": wordyTrial}
	bare := record.Entry{No: marked.No + 2, Sort: application.MyTasting, Day: testkit.Today}
	return append(all, marked, other, bare)
}

// copies are those of two days, the latest with entries that are new and one that is here with other words.
func copies(of []record.Entry) map[string][]record.Entry {
	other := of[len(of)-1]
	other.Rating = 1
	return map[string][]record.Entry{"2026-12-20": nil, "2026-12-24": append(of[:len(of)-1:len(of)-1], other, record.Entry{No: 9000, Sort: application.MyBlend, Day: testkit.Today})}
}

// others leaves out the pages side by side that are others over again: those of any but the first few.
func others(at leaves.Link) bool {
	if at.With == "" || at.View != diary.PickView && at.View != "side" {
		return false
	}
	return slices.ContainsFunc(strings.Split(at.With, ","), func(no string) bool {
		return !slices.Contains([]string{"1", "2", "4", "50", "51", "52", "1003", "1004", "1006", "5000", "5001", "5002"}, no)
	})
}

// only leaves out whatever the pages looked at lead to.
func only(leaves.Link) bool { return true }

// goes through My herbs and spices alone, from its own first page and from some further ones.
func goes(t *testing.T, name string, m *testkit.Mine, without func(leaves.Link) bool, further ...leaves.Link) {
	t.Run(name, func(t *testing.T) {
		leafkit.Crawl{Book: reached{m, further}, Name: application.Name, Motto: application.Motto, Kinds: []string{diary.Yours}, Least: 1 + len(further), Only: application.Mine, Leaves: without}.Everywhere(t)
	})
}

// reached is the app with pages that only an act leads to among those to look at.
type reached struct {
	*testkit.Mine
	further []leaves.Link
}

func (r reached) Entries(of leaves.Subject) []leaves.Entry {
	out := r.Mine.Entries(of)
	if of == application.Mine {
		for _, to := range r.further {
			out = append(out, leaves.Entry{Name: to.View, Link: to})
		}
	}
	return out
}

// beside is a page of some entries side by side.
func beside(sort, numbers string) leaves.Link {
	return leaves.Link{Subject: application.Mine, Place: leaves.Place{View: "side", ID: sort, With: numbers}}
}

// FR-100 to FR-104, NFR-LEGIBLE-001: every page of the reader's own in both layouts, over nothing, over the entries of
// the pictures and over some in which everything is as long as it gets, typed or by hand.
func TestEveryPageOfMineFits(t *testing.T) {
	hand := ink.Words{Strokes: slices.Concat(ledger.Stroke(20, 30).Strokes, ledger.Stroke(900, 90).Strokes, ledger.Stroke(60, 170).Strokes)}
	few := []record.Entry{written(1, application.MyJar, ink.Words{}, nil, "what", "Annatto", "left", "full"), written(2, application.MyBlend, ink.Words{}, nil), written(3, application.MyTrial, ink.Words{}, nil), written(4, application.MyTasting, ink.Words{}, nil), written(5, application.MyGarden, ink.Words{}, nil)}
	for name, all := range map[string][]record.Entry{"empty": nil, "of one each": few, "of a year": testkit.AYear(), "wordy": full(longest), "of one long word": full(oneWord), "by hand": full(hand)} {
		m := testkit.Wrote(all...)
		var further []leaves.Link
		if len(all) > 0 {
			m.Copies.Kept = copies(all)
			further = []leaves.Link{beside(application.MyBlend, "1,2,4"), beside(application.MyTasting, "50,51,52")}
			if name == "of one each" {
				further = further[:0]
			} else if name != "of a year" {
				further = []leaves.Link{beside(application.MyBlend, "1003,1004,1006"), beside(application.MyTasting, "5000,5001,5002")}
			}
		}
		goes(t, name, m, others, further...)
	}
}

// FR-100: a copy of every blend held here with a trial of it holds its words.
func TestEveryCopyOfAHeldBlendFits(t *testing.T) {
	m := testkit.Wrote()
	r := &leafkit.Reader{TB: t, Book: m, At: leaves.At(application.Mine, diary.HeldView, "")}
	var makes []leaves.Act
	for rows := r.Leaf().Listing.Rows; r.At.From < rows; r.At.From += r.Leaf().Listing.Wide {
		for _, c := range r.Leaf().Wide {
			for _, b := range c.Blocks {
				if of, is := b.(leaves.Items); is {
					for _, row := range of.Rows {
						makes = append(makes, row.Act)
					}
				}
			}
		}
	}
	var further []leaves.Link
	for _, act := range makes {
		copied := act.Do()
		r.At = copied
		made := r.Tap("Make a trial").At
		further = append(further, copied, made, leaves.At(application.Mine, diary.LinesView, copied.ID), leaves.At(application.Mine, diary.CostView, copied.ID), leaves.At(application.Mine, diary.LineView, copied.ID))
		further[len(further)-1].With = "0"
	}
	if len(makes) == 0 {
		t.Fatal("there is no blend to copy")
	}
	goes(t, "copied", m, only, further...)
}

// FR-104: the pages that stand only while something is under way.
func TestThePagesUnderWayFit(t *testing.T) {
	all := full(longest)
	open := func() (*testkit.Mine, *leafkit.Reader) {
		m := testkit.Wrote(all...)
		return m, &leafkit.Reader{TB: t, Book: m, At: leaves.At(application.Mine, "", "")}
	}
	bad := diary.Broken{File: longest.Typed[:60] + ".csv", Where: "line 1001", Found: strings.Repeat("9", 30) + "...", Wanted: "an entry with a number"}
	for name, broken := range map[string]*diary.Broken{"a copy": nil, "a broken copy": &bad} {
		m, r := open()
		m.Copies.Kept, m.Copies.Bad = copies(m.Store.All), broken
		goes(t, name, m, only, r.Tap("A copy of it all", "Bring a copy in").At)
	}
	m, r := open()
	m.Store.Err = ledger.ErrFull
	r.At = leaves.At(application.Mine, application.MyTasting, figure(wordyTasting))
	r.Rates(2)
	atlaskit.Over(t, 1, func(f atlaskit.Fit, l surface.Layout, _ int) {
		d := leafkit.Desk(m, &commonkit.Kept[dials.Set]{})
		d.Do(leaves.To(r.At))
		drawn := leaf.Shown(d, leaf.New(l, f.Fonts, screens.About{}, application.Motto, leafkit.Grey), "").Drawn
		f.Boxes("not saved", drawn)
		f.Fits("not saved", drawn)
	})
}

// NFR-FAST-001: two pages may be drawn at once: no drawing changes what another reads.
func TestPagesAreDrawnAtOnce(t *testing.T) {
	const atOnce = 3 // times each layout
	pages := shot.Mine(testkit.Held(), &commonkit.Log{})
	atlaskit.Over(t, atOnce, func(f atlaskit.Fit, l surface.Layout, _ int) {
		p := leaf.New(l, f.Fonts, screens.About{}, application.Motto, leafkit.Grey)
		for _, o := range pages {
			d := leafkit.Desk(o.Book, &commonkit.Kept[dials.Set]{})
			d.Do(leaves.To(o.At))
			leaf.Shown(d, p, "")
		}
	})
}
