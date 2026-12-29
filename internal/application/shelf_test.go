package application_test

import (
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/record"
	"remarkablepro-common/domain/told"
	"remarkablepro-common/testkit/leafkit"
	"remarkablepro-common/testkit/leafkit/ledger"

	"infusica/internal/application"
	"infusica/internal/domain/blends"
	"infusica/testkit"
)

// jar is a jar of something.
func jar(no int, what, left string) record.Entry {
	return entry(no, application.MyJar, "", "what", what, "left", left)
}

// FR-101: a jar says what is in it, in what form and how much is left; a tap on what is chosen takes it back.
func TestAJarIsPutOnTheShelf(t *testing.T) {
	t.Parallel()
	m := testkit.Wrote()
	on(reads(t, m, mine("shelf", 0, "")).Sees("The shelf is empty"), mine("pantry", 0, "")).Sees("Nothing to go by yet").Tap("New jar", "What is in it", "Bay leaf")
	r := reads(t, m, mine(application.MyJar, 1, "")).Sees("Bay leaf", "About bay leaf", "says of no jar that it is still good").Misses("Opened on", "It goes into")
	r.Tap("Whole or ground", "cut", "Done", "Opened", "yes", "Done").Sees("Opened on").Tap("a quarter")
	if e := m.Store.All[0]; e.Facts["left"] != "a quarter" || e.Facts["form"] != "cut" || e.Facts["opened"] != "yes" {
		t.Errorf("kept is %+v", e)
	}
	on(r, mine("shelf", 0, "")).Sees("1 jar, by name", "a quarter left").Misses("Sort by")
	on(r, mine(application.MyJar, 1, "")).Tap("a quarter")
	if left := m.Store.All[0].Facts["left"]; left != "" {
		t.Errorf("the level taken back is %q", left)
	}
	on(r, mine("shelf", 0, "")).Sees("level not written")
	on(r, mine("", 0, "")).Sees("1 jar", "not written")
	m.Store.All[0].Facts["what"] = ""
	on(reads(t, testkit.Wrote(m.Store.All...), mine("", 0, "")), mine("shelf", 0, "")).Sees("name yet")
	pen := entry(1, application.MyJar, "").Writing(diary.Name, ledger.Stroke(5, 5))
	reads(t, testkit.Wrote(pen), mine("", 0, "")).Misses(diary.NoName, "the jar of")
	reads(t, testkit.Wrote(pen.With("what", "Clove")), mine("", 0, "")).Sees("Clove")
}

// FR-101: the shelf stands by name or by what is left, the emptiest first; a jar nobody wrote the level of is last.
func TestTheShelfIsSorted(t *testing.T) {
	t.Parallel()
	m := testkit.Wrote(jar(1, "Thyme", "full"), jar(2, "Clove", ""), jar(3, "Sage", "empty"), jar(4, "basil", "half"))
	r := reads(t, m, mine("shelf", 0, ""))
	if got := opens(r, application.MyJar); !slices.Equal(got, []string{"4", "2", "3", "1"}) {
		t.Errorf("by name they are %v", got)
	}
	if got := opens(r.Tap("Sort by what is left"), application.MyJar); !slices.Equal(got, []string{"3", "4", "1", "2"}) {
		t.Errorf("by what is left they are %v", got)
	}
	r.Sees("the emptiest first").Tap("Sort by name").Sees("by name")
}

// FR-101: a jar counts as the herb or spice it is called after, an empty one for nothing; what counts for none is named.
func TestWhatTheShelfCanMake(t *testing.T) {
	t.Parallel()
	blend := func(m *testkit.Mine, id string) string {
		for _, p := range leafkit.Of(reads(t, m, mine("pantry", 0, "")).Leaf()).Acts {
			if p.Link.Subject == application.Blends && p.Link.ID == id {
				return id
			}
		}
		return ""
	}
	of := testkit.Held().Blends[slices.IndexFunc(testkit.Held().Blends, func(b blends.Blend) bool { return len(b.Holds) > 2 && len(b.Unsure)+len(b.Others) == 0 })]
	var all []record.Entry
	for i, id := range of.Holds {
		if one := testkit.Held().Almanac.One(told.Ref("spice/" + id)); one != nil {
			all = append(all, jar(i+1, strings.ToUpper(one.Name), "half"))
		}
	}
	m := testkit.Wrote(append(all, jar(90, "Lemon salt", "half"), jar(91, "", "half"), jar(92, "", "full"))...)
	reads(t, m, mine("pantry", 0, "")).Sees("Not counted, having no page here: lemon salt.", "2 jars do not say what is in them", "every part on your shelf", "on your shelf", "missing")
	if blend(m, of.ID) == "" {
		t.Errorf("%s is not among them", of.ID)
	}
	for i := range all {
		all[i] = all[i].With("left", "empty")
	}
	reads(t, testkit.Wrote(all...), mine("pantry", 0, "")).Sees("Nothing to go by yet")
	fewest := len(testkit.Held().Blends)
	for _, id := range slices.Concat(ids("herb"), ids("spice")) {
		for _, sort := range []string{"herb/", "spice/"} {
			if one := testkit.Held().Almanac.One(told.Ref(sort + id)); one != nil {
				fewest = min(fewest, max(1, reads(t, testkit.Wrote(jar(1, one.Name, "full")), mine("pantry", 0, "")).Leaf().Listing.Rows))
			}
		}
	}
	if fewest != 1 {
		t.Errorf("the rarest goes into %d blends", fewest)
	}
	reads(t, testkit.Wrote(jar(1, "Clove", "full"), jar(2, "", "full")), mine("pantry", 0, "")).Sees("Every blend lacks something yet", "1 jar does not say what is in it")
}

