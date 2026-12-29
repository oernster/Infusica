// Package application is what Infusica tells: a book of thirteen subjects over what is built in and what the
// reader writes down, each subject in files of its own.
package application

import (
	"cmp"
	"slices"
	"strings"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/countries"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/domain/molecules"
	"remarkablepro-common/domain/told"

	"infusica/internal/domain/blends"
	"infusica/internal/domain/growing"
	"infusica/internal/domain/heat"
	"infusica/internal/domain/measured"
	"infusica/internal/domain/plants"
	"infusica/internal/domain/workings"
	"infusica/internal/domain/world"
)

// Name and Motto are what the app is called and what stands under it.
const (
	Name  = "Infusica"
	Motto = "The world of herbs and spices"
)

// The subjects, in the order of the front page (FR-001).
const (
	Herbs leaves.Subject = iota + 1
	Spices
	Names
	Blends
	Chillies
	Science
	Garden
	World
	Kitchen
	History
	Compare
	Laboratory
	Mine
)

// The sorts of the things.
const (
	herb     = "herb"
	spice    = "spice"
	blend    = "blend"
	chilli   = "chilli"
	place    = "place"
	custom   = "custom"
	molecule = "molecule"
	theme    = "theme"
	method   = "method"
	tool     = "tool"
	fault    = "fault"
	law      = "law"
	growth   = "growing"
)

// Whose the words, the names and the figures are.
const (
	wiki     = "Wikipedia, CC BY-SA 4.0"
	eachOwn  = "Each photograph is credited on its own page."
	drawn    = "Drawn for Infusica."
	kew      = "Kew, WCVP, CC BY 3.0"
	kewWhole = "Royal Botanic Gardens, Kew, World Checklist of Vascular Plants (WCVP), CC BY 3.0"
	pubchem  = "PubChem, public domain"
	usda     = "USDA, CC0"
	foodData = "USDA, FoodData Central, SR Legacy, CC0"
	fao      = "FAO, FAOSTAT, CC BY 4.0"
	cookbook = "Wikibooks Cookbook, CC BY-SA 4.0"
	oldBooks = "Old books, public domain in the United States"
	outlines = "Outlines: Natural Earth, public domain."
	papers   = "Open papers, CC BY, each named with its figures"
)

// Settings are the dials as the reader left them, which the tablet keeps.
type Settings = dials.Set

// Held is what is built in.
type Held struct {
	Almanac   *almanac.Almanac
	Outlines  *countries.Outlines
	Plants    *plants.List
	Blends    []blends.Blend
	Heat      []heat.Chilli
	Dots      []world.Dot
	Crops     []world.Crop
	Protected []world.Protected
	Laws      world.Laws
	Led       []world.Led
	Garden    growing.Garden
	Tables    []measured.Table
	Oils      []measured.Oil
	Molecules []*molecules.Molecule
	Waters    []workings.Water
	Spoons    []workings.Spoon
	Amounts   []workings.Amounts
	Outside   []Quoted
	// Pairs are the entries that are one plant, two by two, in the order they are shown.
	Pairs [][2]string
}

// Quoted is what is quoted of a thing outside the almanac.
type Quoted struct {
	Of        string
	Sentences []string
	From      cited.Source
}

// Book is the app. It answers leaves.Book.
type Book struct {
	Held
	pages   compendium.Pages
	history *compendium.History
	lab     *compendium.Laboratory
	mine    *diary.Diary
	today   func() dates.Date
	rack    dials.Rack
	inOrder map[string][]*almanac.Thing // the things of each sort by their names
	either  []*almanac.Thing            // herbs and spices together by their names
	// What the dials choose from, in the order of each dial.
	columns  []blends.Blend
	whole    []weights
	driable  []string
	soluble  []string
	ofMoment map[told.Ref][]told.Ref
}

// New is the app over what is built in; keeps is what the reader's own pages work with, the day it is among them.
func New(held Held, keeps diary.Deps) *Book {
	b := &Book{Held: held, today: keeps.Today}
	b.pages = compendium.Pages{Of: held.Almanac, Rooms: rooms}
	h := b.told()
	b.pages.Homes = h.Stands()
	for sort, home := range homes {
		b.pages.Homes[sort] = home
	}
	h.Pages = b.pages
	b.history = h.Opened()
	b.lab = &compendium.Laboratory{Pages: b.pages, Subject: Laboratory, AtOnce: [2]int{10, 15}, Under: map[string]compendium.Around{compendium.TimesView: {Says: []string{notGrown}}}}
	b.inOrder = map[string][]*almanac.Thing{}
	for _, sort := range []string{herb, spice, blend, chilli, place, molecule} {
		b.inOrder[sort] = named(b.all(sort))
	}
	b.either = named(append(b.all(herb), b.all(spice)...))
	b.Amounts = shared(held.Amounts)
	b.columns, b.whole, b.driable, b.soluble, b.ofMoment = b.overTheDots(), b.weighed(), b.withBothWaters(), b.withLog(), b.toMoments()
	b.rack = dials.Rack{}
	b.openedRack(b.rack)
	b.compareRack(b.rack)
	b.toolsRack(b.rack)
	b.lab.Rack(b.rack)
	b.mine = b.diary(keeps)
	return b
}

// named are things by their names.
func named(all []*almanac.Thing) []*almanac.Thing {
	slices.SortStableFunc(all, func(x, y *almanac.Thing) int {
		return cmp.Compare(strings.ToLower(x.Name), strings.ToLower(y.Name))
	})
	return all
}

