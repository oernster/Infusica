package application

import (
	"cmp"
	"fmt"
	"math"
	"slices"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/geography"
	"remarkablepro-common/domain/told"

	"infusica/internal/domain/world"
)

// The views of the world.
const (
	placeView     = "at"
	placesView    = "places"
	islandsView   = "islands"
	harvestView   = "harvest"
	cropView      = "crop"
	protectedView = "protected"
	wordsView     = "words"
)

func (b *Book) world(at leaves.Link) (leaves.Leaf, bool) {
	switch at.View {
	case "":
		return b.allPlaces(), true
	case placesView:
		return b.placeList(at)
	case placeView:
		return b.onePlace(at.ID)
	case islandsView:
		return b.islands(), true
	case harvestView:
		return b.harvest(), true
	case cropView:
		return b.crop(at.ID)
	case protectedView:
		return b.protected(at.From), true
	case wordsView:
		return b.faoWords(), true
	}
	return leaves.Leaf{}, false
}

// dotKind is why a place is on the map and how it is marked.
type dotKind struct {
	kind, words string
	shape       leaves.Shape
	hue         string
}

var dotKinds = []dotKind{
	{"origin", "home of a plant", leaves.Round, leaves.Green}, {"growing", "grown here", leaves.Round, leaves.Yellow}, {"trade", "trade or market", leaves.Square, leaves.Blue},
	{"find", "found by diggers", leaves.Diamond, leaves.Red}, {"making", "made here", leaves.Up, leaves.Orange}, {"name", "gave a name", leaves.Down, leaves.Cyan},
}

func kindOf(d world.Dot) dotKind {
	return dotKinds[slices.IndexFunc(dotKinds, func(k dotKind) bool { return k.kind == d.Kind })]
}

// dot is where a place lies.
func (b *Book) dot(id string) world.Dot {
	return b.Dots[slices.IndexFunc(b.Dots, func(d world.Dot) bool { return d.ID == id })]
}

// pixel is where a place of the earth stands on a drawing.
func pixel(of geography.Extent, r leaves.Room, d world.Dot) (x, y float64) {
	return of.On(of.Whole(), int(r.W), int(r.H)).Pixel(geography.Place{Lon: d.Lon, Lat: d.Lat})
}

// coasts are the outlines of the countries without any fill.
func (b *Book) coasts(r leaves.Room, of geography.Extent, edge float64) leaves.Mark {
	return leaves.Lands{W: r.W, H: r.H, Extent: of, Of: b.Outlines, Edge: edge}
}

// side is where a name stands of its mark.
type side int

const (
	toRight side = iota
	toLeft
	above
	below
)

// tagged is a name beside its mark, on a white ground and within the drawing.
func tagged(r leaves.Room, x, y float64, words string, at side, px int) []leaves.Mark {
	const far, air = 22, 5
	size, w := float64(px), r.Width(words, px, leaves.Bold)
	switch at {
	case toRight:
		x, y = x+far, y+size*.36
	case toLeft:
		x, y = x-far-w, y+size*.36
	case above:
		x, y = x-w/2, y-far-4
	case below:
		x, y = x-w/2, y+far+size*.8
	}
	x = max(air, min(x, r.W-w-air))
	return []leaves.Mark{leaves.Box(x-air, y-size*.86, w+air+air, size*1.12, white, 0), leaves.Text{Words: words, X: x, Y: y, Px: px, Looks: leaves.Bold}}
}

// spotted are the places whose names stand on the map of the world.
var spotted = map[string]side{
	"banda-islands": below, "papantla": toLeft, "grenada": toRight, "zanzibar": toLeft, "sri-lanka": toRight, "cyrene-libya": toLeft, "sava-region": toRight, "jamaica": above, "espelette": toLeft, "akrotiri-prehistoric-city": toRight,
}

const (
	tapReach = 46 // pixels from a mark to each side of what a finger has for it
	near     = 17 // degrees that such a reach may be on the smallest map
)

// theMap has every place with its mark. Marks too close for a finger share one tap, which opens the list of the places
// near it.
func (b *Book) theMap(r leaves.Room) []leaves.Mark {
	const round = 12
	out := []leaves.Mark{b.coasts(r, trading, 1.6)}
	at := make([][2]float64, len(b.Dots))
	for i, d := range b.Dots {
		at[i][0], at[i][1] = pixel(trading, r, d)
		out = append(out, leaves.Dot(at[i][0], at[i][1], kindOf(d).shape, kindOf(d).hue, round)...)
	}
	for i, d := range b.Dots {
		if where, named := spotted[d.ID]; named {
			out = append(out, tagged(r, at[i][0], at[i][1], b.one(place, d.ID).Name, where, leastPx)...)
		}
	}
	var held [][2]float64
	for i, d := range b.Dots {
		x := max(tapReach, min(at[i][0], r.W-tapReach))
		y := max(tapReach, min(at[i][1], r.H-tapReach))
		if slices.ContainsFunc(held, func(o [2]float64) bool { return math.Abs(o[0]-x) < 2*tapReach && math.Abs(o[1]-y) < 2*tapReach }) {
			continue
		}
		held = append(held, [2]float64{x, y})
		out = append(out, leaves.Tap{X: x - tapReach, Y: y - tapReach, W: 2 * tapReach, H: 2 * tapReach, Act: b.nearby(d)})
	}
	return out
}