// FR-101, FR-100: a part of a blend says what of it is on the shelf; a jar says which blend it goes into.
func TestPartsAndJarsKnowOfEachOther(t *testing.T) {
	t.Parallel()
	m := testkit.Wrote(testkit.AYear()...)
	r := reads(t, m, mine(diary.LineView, testkit.Curry, "1")).Sees("On your shelf: whole, three quarters left.").Tap("The jar").Sees("It goes into My curry powder")
	r.Tap("It goes into My curry powder").Sees("My blend")
	m = testkit.Wrote(ofParts(1, strings.Repeat("Longwinded ", 9), part("Clove", "")), jar(2, "Clove", ""))
	reads(t, m, mine(diary.LineView, 1, "0")).Sees("On your shelf: how much is not written down.")
	reads(t, m, mine(application.MyJar, 2, "")).Sees("It goes into Longwinded Longwinded", "…")
	if name := m.Store.All[0].Words[diary.Name].Typed; name != strings.Repeat("Longwinded ", 9) {
		t.Errorf("the name is kept as %q", name)
	}
	m = testkit.Wrote(ofParts(1, strings.Repeat("W", 50), part("Clove", "")), jar(2, "Clove", ""))
	reads(t, m, mine(application.MyJar, 2, "")).Sees("It goes into " + strings.Repeat("W", 28) + "…")
}

// FR-102: a day of the garden stands in its year with all that was done with the plant; no year is made up.
func TestADayInTheGarden(t *testing.T) {
	t.Parallel()
	m := testkit.Wrote()
	r := reads(t, m, mine("year", 0, "")).Sees("Nothing written down yet", "Infusica reminds you of nothing.").Tap("New entry").Misses("All of")
	r.Tap("Plant", "Basil", "Done").Sees("Your basil in 2026", "How the old books grow it", "not written").Tap("sown").Misses("not written, ")
	on(r, mine("year", 0, "")).Sees("What you did in 2026", "1 plant", "sown, 28 Dec").Misses("not written")
	on(r, mine(application.MyGarden, 1, "")).Tap("The year").Sees("What you did in 2026")
	early := entry(2, application.MyGarden, "", "plant", "basil", "work", "picked")
	early.Day = dates.Date{Year: 2024, Month: time.May, Day: 4}
	m = testkit.Wrote(m.Store.All[0], early, entry(3, application.MyGarden, ""), entry(4, application.MyGarden, "", "plant", "Woad", "work", "sown"), entry(5, application.MyGarden, "", "plant", "Clove"))
	r = reads(t, m, mine("year", 0, "")).Sees("4 plants", "Plant not written down", "today").Tap("2024").Sees("What you did in 2024", "1 plant").Misses("2025")
	r.Tap("2026").Sees("What you did in 2026")
	on(r, mine(application.MyGarden, 4, "")).Sees("All of 2026").Misses("How the old books")
	on(r, mine(application.MyGarden, 5, "")).Sees("Your clove in 2026").Misses("How the old books")
	on(r, mine("", 0, "")).Sees("My garden in 2026", "4 plants")
}

