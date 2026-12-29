package blends

import (
	"cmp"
	"slices"
)

// Wanting is a blend beside a shelf: Has are the parts that are on it and Lacks those that are not, both in the order
// of the blend with the parts whose kind its source does not tell last.
type Wanting struct {
	Blend
	Has, Lacks []string
}

// Named is how many herbs and spices the source of a blend names.
func (b Blend) Named() int { return len(b.Holds) + len(b.Unsure) }

// Beside are the blends of which the source names at least so many parts, each with what a shelf has of it: has says
// that an entry is on the shelf, some that something of a kind is, such as any cinnamon. Those that lack the least come
// first and of these those with the most parts.
func Beside(of []Blend, least int, has, some func(string) bool) (out []Wanting) {
	for _, b := range of {
		if b.Named() < least {
			continue
		}
		w := Wanting{Blend: b}
		put := func(names []string, there func(string) bool) {
			for _, n := range names {
				if there(n) {
					w.Has = append(w.Has, n)
				} else {
					w.Lacks = append(w.Lacks, n)
				}
			}
		}
		put(b.Holds, has)
		put(b.Unsure, some)
		if len(w.Has) > 0 {
			out = append(out, w)
		}
	}
	slices.SortStableFunc(out, func(a, b Wanting) int {
		return cmp.Or(cmp.Compare(len(a.Lacks), len(b.Lacks)), cmp.Compare(b.Named(), a.Named()))
	})
	return out
}