// around are the places near one, itself the first and then the nearest.
func (b *Book) around(d world.Dot) (out []world.Dot) {
	away := func(o world.Dot) float64 { return max(math.Abs(o.Lon-d.Lon), math.Abs(o.Lat-d.Lat)) }
	for _, o := range b.Dots {
		if away(o) < near {
			out = append(out, o)
		}
	}
	slices.SortStableFunc(out, func(x, y world.Dot) int { return cmp.Compare(away(x), away(y)) })
	return out
}

// nearby opens a place that stands alone, else the list of those about it.
func (b *Book) nearby(d world.Dot) leaves.Act {
	if len(b.around(d)) == 1 {
		return leaves.To(leaves.At(World, placeView, d.ID))
	}
	return leaves.To(leaves.At(World, placesView, d.ID))
}

var placeCredit = "Places: " + wiki + ". " + outlines

// allPlaces is the map that the world opens on (FR-062).
func (b *Book) allPlaces() leaves.Leaf {
	key := make([]sign, len(dotKinds))
	for i, k := range dotKinds {
		n := 0
		for _, d := range b.Dots {
			if d.Kind == k.kind {
				n++
			}
		}
		key[i] = sign{Shape: k.shape, Fill: leaves.Fill{Hue: k.hue}, Words: fmt.Sprintf("%s: %d", k.words, n)}
	}
	first := fmt.Sprintf("%d places that made a herb or a spice famous: homes of plants, fields, markets, workshops and finds. Tap a mark for the places near it.", len(b.Dots))
	const second = "Every mark stands for a town or an island, never for all of a country's fields."
	few := leaves.Items{Low: 84, Most: 110}
	for _, id := range []string{"ternate", "cyrene-libya", "papantla", "espelette", "akrotiri-prehistoric-city"} {
		t := b.one(place, id)
		few.Rows = append(few.Rows, leaves.Item{Name: t.Name, Line: t.Under, Act: leaves.To(leaves.At(World, placeView, id))})
	}
	return leaves.Leaf{
		Title: subjects[World-1], Kind: compendium.Sourced, Credit: placeCredit,
		Wide: []leaves.Column{{Share: 1, Blocks: []leaves.Block{leaves.Draw{What: b.theMap, Low: 660, Weight: 1}, signs(3, key...), says(first + " " + second)}}},
		Tall: []leaves.Block{says(first, second), leaves.Draw{What: b.theMap, Low: 620, Most: 760}, signs(3, key...), bar("Some of them", ""), few},
		Foot: []leaves.Button{way("Clove islands", World, islandsView, ""), way("The list", World, placesView, ""), way("Who grows how much", World, harvestView, "")},
	}
}

// placeList are the places by their names or those near one of them.
func (b *Book) placeList(at leaves.Link) (leaves.Leaf, bool) {
	l := compendium.List{Title: "Places", Credit: placeCredit, Middle: back(World), Wide: 14, Tall: deepRows, Foot: []leaves.Button{way("Protected names", World, protectedView, "")}}
	of := b.kept(place)
	if at.ID != "" {
		t := b.one(place, at.ID)
		if t == nil {
			return leaves.Leaf{}, false
		}
		of = nil
		for _, d := range b.around(b.dot(at.ID)) {
			of = append(of, b.one(place, d.ID))
		}
		l.Title, l.Foot = "Places near "+t.Name, []leaves.Button{way("All places", World, placesView, "")}
	}
	for _, t := range of {
		l.Rows = append(l.Rows, leaves.Item{Name: t.Name, Under: b.dot(t.ID).Country, Line: t.Under, Picture: b.pages.Face(t), Act: b.pages.Act(told.Ref(place + "/" + t.ID))})
	}
	return l.Leaf(at.From), true
}

// momentsOf are the moments that a thing leads to, in the order of their years.
func (b *Book) momentsOf(t *almanac.Thing) (out []*almanac.Moment, rest []told.Ref) {
	for _, r := range t.See {
		if sort, id := r.Of(); sort == almanac.MomentSort {
			out = append(out, b.Almanac.Moments.One(id))
			continue
		}
		rest = append(rest, r)
	}
	slices.SortStableFunc(out, func(x, y *almanac.Moment) int { return cmp.Compare(x.Year, y.Year) })
	return out, rest
}

// moment is a moment as a row.
func (b *Book) moment(m *almanac.Moment) leaves.Item {
	return leaves.Item{Before: m.Date, Name: m.Name, Under: m.Kind, Act: b.pages.Act(told.Ref(almanac.MomentSort + "/" + m.ID))}
}

const dateWide = 330 // the room of a date before the name of its moment

// onIslands are the places on the page of the islands.
var onIslands = []string{"maluku-islands", "banda-islands", "run-island", "ternate", "tidore", "ambon-island", "mauritius", "penang", "grenada", "sri-lanka", "zanzibar"}

// onePlace is the page of a place; what happened there stands before all else (FR-064).
func (b *Book) onePlace(id string) (leaves.Leaf, bool) {
	return b.thing(place, id, b.kept(place), func(t *almanac.Thing, p *paged) {
		moments, rest := b.momentsOf(t)
		p.see = rest
		if len(moments) > 0 {
			const roomy = 5 // more rows than this leave no room for a second line in each
			rows := leaves.Items{First: dateWide}
			for _, m := range moments {
				row := b.moment(m)
				if len(moments) > roomy {
					row.Under = ""
				}
				rows.Rows = append(rows.Rows, row)
			}
			p.first = []leaves.Block{bar("Told in the history", ""), rows}
		}
		if slices.Contains(onIslands, id) {
			p.foot = append(p.foot, way("The islands, mapped", World, islandsView, ""))
		}
	})
}