// FR-103: a tasting is begun on a jar or a trial and knows which; its words are taken and given back one by one.
func TestATasting(t *testing.T) {
	t.Parallel()
	m := testkit.Wrote(testkit.AYear()...)
	r := reads(t, m, mine(application.MyJar, testkit.Cumin, "")).Tap("Taste it").Sees("A tasting", "No word is chosen yet.", "The jar it was")
	if e := kept(t, m, latest+1); len(e.Words[diary.Name].Strokes) == 0 || e.Refs["of"] != testkit.Cumin {
		t.Errorf("begun as %+v", e)
	}
	r.Tap("Choose words").Sees("Infusica's own list, no standard.", "numbing").Misses("Clear them all").Tap("lemony", "hot", "hot", "bitter", "Done").Sees("Lemony and bitter.", "1 of 3")
	r.Tap("Choose words", "Clear them all").Misses("of 3").Tap("Done", "The jar it was").Sees("A jar of mine")
	on(r, mine(application.MyTrial, testkit.First, "")).Tap("Taste it").Sees("The trial it was", "My curry powder")
	r = reads(t, testkit.Wrote(jar(1, "Clove", "full")), mine(application.MyJar, 1, "")).Tap("Taste it").Sees("Clove")
	if r.Offers("Side by side") {
		t.Error("one tasting is offered to be set beside others")
	}
	on(r, mine("tastings", 0, "")).Sees("the latest first").Misses("Sort by")
	reads(t, testkit.Wrote(), mine("tastings", 0, "")).Sees("No tasting yet")
}

// FR-103: the tastings stand by their days or by their rating.
func TestTheTastingsAreSorted(t *testing.T) {
	t.Parallel()
	m := testkit.Wrote(testkit.AYear()...)
	r := reads(t, m, mine("tastings", 0, ""))
	if got := opens(r, application.MyTasting); !slices.Equal(got, []string{"50", "51", "52"}) {
		t.Errorf("by day they are %v", got)
	}
	r.Tap("New tasting").Rates(4)
	on(r, mine("tastings", 0, "")).Tap("Sort by rating").Sees("the best first").Tap("Sort by day").Sees("the latest first")
}

// FR-103: blends stand side by side by the shares of their parts, tastings in the reader's words; what one lacks says so.
func TestSideBySide(t *testing.T) {
	t.Parallel()
	side := func(sort, numbers string) leaves.Link {
		return leaves.Link{Subject: application.Mine, Place: leaves.Place{View: "side", ID: sort, With: numbers}}
	}
	m := testkit.Wrote(append(testkit.AYear(), ofParts(60, "Bare", part("Clove", "")), ofParts(61, "Empty"), ofParts(62, "Half", part("Clove", ""), part("clove", "2"), part("Sage", "2"), part("Thyme", "")))...)
	r := reads(t, m, side(application.MyBlend, "1,2")).Sees("Each bar is the whole of a blend", "42.6%", "not in it", "First", "Second").Misses("has no bar")
	r.Tap("Choose others").Sees("2 chosen").Tap("Tastings").Sees("0 chosen").Tap("Blends").Sees("0 chosen")
	on(r, side(application.MyBlend, "1,60")).Sees("1 blend has no part that is weighed")
	on(r, side(application.MyBlend, "1,60,61")).Sees("2 blends have no part that is weighed")
	on(r, side(application.MyBlend, "60,61")).Sees("Nothing weighed yet")
	on(r, side(application.MyBlend, "1,62")).Sees("50.0%", "no weight")
	on(r, side(application.MyTasting, "50,51,52")).Sees("An empty place is never taken for a no.", "lemony", "Earthy", "in warm oil").Misses("Flowery | not")
}

// FR-104: 40 g at 9.00 a kilogram cost 0.36; without one of the prices the sum says that the blend cost more.
func TestWhatABlendCosts(t *testing.T) {
	t.Parallel()
	m := testkit.Wrote(testkit.AYear()...)
	r := reads(t, m, mine(application.MyBlend, testkit.Curry, "")).Tap("What it costs").Sees("9.00 a kg: 0.36", "What is known of it", "1.16", "The price of clove is not known, so the blend cost more than this.", "Where the money goes")
	r.Tap("2 g Clove").Types("90")
	on(r, mine(diary.CostView, testkit.Curry, "")).Sees("The whole blend", "1.34", "100 g of it", "1.42").Tap("Clear the prices").Sees("No price is known yet")
	on(r, mine(diary.CostView, testkit.First, "")).Sees("The whole trial")
	odd := ofParts(1, "", record.Ingredient{Name: "Écorce", Price: "2"}, record.Ingredient{Grams: "5"}, record.Ingredient{Name: "Sage", Grams: "10", Price: "0"}, record.Ingredient{Name: "Mint", Grams: "5", Price: "3"})
	reads(t, testkit.Wrote(odd), mine(diary.CostView, 1, "")).Sees("The price of no name yet is not known", "The weight of écorce is not known", "weight not known", "price not known")
	one := ofParts(1, "", odd.Lines[3])
	reads(t, testkit.Wrote(one), mine(diary.CostView, 1, "")).Sees("The whole blend").Misses("Where the money goes")
	pen := ofParts(1, "", odd.Lines[3], record.Ingredient{Name: "Clove", Grams: "5", Price: "30"}).Writing(diary.Name, ledger.Stroke(5, 5))
	reads(t, testkit.Wrote(pen), mine(diary.CostView, 1, "")).Sees("Where the money goes")
	many := ofParts(1, "Many")
	for i := range 13 {
		many.Lines = append(many.Lines, record.Ingredient{Name: "Part " + strconv.Itoa(i+1), Grams: "5", Price: "3"})
	}
	reads(t, testkit.Wrote(many), mine(diary.CostView, 1, "")).Sees("Part 1").Misses("Part 13 ")
}

