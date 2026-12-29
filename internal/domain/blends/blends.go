// Package blends is what goes into each blend, as the sentences of its article name it.
package blends

import (
	"cmp"
	"slices"
)

// Blend is what a blend holds: Holds are entries, Unsure those of which the source does not say which kind is meant,
// Others are foods that are no herb and no spice.
type Blend struct {
	ID                    string
	Holds, Unsure, Others []string
}

// Has says that an entry goes in.
func (b Blend) Has(entry string) bool { return slices.Contains(b.Holds, entry) }

// With are the blends, of some, that all the entries go into.
func With(of []Blend, entries ...string) (out []Blend) {
	for _, b := range of {
		if !slices.ContainsFunc(entries, func(e string) bool { return !b.Has(e) }) {
			out = append(out, b)
		}
	}
	return out
}

// shared is how many entries two blends have in common.
func shared(a, b Blend) (n int) {
	for _, e := range a.Holds {
		if b.Has(e) {
			n++
		}
	}
	return n
}

// Like are the blends that have at least least entries in common with one, those with the most first.
func Like(of []Blend, one Blend, least int) (out []Blend) {
	for _, b := range of {
		if b.ID != one.ID && shared(one, b) >= least {
			out = append(out, b)
		}
	}
	slices.SortStableFunc(out, func(a, b Blend) int { return cmp.Compare(shared(one, b), shared(one, a)) })
	return out
}

// Use is an entry with how many blends it goes into.
type Use struct {
	Entry string
	In    int
}

// Uses are the entries by how many blends they go into, the most first; those in as many stand in the order they are met.
func Uses(of []Blend) (out []Use) {
	at := map[string]int{}
	for _, b := range of {
		for _, e := range b.Holds {
			i, has := at[e]
			if !has {
				i = len(out)
				at[e] = i
				out = append(out, Use{Entry: e})
			}
			out[i].In++
		}
	}
	slices.SortStableFunc(out, func(a, b Use) int { return cmp.Compare(b.In, a.In) })
	return out
}
