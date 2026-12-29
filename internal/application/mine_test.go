package application_test

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/record"
	"remarkablepro-common/testkit/leafkit"
	"remarkablepro-common/testkit/leafkit/ledger"

	"infusica/internal/application"
	"infusica/testkit"
)

// latest is the highest number among the entries of the pictures.
const latest = 52

// mine is a page of My herbs and spices.
func mine(view string, no int, with string) leaves.Link {
	id := ""
	if no > 0 {
		id = strconv.Itoa(no)
	}
	return leaves.Link{Subject: application.Mine, Place: leaves.Place{View: view, ID: id, With: with}}
}

// reads is a reader on a page of My herbs and spices.
func reads(t *testing.T, m *testkit.Mine, at leaves.Link) *leafkit.Reader {
	t.Helper()
	return &leafkit.Reader{TB: t, Book: m, At: at}
}

// on takes a reader to a page.
func on(r *leafkit.Reader, to leaves.Link) *leafkit.Reader {
	r.At = to
	return r
}

// kept is an entry as the store has it.
func kept(t *testing.T, m *testkit.Mine, no int) record.Entry {
	t.Helper()
	i := slices.IndexFunc(m.Store.All, func(e record.Entry) bool { return e.No == no })
	if i < 0 {
		t.Fatalf("there is no entry %d", no)
	}
	return m.Store.All[i]
}

// entry is one of a sort with a name and with facts, given as pairs.
func entry(no int, sort, name string, facts ...string) record.Entry {
	e := record.Entry{No: no, Sort: sort, Day: testkit.Today}
	if name != "" {
		e = e.Writing(diary.Name, testkit.Typed(name))
	}
	for i := 0; i < len(facts); i += 2 {
		e = e.With(facts[i], facts[i+1])
	}
	return e
}

// ofParts is a blend of some parts.
func ofParts(no int, name string, parts ...record.Ingredient) record.Entry {
	e := entry(no, application.MyBlend, name)
	e.Lines = parts
	return e
}

func part(name, grams string) record.Ingredient { return record.Ingredient{Name: name, Grams: grams} }

// nowhere fails where a page is there that should not be.
func nowhere(t *testing.T, m *testkit.Mine, to ...leaves.Link) {
	t.Helper()
	for _, at := range to {
		if of, has := m.Leaf(at, nil); has {
			t.Errorf("%v: there is %q", at, of.Title)
		}
	}
}

// opens are the entries of a sort that a page has ways to, in their order.
func opens(r *leafkit.Reader, sort string) (out []string) {
	for _, a := range leafkit.Of(r.Leaf()).Acts {
		if a.Link.View == sort && a.Link.Subject == application.Mine && !slices.Contains(out, a.Link.ID) {
			out = append(out, a.Link.ID)
		}
	}
	return out
}

// FR-100 to FR-104: whatever the pages over the entries of the pictures lead to is there and each of their drawings
// can be drawn.
func TestEveryPageOfMineLeadsSomewhere(t *testing.T) {
	leafkit.Walk{Book: testkit.Wrote(testkit.AYear()...), Least: leastPages, Single: true}.Everywhere(t)
}

// FR-100: a blend is begun with nothing in it; each part has its weight, its form and its share. It is there after a restart.
func TestABlendIsWrittenDown(t *testing.T) {
	t.Parallel()
	m := testkit.Wrote()
	r := reads(t, m, mine("", 0, "")).Sees("Nothing written down yet").Tap("A blend of my own").Sees("Nothing is in the jar yet", "None yet. A trial keeps the blend")
	if r.Offers("Make a trial") || r.Offers("What it costs") || r.Offers("Make more or less") {
		t.Error("what an empty blend cannot do is offered")
	}
	r.Tap("Its name").Types("MINE").Tap("Add a part").Sees("Which one goes in?").Tap("Allspice").Sees("What goes in", "How much | The price of a kilogram").Misses("Its share")
	r.Tap("How much").Types("30").Sees("100.0%").Tap("whole")
	if i := m.Store.All[0].Lines[0]; i.Name != "Allspice" || i.Grams != "30" || i.Form != "whole" {
		t.Errorf("kept is %+v", i)
	}
	r.Tap("whole")
	if form := m.Store.All[0].Lines[0].Form; form != "" {
		t.Errorf("the form taken back is %q", form)
	}
	r.Tap("ground", "Done", "Add a part", "Write another").Types("Aé").Sees("Infusica has no page of that name")
	r.Tap("How much").Types("10").Tap("Done").Sees("40 g in all", "75.0%", "25.0%", "ground")
	again := reads(t, testkit.Wrote(m.Store.All...), mine("", 0, "")).Sees("MINE", "2 parts, 40 g")
	again.Tap("All my blends").Misses("Side by side", "nothing weighed yet")
	reads(t, testkit.Wrote(entry(1, application.MyBlend, "Bare")), mine("mixes", 0, "")).Sees("0 parts", "nothing weighed yet")
	on(r, mine(diary.LineView, 1, "1")).Tap("What it is", "Back to it", "Take it out").Sees("30 g in all")
	if !m.Penned(application.Mine) || m.Penned(application.Herbs) {
		t.Error("the pen writes elsewhere than in My herbs and spices")
	}
}

