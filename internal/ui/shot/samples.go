package shot

import (
	"slices"
	"strings"
	"time"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/record"
	"remarkablepro-common/ui/scrawl"

	"infusica/internal/application"
)

// Today is the day the pictures of My herbs and spices are drawn as on.
var Today = dates.Date{Year: 2026, Month: time.December, Day: 28}

// The numbers of the entries of Sample that a drawing is of.
const (
	Curry     = 1
	Beeton    = 2
	Roast     = 3
	Tea       = 4
	First     = 5
	Second    = 6
	Cumin     = 11
	LemonSalt = 21
	Basil     = 33
	Tasted    = 50
	NewSeed   = 51
)

func typed(words string) ink.Words { return ink.Words{Typed: words} }

func on(no int, sort string, month time.Month, day int, facts ...string) record.Entry {
	e := record.Entry{No: no, Sort: sort, Day: dates.Date{Year: 2026, Month: month, Day: day}}
	for i := 0; i < len(facts); i += 2 {
		e = e.With(facts[i], facts[i+1])
	}
	return e
}

// byHand are one or two lines of a pen on the lines of a box.
func byHand(lines ...string) ink.Words {
	const left, width, size, step = 34, 5, 3.4, 124.
	first := 92. // where the first line stands
	var out []ink.Stroke
	for i, words := range lines {
		of, _ := scrawl.Lines(words)
		for _, line := range of {
			at := make([]ink.Point, len(line))
			for k, p := range line {
				at[k] = ink.Point{X: left + p[0]*size, Y: first + float64(i)*step + p[1]*size, W: width}
			}
			out = append(out, ink.Drawn(ink.Ballpoint, ink.Black, at))
		}
	}
	return ink.Words{Strokes: ink.Settled(out)}
}

// told has words written by hand in some boxes; a stroke between two words begins another line.
func told(e record.Entry, slots ...string) record.Entry {
	for i := 0; i < len(slots); i += 2 {
		e = e.Writing(slots[i], byHand(strings.Split(slots[i+1], "/")...))
	}
	return e
}

func marked(e record.Entry, words ...string) record.Entry {
	for _, w := range words {
		e = e.Marked(w)
	}
	return e
}

// holding has some parts in an entry, each written as its name, its grams, its form and its price a kilogram.
func holding(e record.Entry, parts ...[4]string) record.Entry {
	for i, p := range parts {
		e = e.Holding(i, record.Ingredient{Name: p[0], Grams: p[1], Form: p[2], Price: p[3]})
	}
	return e
}

// curry is a blend as it is today; before is the same as it was at its first trial.
var (
	curry = [][4]string{
		{"Coriander seed", "40", "whole", "9"}, {"Cumin", "20", "whole", "14"}, {"Turmeric", "15", "ground", "11"}, {"Black pepper", "8", "whole", "28"},
		{"Fenugreek seed", "5", "whole", "8"}, {"Chilli", "4", "ground", "22"}, {"Clove", "2", "whole", ""},
	}
	before = [][4]string{
		{"Coriander seed", "40", "whole", "9"}, {"Cumin", "30", "whole", "14"}, {"Turmeric", "15", "ground", "11"}, {"Black pepper", "8", "whole", "28"}, {"Chilli", "4", "ground", "22"}, {"Mustard", "6", "whole", "7"},
	}
	beeton = [][4]string{
		{"Coriander seed", "113.4", "", ""}, {"Turmeric", "113.4", "", ""}, {"Cinnamon-seed", "56.7", "", ""}, {"Cayenne", "14.2", "", ""}, {"Mustard", "28.3", "", ""}, {"Ginger", "28.3", "ground", ""},
		{"Allspice", "14.2", "", ""}, {"Fenugreek seed", "56.7", "", ""},
	}
)

