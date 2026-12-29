package application

import (
	"fmt"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
)

// Each dot of the ounces is so many seeds and stands so far from the next.
const (
	seedsEach = 1000
	seedStep  = 13.0
)

// scattered are so many dots thrown over a room without two of them on one another, each time the same.
func scattered(many int) leaves.Drawing {
	return func(r leaves.Room) (out []leaves.Mark) {
		across, down := int(r.W/seedStep), int(r.H/seedStep)
		places := make([]int, across*down)
		for i := range places {
			places[i] = i
		}
		throw := thrown()
		for i := range min(many, len(places)) {
			k := i + throw(len(places)-i)
			places[i], places[k] = places[k], places[i]
			off := func() float64 { return float64(throw(5)) - 2 }
			out = append(out, leaves.Disc{X: seedStep*(float64(places[i]%across)+.5) + off(), Y: seedStep*(float64(places[i]/across)+.5) + off(), R: 5, Fill: yellow, Edge: 2.5})
		}
		return out
	}
}

// thrown is a die that falls the same way every time it is taken up: the next number below n.
func thrown() func(n int) int {
	const by, more, keep = 1103515245, 12345, 1 << 31 // the numbers of the C standard's own example
	last := uint64(1)
	return func(n int) int {
		last = (last*by + more) % keep
		return int(last>>8) % n
	}
}

// dots is how many dots stand for some seeds.
func dots(seeds int) int { return (seeds + seedsEach/2) / seedsEach }

// ounces is how many seeds an ounce holds (FR-059).
func (b *Book) ounces() leaves.Leaf {
	var cards []leaves.Card
	for _, o := range b.Garden.Seeds {
		cards = append(cards, leaves.Card{Name: o.Name, Under: []string{leaves.Exact(float64(o.Seeds))}, Draw: scattered(dots(o.Seeds)), Act: b.pages.Act(b.refTo(o.ID))})
	}
	first := b.Garden.Seeds[0]
	say := says(fmt.Sprintf("Each dot is a thousand seeds in an ounce, about 28 grams. %s has the biggest of the %d; perennial marjoram's are nearly a hundred times lighter.", first.Name, len(b.Garden.Seeds)))
	note := leaves.Note{Words: "The book writes about, over or more than before most of these figures and has the last one from hearsay."}
	return leaves.Leaf{
		Title: "Seeds in an ounce", Kind: compendium.Sourced, Credit: kainsBook + ", public domain in the United States.", Middle: back(Garden),
		Wide: []leaves.Column{{Share: 1, Blocks: []leaves.Block{leaves.Grid{Cards: cards, Across: 4, Low: 280}, say, note}}}, Tall: []leaves.Block{say, leaves.Grid{Cards: cards, Across: 3, Low: 320}, note},
		Foot: []leaves.Button{way("The plants", Garden, plantsView, "")},
	}
}
