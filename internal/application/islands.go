package application

import (
	"math"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/geography"
)

// moluccas are the small islands that cloves and nutmeg came from.
var (
	moluccas = geography.Extent{West: 124, South: -8.4, East: 134, North: 3, Squeeze: 1, MostZoom: 1}
	voyages  = geography.Extent{West: -80, South: -36, East: 145, North: 40, Squeeze: 1, MostZoom: 1}
)

// atHome are the islands with their marks.
func (b *Book) atHome(r leaves.Room) []leaves.Mark {
	const round = 15
	out := []leaves.Mark{b.coasts(r, moluccas, 3)}
	for _, i := range []struct {
		id, hue string
		at      side
	}{{"ternate", leaves.Green, toRight}, {"tidore", leaves.Green, below}, {"ambon-island", leaves.Yellow, above}, {"banda-islands", leaves.Red, toRight}, {"run-island", leaves.Red, toLeft}} {
		x, y := pixel(moluccas, r, b.dot(i.id))
		out = append(append(out, leaves.Dot(x, y, leaves.Round, i.hue, round)...), tagged(r, x, y, b.one(place, i.id).Name, i.at, labelPx)...)
	}
	return out
}

var nutmegDash = [2]float64{16, 10}

// trees are where the trees went; the lines join from and to, never the way sailed.
func (b *Book) trees(r leaves.Room) []leaves.Mark {
	const round, turns, thick, thin = 13, 30, 9, 5
	out := []leaves.Mark{b.coasts(r, voyages, 1.8)}
	var marks []leaves.Mark
	for _, w := range []struct {
		from, to, hue, year string
		at                  side
		lift                float64
	}{
		{"ternate", "mauritius", leaves.Green, "1770", below, -.2}, {"banda-islands", "sri-lanka", leaves.Red, "", toLeft, .24}, {"banda-islands", "penang", leaves.Red, "", below, .24}, {"banda-islands", "grenada", leaves.Red, "1843", below, .24},
	} {
		x1, y1 := pixel(voyages, r, b.dot(w.from))
		x2, y2 := pixel(voyages, r, b.dot(w.to))
		mx, my := (x1+x2)/2, (y1+y2)/2-math.Abs(x2-x1)*w.lift
		var line [][2]float64
		for n := range turns + 1 {
			t := float64(n) / turns
			u := 1 - t
			line = append(line, [2]float64{u*u*x1 + 2*u*t*mx + t*t*x2, max(0, u*u*y1+2*u*t*my+t*t*y2)})
		}
		one := leaves.Poly{At: line, Edge: thin, Ink: w.hue}
		if w.hue == leaves.Red {
			one.Dash = nutmegDash
		}
		out = append(out, leaves.Poly{At: line, Edge: thick, Ink: leaves.White}, one)
		name := b.one(place, w.to).Name
		if w.year != "" {
			name += ", " + w.year
		}
		marks = append(append(marks, leaves.Dot(x1, y1, leaves.Square, w.hue, round)...), leaves.Dot(x2, y2, leaves.Round, w.hue, round)...)
		marks = append(marks, tagged(r, x2, y2, name, w.at, 32)...)
	}
	x, y := pixel(voyages, r, b.dot("zanzibar"))
	marks = append(append(marks, leaves.Dot(x, y, leaves.Round, leaves.Yellow, round)...), tagged(r, x, y, b.one(place, "zanzibar").Name, above, 32)...)
	return append(out, marks...)
}

// roads is the key of that map.
func roads(r leaves.Room) (out []leaves.Mark) {
	const each, wide = 52.0, 70
	half := r.W / 2
	for i, k := range []struct {
		words, hue string
		dash       [2]float64
		shape      leaves.Shape
		line       bool
	}{{"clove trees taken away", leaves.Green, [2]float64{}, 0, true}, {"nutmeg trees taken away", leaves.Red, nutmegDash, 0, true}, {"cloves grown later", leaves.Yellow, [2]float64{}, leaves.Round, false}, {"a square: their home", leaves.White, [2]float64{}, leaves.Square, false}} {
		x, y := half*float64(i/2), each*float64(i%2)+each/2
		if k.line {
			out = append(out, leaves.Poly{At: [][2]float64{{x, y}, {x + wide, y}}, Edge: 6, Ink: k.hue, Dash: k.dash})
		} else {
			out = append(out, leaves.Dot(x+wide/2, y, k.shape, k.hue, 14)...)
		}
		out = append(out, leaves.Text{Words: k.words, X: x + wide + 14, Y: y + 12, Px: smallPx, Least: leastPx, Room: half - wide - 24})
	}
	return out
}

// islands are the homes of cloves and of nutmeg and where the trees were taken (FR-063).
func (b *Book) islands() leaves.Leaf {
	of := func(id string) []string { return b.one(place, id).Says() }
	moved := b.Almanac.Moments.One("nutmeg-trees-moved")
	forced := b.Almanac.Moments.One("cloves-and-slavery-on-zanzibar")
	home := []string{of("banda-islands")[0], of("ternate")[0]}
	key := signs(1, sign{Shape: leaves.Round, Fill: herbFill, Words: "cloves at home"}, sign{Shape: leaves.Round, Fill: red, Words: "nutmeg and mace at home"}, sign{Shape: leaves.Round, Fill: yellow, Words: "cloves grown later"})
	map1 := func(low int) leaves.Block { return leaves.Draw{What: b.atHome, Low: low, Weight: 1} }
	said := says(moved.Words[1].Sentences[0])
	note := leaves.Note{Words: "Zanzibar: " + last(forced.Says())}
	way2 := leaves.Draw{What: roads, Low: 104, Most: 104}
	left := bar("How the trees left home", "")
	return leaves.Leaf{
		Title: "The clove and nutmeg islands", Kind: compendium.Sourced, Credit: "Words: " + wiki + ". " + outlines + " Curved lines join from and to; they are not the way sailed.", Middle: way("The world", World, "", ""),
		Wide: []leaves.Column{{Share: 1, Blocks: []leaves.Block{bar("Home, the Moluccas", ""), map1(440), key, says(home[0])}}, {Share: 1.5, Blocks: []leaves.Block{left, leaves.Draw{What: b.trees, Low: 420, Weight: 1}, way2, said, note}}},
		Tall: []leaves.Block{leaves.Split{Weight: 1, Parts: []leaves.Column{{Share: 1.15, Blocks: []leaves.Block{map1(460)}}, {Share: 1, Blocks: []leaves.Block{key, says(home...)}}}}, left, leaves.Draw{What: b.trees, Low: 460, Weight: 1}, way2, said, note},
		Foot: []leaves.Button{b.to("The Banda Islands", "place/banda-islands"), b.to("", "spice/clove"), b.to("", "spice/nutmeg")},
	}
}

func last(of []string) string { return of[len(of)-1] }
