// Package own is the arithmetic of what the reader keeps: the shares of a blend of their own, what became of it since a
// trial, what it cost and where in its year a day of the garden is.
package own

import (
	"slices"
	"strings"
	"time"

	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/record"

	"infusica/internal/domain/workings"
)

// Share is a part of a whole in percent; one that is not Known has nothing to be worked out from.
type Share struct {
	Percent float64
	Known   bool
}

// ByWeight are the shares of the parts of a blend by their mass. One with no weight has none and is no part of the whole.
func ByWeight(of []record.Ingredient) []Share {
	out := make([]Share, len(of))
	var known []float64
	for i, one := range of {
		if v, has := record.Known(one.Grams); has {
			out[i].Known = true
			known = append(known, v)
		}
	}
	percent, err := workings.Shares(known)
	if err != nil { // nothing weighs anything
		return make([]Share, len(of))
	}
	for i := range out {
		if out[i].Known {
			out[i].Percent, percent = percent[0], percent[1:]
		}
	}
	return out
}

// Priced are the parts whose cost is known.
func Priced(of []record.Ingredient) []record.Ingredient {
	return slices.DeleteFunc(slices.Clone(of), func(i record.Ingredient) bool {
		_, known := i.Cost()
		return !known
	})
}

// same says that two names are of one part.
func same(a, b string) bool { return strings.EqualFold(a, b) }

// Together are the names of the parts of some blends, each once, in the order they are met.
func Together(of ...[]record.Ingredient) (out []string) {
	for _, parts := range of {
		for _, p := range parts {
			if !slices.ContainsFunc(out, func(n string) bool { return same(n, p.Name) }) {
				out = append(out, p.Name)
			}
		}
	}
	return out
}

// ShareOf is the share of a name in a blend by mass, of all its parts of that name; false for none that is weighed.
func ShareOf(name string, of []record.Ingredient) (out Share) {
	for i, s := range ByWeight(of) {
		if s.Known && same(of[i].Name, name) {
			out.Percent += s.Percent
			out.Known = true
		}
	}
	return out
}

// Holds says that a blend has a part of that name, weighed or not.
func Holds(name string, of []record.Ingredient) bool {
	return slices.ContainsFunc(of, func(i record.Ingredient) bool { return same(i.Name, name) })
}

// weighs is what all the parts of a name weigh together; false where one of them has no weight.
func weighs(name string, of []record.Ingredient) (sum float64, known bool) {
	known = true
	for _, i := range of {
		if same(i.Name, name) {
			g, has := record.Known(i.Grams)
			sum, known = sum+g, known && has
		}
	}
	return sum, known
}

// Changes are what became of a blend since a day: the parts that came in, those taken out, those that weigh something
// else and those that go in in another form.
type Changes struct {
	In, Out []string
	Weighed []Change
	Formed  []Formed
}

// Formed is a part with the forms it went in then and goes in now; empty where nobody wrote them down.
type Formed struct{ Name, Then, Now string }

// form is in what forms the parts of a name go into a blend, each once.
func form(name string, of []record.Ingredient) string {
	var out []string
	for _, i := range of {
		if same(i.Name, name) && i.Form != "" && !slices.Contains(out, i.Form) {
			out = append(out, i.Form)
		}
	}
	return strings.Join(out, " and ")
}

// Change is a part with what it weighed then and weighs now; one that had or has no weight is not Known there.
type Change struct {
	Name                string
	Then, Now           float64
	ThenKnown, NowKnown bool
}

// None says that nothing became of it.
func (c Changes) None() bool { return len(c.In)+len(c.Out)+len(c.Weighed)+len(c.Formed) == 0 }

// Since is what changed from the parts of then to those of now.
func Since(then, now []record.Ingredient) (out Changes) {
	for _, name := range Together(then, now) {
		switch was, is := Holds(name, then), Holds(name, now); {
		case !was:
			out.In = append(out.In, name)
		case !is:
			out.Out = append(out.Out, name)
		default:
			c := Change{Name: name}
			c.Then, c.ThenKnown = weighs(name, then)
			c.Now, c.NowKnown = weighs(name, now)
			if c.ThenKnown != c.NowKnown || c.ThenKnown && c.Then != c.Now {
				out.Weighed = append(out.Weighed, c)
			}
			if f := (Formed{Name: name, Then: form(name, then), Now: form(name, now)}); f.Then != f.Now {
				out.Formed = append(out.Formed, f)
			}
		}
	}
	return out
}

// Through is how far through its year a day is, in months: the first of January is 0 and noon of a year's last day is
// near 12. Each month is as long as another, as a page draws them.
func Through(d dates.Date) float64 {
	last := time.Date(d.Year, d.Month+1, 0, 0, 0, 0, 0, time.UTC).Day()
	return float64(d.Month-time.January) + float64(d.Day-1)/float64(last)
}