// FR-100: a trial keeps the blend as it was on the day, its forms too, whatever the blend becomes.
func TestATrialKeepsItsBlend(t *testing.T) {
	t.Parallel()
	m := testkit.Wrote(testkit.AYear()...)
	r := reads(t, m, mine(application.MyBlend, testkit.Curry, "")).Tap("Make a trial").Sees("The parts of the blend are the same today.")
	no, _ := strconv.Atoi(r.At.ID)
	if e := kept(t, m, no); e.Refs[diary.OfRecipe] != testkit.Curry || e.Lines[2].Form != "ground" || e.Words[diary.Name].Typed != "My curry powder" {
		t.Errorf("begun as %+v", e)
	}
	on(r, mine(application.MyTrial, testkit.First, "")).Sees("New since: fenugreek seed and clove.", "Taken out since: mustard.", "Cumin was 30 g and is 20 g now.", "not in it")
	on(r, mine(diary.LineView, testkit.Curry, "0")).Tap("How much").Types("50").Tap("cut")
	on(r, mine(diary.LineView, testkit.Curry, "1")).Tap("whole")
	on(r, mine(diary.LineView, testkit.Curry, "6")).Tap("How much").Types("3")
	on(r, mine(application.MyTrial, no, "")).Sees("You have changed the blend since", "Coriander seed was 40 g and is 50 g now.", "Clove was 2 g and is 3 g now.", "2 more parts weigh something else or go in in another form.")
	on(r, mine(diary.LineView, testkit.Curry, "0")).Tap("How much").Types("40").Tap("whole")
	on(r, mine(diary.LineView, testkit.Curry, "6")).Tap("How much").Types("2")
	on(r, mine(application.MyTrial, no, "")).Sees("Cumin was whole and is in no form you wrote down now.")
	r.Tap("Blend").Sees("My blend").Tap("Delete", "Yes, delete it")
	on(r, mine(application.MyTrial, no, "")).Sees("The blend it is a trial of is not here any more.").Misses("Today")
	on(r, mine("trials", 0, "")).Sees("Trials, the latest first | 3")
	bare := entry(7, application.MyTrial, "")
	reads(t, testkit.Wrote(bare), mine(application.MyTrial, 7, "")).Sees("Nothing is written down yet of what went in.").Misses("What it cost").Tap("Its parts").Sees("What went in that day", "Nothing written down yet")
	reads(t, testkit.Wrote(), mine("trials", 0, "")).Sees("No trial yet")
}

// FR-100: the pen's words from after the page was drawn are in what a tap on that page keeps.
func TestATapKeepsWhatThePenWrote(t *testing.T) {
	t.Parallel()
	m := testkit.Wrote(testkit.AYear()...)
	page := reads(t, m, mine(application.MyBlend, testkit.Curry, "")).Leaf()
	m.Put(page.Pens()[0].Slot, ledger.Stroke(5, 5))
	leafkit.Of(page).Ways["Make a trial"].Do()
	if e := kept(t, m, latest+1); len(e.Words[diary.Name].Strokes) == 0 {
		t.Errorf("begun as %+v", e)
	}
	jar := reads(t, m, mine(application.MyJar, testkit.LemonSalt, "")).Leaf()
	m.Put(jar.Pens()[1].Slot, ledger.Stroke(5, 5))
	leafkit.Of(jar).Ways["empty"].Do()
	if e := kept(t, m, testkit.LemonSalt); e.Words["notice"].Empty() || e.Facts["left"] != "empty" {
		t.Errorf("kept is %+v", e)
	}
	if m.Unwrites(func(string) error { return nil }); m.Keep() {
		t.Error("nothing was there to keep, yet it says something")
	}
}