// FR-100: a part whose name is long, in capitals or accented is told of whole where it stands alone and short in a sentence.
func TestNamesInASentence(t *testing.T) {
	t.Parallel()
	now := ofParts(1, "It", part("MSG", "5"), part("Éclat", "5"), part(strings.Repeat("Longwinded ", 6), "5"), part("A", "5"), part("Bb", "5"))
	then := entry(2, application.MyTrial, "It").Linked(diary.OfRecipe, 1)
	then.Lines = []record.Ingredient{part("Salt", "")}
	m := testkit.Wrote(now, then)
	reads(t, m, mine(application.MyTrial, 2, "")).Sees("New since: MSG, éclat, longwinded Longwinded… and 2 more.")
	then.Lines = []record.Ingredient{part("MSG", ""), part("Éclat", "5"), part("A", "5"), part("Bb", "5")}
	reads(t, testkit.Wrote(now, then), mine(application.MyTrial, 2, "")).Sees("New since: longwinded Longwinded…", "MSG was no weight and is 5 g now.")
}

// FR-105, FR-106: a copy has every entry, its handwriting and its links with it and a table for each sort; brought in
// again it adds nothing. One that is not whole is refused with the place of its fault.
func TestACopyOutAndIn(t *testing.T) {
	t.Parallel()
	year := testkit.AYear()
	m := testkit.Wrote(year...)
	r := reads(t, m, mine("", 0, "")).Tap("A copy of it all").Sees("blends.csv", "trials.csv", "jars.csv", "garden.csv", "tastings.csv", "Notes").Tap("Write a copy")
	for _, table := range m.Copies.Tables {
		if len(table.Rows) == 0 {
			t.Errorf("%s is empty", table.File)
		}
	}
	r.Tap("Bring a copy in").Sees("Nothing in it is new")
	other := testkit.Wrote()
	other.Copies.Kept = m.Copies.Kept
	reads(t, other, mine("", 0, "")).Tap("Bring a copy in", "Add the new ones")
	if len(other.Store.All) != len(year) {
		t.Fatalf("%d of %d entries came in", len(other.Store.All), len(year))
	}
	for i, e := range other.Store.All {
		if was := year[i]; e.Sort != was.Sort || !slices.Equal(e.Lines, was.Lines) || len(e.Words[diary.Name].Strokes) != len(was.Words[diary.Name].Strokes) {
			t.Errorf("entry %d came in as %+v", was.No, e)
		}
		if of := e.Refs[diary.OfRecipe]; of != 0 && kept(t, other, of).Sort != application.MyBlend {
			t.Errorf("the trial %d has lost its blend", e.No)
		}
	}
	m.Copies.Bad = &diary.Broken{File: diary.EntriesFile, Where: "line 187", Wanted: "the rest of an entry"}
	reads(t, m, mine("", 0, "")).Tap("A copy of it all", "Bring a copy in").Sees("This copy is not whole", "line 187", "Nothing was added")
}

// FR-107: deleting asks first and names what goes; No leaves all as it was.
func TestDeletingAJar(t *testing.T) {
	t.Parallel()
	m := testkit.Wrote(jar(1, "Clove", "full"), jar(2, "Sage", "half"))
	r := reads(t, m, mine(application.MyJar, 2, "")).Tap("Delete").Sees("cannot be brought back").Tap("No, keep it").Sees("A jar of mine")
	if len(m.Store.All) != 2 {
		t.Fatalf("No left %d entries", len(m.Store.All))
	}
	r.Tap("Delete", "Yes, delete it").Sees("1 jar, by name")
	if len(m.Store.All) != 1 || m.Store.All[0].Facts["what"] != "Clove" {
		t.Errorf("what is left is %+v", m.Store.All)
	}
}