// Sample is what somebody wrote down in a year.
func Sample() []record.Entry {
	const jan, feb, mar, apr, may, jun = time.January, time.February, time.March, time.April, time.May, time.June
	const jul, aug, sep, oct, nov, dec = time.July, time.August, time.September, time.October, time.November, time.December
	named := func(e record.Entry, name string) record.Entry { return e.Writing(diary.Name, typed(name)) }
	jar := func(no int, month time.Month, day int, what, form, left, from string) record.Entry {
		return on(no, application.MyJar, month, day, "what", what, "form", form, "left", left, "bought", from, "opened", "yes")
	}
	garden := func(no int, month time.Month, day int, plant, work string) record.Entry {
		return on(no, application.MyGarden, month, day, "plant", plant, "work", work)
	}
	out := []record.Entry{
		holding(named(told(on(Curry, application.MyBlend, nov, 14), diary.How, "toast the seeds, then grind"), "My curry powder"), curry...),
		holding(named(on(Beeton, application.MyBlend, nov, 28, diary.FromHeld, "beeton-curry-powder"), "Mrs Beeton's curry powder"), beeton...),
		holding(told(on(Roast, application.MyBlend, oct, 4), diary.Name, "roast herbs"), [4]string{"Thyme", "10", "cut", ""}, [4]string{"Rosemary", "8", "cut", ""}, [4]string{"Sage", "5", "crushed", ""}, [4]string{"Bay leaf", "2", "crushed", ""}),
		holding(named(on(Tea, application.MyBlend, sep, 12), "Spice for tea"), [4]string{"Ceylon cinnamon", "8", "whole", ""}, [4]string{"Green cardamom", "6", "whole", ""}, [4]string{"Ginger", "5", "cut", ""}, [4]string{"Clove", "2", "whole", ""}),
		holding(named(told(on(First, application.MyTrial, nov, 14, "grind", "medium", "toasted", "some of it"), "outcome", "flat, too much cumin", "next", "less cumin, a clove"), "My curry powder").Linked("recipe", Curry).Rated(3), before...),
		holding(named(told(on(Second, application.MyTrial, dec, 12, "grind", "fine", "toasted", "all of it"), "outcome", "warm, much better"), "My curry powder").Linked("recipe", Curry).Rated(5), curry...),
		jar(10, oct, 3, "Black pepper", "whole", "half", "a market"),
		told(jar(Cumin, dec, 3, "Cumin", "whole", "three quarters", "a market stall"), diary.Name, "cumin", "notice", "strong as soon as/the lid is off"),
		jar(12, nov, 7, "Coriander seed", "whole", "full", "a grocer"),
		jar(13, jan, 17, "Clove", "whole", "a little", ""),
		jar(14, aug, 22, "Allspice", "whole", "", ""),
		jar(15, sep, 5, "Ginger", "ground", "a quarter", ""),
		jar(16, feb, 14, "Nutmeg", "whole", "half", "a gift"),
		jar(17, sep, 26, "Thyme", "cut", "full", "my garden"),
		jar(18, jun, 6, "Oregano", "cut", "empty", "a grocer"),
		jar(19, jul, 11, "Bay leaf", "whole", "three quarters", "my garden"),
		jar(20, aug, 1, "Ceylon cinnamon", "whole", "a quarter", "a grocer"),
		told(on(LemonSalt, application.MyJar, dec, 19, "what", "Lemon salt", "form", "ground", "left", "half"), diary.Name, "lemon salt"),
		garden(30, apr, 3, "Basil", "sown"), garden(31, may, 24, "Basil", "planted"), garden(32, jul, 2, "Basil", "picked"),
		told(garden(Basil, jul, 18, "Basil", "picked").With("much", "two handfuls"), "saw", "three plants, all bushy,/no flowers yet"), garden(34, aug, 9, "Basil", "picked"), told(garden(35, sep, 1, "Basil", "picked"), "saw", "the last of it"),
		garden(36, mar, 28, "Parsley", "sown"), garden(37, jun, 15, "Parsley", "picked"), told(garden(38, oct, 3, "Parsley", "picked"), "saw", "still green"),
		garden(39, may, 9, "Thyme", "planted"), garden(40, jul, 14, "Thyme", "picked"), told(garden(41, sep, 22, "Thyme", "picked"), "saw", "a bunch to dry"),
		garden(42, apr, 18, "Chives", "picked"), garden(43, may, 10, "Chives", "picked"), garden(44, jul, 20, "Chives", "picked"),
		garden(45, may, 2, "Dill leaf", "sown"), garden(46, jul, 5, "Dill leaf", "picked"), garden(47, jun, 20, "Coriander leaf", "sown"), garden(48, aug, 3, "Coriander leaf", "picked"),
		marked(named(told(on(Tasted, application.MyTasting, dec, 13, "as", "in warm oil"), "smell", "warm, lemony", "taste", "round, a little bitter", "after", "the chilli stays"), "My curry powder"), "lemony", "nutty", "toasted", "mossy", "bitter", "hot").Linked("of", Second).Rated(5),
		marked(told(on(NewSeed, application.MyTasting, dec, 3, "as", "dry"), diary.Name, "new cumin", "smell", "dusty, sweet", "taste", "strong"), "dusty", "hay", "bitter").Linked("of", Cumin).Rated(4),
		marked(told(named(on(52, application.MyTasting, sep, 27, "as", "in water"), "Thyme, just dried"), "taste", "clean, a little sharp"), "pine", "grassy").Rated(3),
	}
	slices.SortStableFunc(out, func(a, b record.Entry) int { return b.Day.Compare(a.Day) })
	return out
}
