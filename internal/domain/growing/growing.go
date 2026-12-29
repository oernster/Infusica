// Package growing is what two old books say of growing herbs: how deep and how far apart, how tall, how long they live.
// Whatever a book does not say is empty.
package growing

import (
	"slices"

	"remarkablepro-common/domain/cited"
)

// Bed is a plant as one book has it. What the book prints stands beside the same in centimetres, from and to.
type Bed struct {
	ID, Name, Book, Life, Start, SeedsPerFoot, Depth, Rows, Apart, Height string
	DepthCM, RowsCM, ApartCM                                              []float64
	Words                                                                 []cited.Words
}

// Ounce is how many seeds an ounce holds.
type Ounce struct {
	ID, Name string
	Seeds    int
}

// Garden is what the books say of all.
type Garden struct {
	Beds  []Bed
	Seeds []Ounce
}

// Plants are the plants by their IDs, each once, in the order of the books.
func (g Garden) Plants() (out []string) {
	for _, b := range g.Beds {
		if !slices.Contains(out, b.ID) {
			out = append(out, b.ID)
		}
	}
	return out
}

// Of are the beds of one plant, one for each book that has it.
func (g Garden) Of(id string) (out []Bed) {
	for _, b := range g.Beds {
		if b.ID == id {
			out = append(out, b)
		}
	}
	return out
}