// home is where the pages of a sort are and what one of them is called, with the way back to the page that lists them.
func home(one string, subject leaves.Subject, view, back string, to leaves.Link) compendium.Home {
	return compendium.Home{One: one, Subject: subject, View: view, Back: leaves.Button{Label: back, Act: leaves.To(to)}}
}

// opened is the page a subject opens on.
func opened(s leaves.Subject) leaves.Link { return leaves.At(s, "", "") }

// back is the way back to the page a subject opens on.
func back(s leaves.Subject) leaves.Button {
	return leaves.Button{Label: shortly[s-1], Act: leaves.To(opened(s))}
}

// way is a button that leads to a page.
func way(label string, s leaves.Subject, view, id string) leaves.Button {
	return leaves.Button{Label: label, Act: leaves.To(leaves.At(s, view, id))}
}

// to is a button that leads to what a Ref names; label is what it says, the name of the page where it is empty.
func (b *Book) to(label string, ref told.Ref) leaves.Button {
	room, _ := b.pages.Link(ref)
	if label == "" {
		label = room.Name
	}
	return leaves.Button{Label: label, Act: b.pages.Act(ref)}
}

var homes = map[string]compendium.Home{
	herb:               home("the herb", Herbs, herbView, subjects[Herbs-1], opened(Herbs)),
	spice:              home("the spice", Spices, spiceView, subjects[Spices-1], opened(Spices)),
	blend:              home("the blend", Blends, blendView, subjects[Blends-1], opened(Blends)),
	chilli:             home("the chilli", Chillies, chilliView, subjects[Chillies-1], opened(Chillies)),
	place:              home("the place", World, placeView, "Places", leaves.At(World, placesView, "")),
	custom:             home("the custom", History, customView, "Customs", leaves.At(History, customsView, "")),
	molecule:           home("the molecule", Science, moleculeView, "List", leaves.At(Science, moleculesView, "")),
	theme:              home("the words of it", Science, themeView, "Words", leaves.At(Science, themesView, "")),
	method:             home("the way", Kitchen, methodView, "Ways", leaves.At(Kitchen, methodsView, "")),
	tool:               home("the tool", Kitchen, toolView, "Tools", leaves.At(Kitchen, toolsView, "")),
	fault:              home("the fault", Kitchen, faultView, "Faults", leaves.At(Kitchen, faultsView, "")),
	law:                home("the law", Kitchen, lawView, "The law", leaves.At(Kitchen, lawsView, "")),
	growth:             home("the work", Garden, workView, "Garden", opened(Garden)),
	almanac.RecipeSort: home("the recipe", Kitchen, recipeView, "Recipes", leaves.At(Kitchen, recipesView, "")),
}

var subjects = []string{"Herbs", "Spices", "Two names", "Blends", "Chillies", "Smell and science", "The herb garden", "The world", "The kitchen", "History", "Compare", "Laboratory", "My herbs and spices"}

// shortly are the same as the way back along the foot of a page says them.
var shortly = []string{"Herbs", "Spices", "Two names", "Blends", "Chillies", "Science", "Garden", "World", "Kitchen", "History", "Compare", "Laboratory", "Mine"}

// Subjects are the names of the subjects.
func (*Book) Subjects() []string { return subjects }

// Rack is the dials of the whole app.
func (b *Book) Rack() dials.Rack { return b.rack }

// Settled puts right what the dial turned has upset.
func (b *Book) Settled(set dials.Set, turned string) dials.Set {
	r := b.Rack()
	return toolsSettled(r, b.lab.Settled(r, set, turned), turned)
}

// Leaf is a page, whose ways on can be told apart (FR-001 to FR-108).
func (b *Book) Leaf(at leaves.Link, set dials.Set) (leaves.Leaf, bool) {
	of, has := b.leaf(at, leaves.Reckoner{Rack: b.Rack(), Set: set})
	if !has {
		return leaves.Leaf{}, false
	}
	of.Clear = true
	return b.pages.Apart(at, of), true
}

func (b *Book) leaf(at leaves.Link, d leaves.Reckoner) (leaves.Leaf, bool) {
	switch at.Subject {
	case Herbs:
		return b.shelf(shelves[0], at)
	case Spices:
		return b.shelf(shelves[1], at)
	case Names:
		return b.names(at)
	case Blends:
		return b.mixes(at, d)
	case Chillies:
		return b.chillies(at)
	case Science:
		return b.science(at)
	case Garden:
		return b.garden(at)
	case World:
		return b.world(at)
	case Kitchen:
		return b.kitchen(at)
	case History:
		return b.past(at)
	case Compare:
		return b.compare(at, d)
	case Laboratory:
		return b.laboratory(at, d)
	case Mine:
		return b.ours(at)
	}
	return leaves.Leaf{}, false
}

// one is a thing by its sort and ID; nil for none.
func (b *Book) one(sort, id string) *almanac.Thing { return b.Almanac.Of(sort).One(id) }

// all are the things of a sort.
func (b *Book) all(sort string) []*almanac.Thing {
	return b.Almanac.Of(sort).Where(func(*almanac.Thing) bool { return true })
}

func (b *Book) many(sort, what string) string { return count(len(b.all(sort)), what) }

// sortOf is whether an entry is a herb or a spice.
func (b *Book) sortOf(id string) string {
	if b.one(herb, id) != nil {
		return herb
	}
	return spice
}

// entry is a herb or a spice by its ID.
func (b *Book) entry(id string) *almanac.Thing { return b.one(b.sortOf(id), id) }

// refTo names an entry.
func (b *Book) refTo(id string) told.Ref { return told.Ref(b.sortOf(id) + "/" + id) }

// FindTitle stands over the search.
func (b *Book) FindTitle() string { return "Find anything in Infusica" }