// FR-100: a blend of more parts than its page has room for says how many more there are and has them all on another; so
// does one with three trials and one with four.
func TestALongBlend(t *testing.T) {
	t.Parallel()
	of := ofParts(1, "Long")
	for i := range 22 {
		of.Lines = append(of.Lines, part("Part "+strconv.Itoa(i+1), "10"))
	}
	of.Lines[21].Grams = ""
	all := []record.Entry{of}
	for no := 2; no < 6; no++ {
		tried := entry(no, application.MyTrial, "Long").Linked(diary.OfRecipe, 1)
		tried.Lines = of.Lines
		all = append(all, tried)
	}
	all[2].Lines = nil
	m := testkit.Wrote(all...)
	r := reads(t, m, mine(application.MyBlend, 1, "")).Sees("210 g, 1 not weighed", "14 more parts", "over 210 g", "nothing weighed").Tap("All trials")
	on(r, mine(application.MyBlend, 1, "")).Sees("14 more parts")
	on(r, mine(diary.LinesView, 1, "")).Sees("22 parts", "Part 9")
	r.At.From = r.Leaf().Listing.Tall
	r.Sees("Part 22", "no weight yet").Misses("Part 9")
}

// FR-100: a blend held here is copied with its weights and forms; the one here stays as it is.
func TestABlendIsCopied(t *testing.T) {
	t.Parallel()
	m := testkit.Wrote()
	r := reads(t, m, mine("", 0, "")).Tap("A copy of a blend held here").Sees("A tap makes a copy that is yours", "parts, weighed")
	for !r.Offers("Mrs Beeton's curry powder") {
		r.At.From += r.Leaf().Listing.Wide
	}
	r.Tap("Mrs Beeton's curry powder").Sees("Copied from Mrs Beeton's curry powder")
	e := m.Store.All[0]
	from := m.Almanac.Recipes.One(e.Facts[diary.FromHeld])
	if from == nil || len(from.Amounts) != len(e.Lines) || e.Words[diary.Name].Typed != from.Name {
		t.Fatalf("%+v is no copy", e)
	}
	forms := 0
	for _, i := range e.Lines {
		if _, known := record.Known(i.Grams); !known {
			t.Errorf("%q has no weight", i.Name)
		}
		if i.Form == "ground" {
			forms++
		}
	}
	if forms == 0 {
		t.Error("no part of it is ground")
	}
}

// FR-021: what an entry of another sort or none at all would lead to is no page.
func TestNoSuchPageOfMine(t *testing.T) {
	t.Parallel()
	m := testkit.Wrote(testkit.AYear()...)
	nowhere(t, m, mine(application.MyBlend, 99, ""), mine(application.MyBlend, testkit.Cumin, ""), mine("none", testkit.Cumin, ""), mine("marks", testkit.Cumin, ""),
		mine("which", testkit.Cumin, "0"), mine("which", testkit.Curry, "x"), mine("which", testkit.Curry, "9"), mine(diary.LineView, testkit.Curry, "x"), mine(diary.LineView, testkit.Curry, "9"),
		mine(diary.LineView, testkit.Cumin, "0"), mine(diary.CostView, testkit.Cumin, ""), mine("year", 0, "x"), mine("year", 0, "1999"))
	for _, at := range []leaves.Place{{View: "side", ID: application.MyJar, With: "11"}, {View: "side", ID: application.MyBlend}, {View: diary.PickView, ID: application.MyJar}} {
		nowhere(t, m, leaves.Link{Subject: application.Mine, Place: at})
	}
	empty := testkit.Wrote(entry(1, application.MyBlend, ""))
	nowhere(t, empty, mine(diary.CostView, 1, ""))
}

// FR-108: what could not be read or saved is said on the page the section opens on.
func TestWhatCouldNotBeRead(t *testing.T) {
	t.Parallel()
	lost := testkit.Opened(&ledger.Store{ReadErr: ledger.ErrFull, Err: ledger.ErrFull})
	r := reads(t, lost, mine("", 0, "")).Tap("A jar on my shelf", "a little")
	if of := r.Leaf(); !strings.Contains(leafkit.Of(of).Says(), "saved") {
		t.Errorf("nothing says that it was not saved: %.300s", leafkit.Of(of).Says())
	}
	r.Tap("Go back to it")
	on(r, mine("", 0, "")).Sees(diary.NotRead, "Nothing sown, planted or picked is written down yet.", "There is none yet.")
}
