// Package plants is what is known of the plant behind each herb and each spice: its two names, its family, the lands
// it is wild in and those it was brought to, with what other languages call it.
package plants

import (
	"cmp"
	"slices"

	"remarkablepro-common/domain/cited"
)

// Called is a word for something in another language.
type Called struct{ Language, Word string }

// Plant is the plant of an entry. Asked is the Latin name the entry goes by, Accepted the one Kew accepts today. Home
// and Brought are the countries, by their codes, of which Kew names any part as a native or a later home; HomeAreas and
// BroughtAreas are how many areas Kew names, Apart how many of them lie on no country of the map. Place are sentences of
// where it is from. Short says that the entry has only a short page.
type Plant struct {
	ID, Part, Asked, Accepted, Family, Range, Life string
	Home, Brought                                  []string
	HomeAreas, BroughtAreas, Apart                 int
	Place                                          []cited.Words
	Short                                          bool
	Called                                         []Called
}

// Renamed says that Kew accepts another name today than the one the entry goes by.
func (p Plant) Renamed() bool { return p.Accepted != "" && p.Asked != p.Accepted }

// Homeless says that it is a plant with no wild home: people made it.
func (p Plant) Homeless() bool { return p.Asked != "" && p.HomeAreas == 0 }

// Mapped says that there is a country to show.
func (p Plant) Mapped() bool { return len(p.Home)+len(p.Brought) > 0 }

// List is the plants of all entries.
type List struct {
	of []Plant
	by map[string]int
}

// New is the list of some plants, in their order.
func New(of []Plant) *List {
	l := &List{of: of, by: map[string]int{}}
	for i, p := range of {
		l.by[p.ID] = i
	}
	return l
}

// All are the plants in their order.
func (l *List) All() []Plant { return l.of }

// One is the plant of an entry; the zero one for none.
func (l *List) One(id string) Plant {
	i, has := l.by[id]
	if !has {
		return Plant{}
	}
	return l.of[i]
}

// Family is a family with how many herbs and how many spices are of it.
type Family struct {
	Name          string
	Herbs, Spices int
}

// Families are the families, that with the most entries first; herb says which entries are herbs.
func (l *List) Families(herb func(id string) bool) (out []Family) {
	at := map[string]int{}
	for _, p := range l.of {
		if p.Family == "" {
			continue
		}
		i, has := at[p.Family]
		if !has {
			i = len(out)
			at[p.Family] = i
			out = append(out, Family{Name: p.Family})
		}
		if herb(p.ID) {
			out[i].Herbs++
		} else {
			out[i].Spices++
		}
	}
	slices.SortStableFunc(out, func(a, b Family) int {
		return cmp.Or(cmp.Compare(b.Herbs+b.Spices, a.Herbs+a.Spices), cmp.Compare(a.Name, b.Name))
	})
	return out
}

// Twins are the pairs of entries of one plant whose accepted names are the same.
func (l *List) Twins() (out [][2]string) {
	for i, a := range l.of {
		for _, b := range l.of[i+1:] {
			if a.Accepted != "" && a.Accepted == b.Accepted {
				out = append(out, [2]string{a.ID, b.ID})
			}
		}
	}
	return out
}
