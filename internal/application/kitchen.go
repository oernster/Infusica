package application

import (
	"slices"
	"strings"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/told"
)

// The views of the kitchen.
const (
	methodView  = "method"
	methodsView = "methods"
	toolView    = "tool"
	toolsView   = "tools"
	allTools    = "all-tools"
	faultView   = "fault"
	faultsView  = "faults"
	lawView     = "law"
	lawsView    = "laws"
	recipeView  = "recipe"
	recipesView = "recipes"
	kindsView   = "kinds"
	safetyView  = "safety"
)

func (b *Book) kitchen(at leaves.Link) (leaves.Leaf, bool) {
	switch at.View {
	case "":
		return b.kitchenOpens(), true
	case methodsView:
		return b.list("Ways with them", method, b.all(method), at.From, back(Kitchen)), true
	case methodView:
		if at.ID == tempering {
			return b.temper(), true
		}
		return b.thing(method, at.ID, b.all(method), nil)
	case toolsView:
		return b.tools(), true
	case allTools:
		return b.list("All the tools", tool, b.all(tool), at.From, back(Kitchen)), true
	case toolView:
		return b.thing(tool, at.ID, b.all(tool), nil)
	case faultsView:
		l := compendium.List{Title: "What goes wrong", Credit: "Each page names its sources.", Middle: back(Kitchen)}
		for _, t := range b.all(fault) {
			l.Rows = append(l.Rows, leaves.Item{Name: t.Name, Act: b.pages.Act(told.Ref(fault + "/" + t.ID))})
		}
		return l.Leaf(at.From), true
	case faultView:
		return b.thing(fault, at.ID, b.all(fault), func(_ *almanac.Thing, p *paged) { p.first = append(p.first, says(mayBe)) })
	case lawsView:
		return b.labels(), true
	case lawView:
		if at.ID == allergens {
			return b.fourteen(), true
		}
		return b.thing(law, at.ID, b.all(law), nil)
	case recipesView:
		return b.recipes(at)
	case kindsView:
		return b.recipeKinds(), true
	case recipeView:
		return b.recipe(at.ID, at.From)
	case safetyView:
		return b.safety(), true
	}
	return leaves.Leaf{}, false
}

// mayBe is what every fault's page says of its causes (FR-076).
const mayBe = "What may be the cause, as the sources tell it. None is certain: a thing may go wrong in more ways than one."

// kitchenOpens is the tiles of the kitchen (FR-068).
func (b *Book) kitchenOpens() leaves.Leaf {
	picture := func(id string) leaves.Drawing { return b.pages.Beside(id) }
	face := func(sort, id string) leaves.Drawing { return leaves.Beside(b.pages.Face(b.one(sort, id))) }
	grid := leaves.Grid{Low: 400, Px: 44}
	for _, t := range []struct {
		name, under string
		draw        leaves.Drawing
		to          leaves.Link
	}{
		{"Recipes", figure(len(b.Almanac.Recipes.All())) + ", each whole", face(blend, "pesto"), leaves.At(Kitchen, recipesView, "")}, {"Ways with them", b.many(method, "ways: steep, temper, dry"), picture("tempering-plate"), leaves.At(Kitchen, methodsView, "")},
		{"Tools", "mortars, mills, graters", picture("clay-bowl"), leaves.At(Kitchen, toolsView, "")}, {"Fresh for dried", "how much of the one", face(herb, "thyme"), leaves.At(Laboratory, freshView, "")},
		{"Keeping and safety", "in an authority's words", face(spice, "garlic"), leaves.At(Kitchen, safetyView, "")}, {"What the law calls a spice", "two countries, two answers", face(spice, "cumin"), leaves.At(Kitchen, lawsView, "")},
	} {
		grid.Cards = append(grid.Cards, leaves.Card{Name: t.name, Under: []string{t.under}, Draw: t.draw, Act: leaves.To(t.to)})
	}
	wide, tall := grid, grid
	wide.Across, tall.Across = 3, 2
	return leaves.Leaf{
		Title: subjects[Kitchen-1], Kind: compendium.Sourced, Credit: eachOwn, Wide: []leaves.Column{{Share: 1, Blocks: []leaves.Block{wide}}}, Tall: []leaves.Block{tall},
		Foot: []leaves.Button{way("What goes wrong", Kitchen, faultsView, "")},
	}
}

const tempering = "temper"

// intoTheFat is the order in which spices go into hot fat; no minutes, for the source gives none.
func intoTheFat(r leaves.Room) (out []leaves.Mark) {
	const foot, left, tail, step, apart, tag = 46.0, 10.0, 40.0, .29, 14.0, 52.0
	base, right := r.H-foot, r.W-tail
	each := (r.H - foot - 30) / 3
	for i, g := range []struct {
		fill  leaves.Fill
		words string
	}{{leaves.Fill{Hue: leaves.Red, Pattern: "up"}, "needs longer"}, {yellow, "needs less"}, {herbFill, "needs least"}} {
		x, y := left+(right-left)*step*float64(i), 8+each*float64(i)
		high := each - apart
		w := r.Width(g.words, labelPx, leaves.Bold)
		out = append(out, leaves.Box(x, y, right-x, high, g.fill, 4), leaves.Box(x+14, y+(high-tag)/2, w+24, tag, white, 0), leaves.Text{Words: g.words, X: x + 26, Y: y + high/2 + 13, Px: labelPx, Looks: leaves.Bold})
	}
	return append(out, leaves.Line(left, base, right+30, base, 4, ""), leaves.Text{Words: "into the hot fat", X: left, Y: base + 38, Px: leastPx}, leaves.Text{Words: "out of the pan →", X: right, Y: base + 38, Px: leastPx, Anchor: leaves.End})
}

// temper is the way with hot fat, drawn (FR-069).
func (b *Book) temper() leaves.Leaf {
	const plate, pan = "tempering-plate", "tempering-pan"
	t := b.one(method, tempering)
	shot := func(id, words string, low int) leaves.Block {
		return leaves.Shot{Picture: b.pages.Picture(id), Says: words, Low: low, Weight: 1}
	}
	laid, oil := "Laid ready for the pan", "Cumin and chilli in the oil"
	words := []leaves.Block{leaves.Say{Words: t.Says()}, bar("What goes in when", ""), leaves.Draw{What: intoTheFat, Low: 320, Most: 460}}
	see := b.pages.See("See also", t.See...)
	return b.own(method, t, b.all(method), leaves.Leaf{
		Title: t.Name, Kind: compendium.Schematic, Credit: b.pages.Credit(t.Words, plate, pan),
		Wide: []leaves.Column{{Share: 1, Blocks: []leaves.Block{shot(plate, laid, 400), shot(pan, oil, 340)}}, {Share: 1.1, Blocks: flat(words, see)}},
		Tall: flat([]leaves.Block{leaves.Split{Weight: 1, Parts: []leaves.Column{{Share: 1, Blocks: []leaves.Block{shot(plate, laid, 420)}}, {Share: 1.08, Blocks: []leaves.Block{shot(pan, oil, 420)}}}}}, words, see),
		Foot: []leaves.Button{way("Other ways", Kitchen, methodsView, "")},
	})
}

// tools are the tools with their photographs (FR-070).
func (b *Book) tools() leaves.Leaf {
	var cards []leaves.Card
	for _, c := range []struct {
		name, under, shot string
		to                told.Ref
	}{
		{"Mortar and pestle", "wood, from a market", "wooden-mortar", "tool/mortar"}, {"Clay bowl and stone", "a grinder with a rough floor", "clay-bowl", "tool/suribachi"}, {"Spice mill", "brass, turned by hand", "spice-mill", "tool/burr-mill"},
		{"Pepper mill", "cracks the corns", "pepper-mill", "spice/black-pepper"}, {"Nutmeg grater", "a few strokes at a time", "nutmeg-grater", "spice/nutmeg"}, {"Spice box", "the everyday ones together", "spice-box", "method/temper"},
	} {
		cards = append(cards, leaves.Card{Name: c.name, Under: []string{c.under}, Picture: b.pages.Picture(c.shot), Act: b.pages.Act(c.to)})
	}
	mill := b.one(tool, "burr-mill").Says()
	return leaves.Leaf{
		Title: "Tools", Kind: compendium.Sourced, Credit: "Words: " + wiki + ". " + eachOwn, Middle: back(Kitchen),
		Wide: []leaves.Column{{Share: 1, Blocks: []leaves.Block{leaves.Grid{Cards: cards, Across: 3, Low: 380}, says(mill[1])}}}, Tall: []leaves.Block{leaves.Grid{Cards: cards, Across: 2, Low: 400}, says(mill...)},
		Foot: []leaves.Button{way("Grind and surface", Laboratory, grindView, ""), b.to("", "tool/mortar"), b.to("", "tool/burr-mill"), way("All the tools", Kitchen, allTools, "")},
	}
}

const authorities = "CDC and FDA: works of the United States government. FSA: contains public sector information licensed under the Open Government Licence v3.0."

// ours are the allergens that stand here as plants of their own, with where each leads.
var ours = map[string]told.Ref{"celery": "herb/celery-leaf", "mustard": "spice/black-mustard", "sesame": "spice/sesame"}

func quoted(s string) string { return "“" + strings.TrimSuffix(s, ".") + ".”" }

// safety is what the authorities say of keeping herbs and spices (FR-074).
func (b *Book) safety() leaves.Leaf {
	const fsa = "Food Standards Agency"
	of := func(id string) *almanac.Warning { return b.Almanac.Warnings.One(id) }
	var here []string
	for _, a := range b.Laws.Allergens {
		if ours[a] != "" {
			here = append(here, a)
		}
	}
	quotes := func(id string) leaves.Say {
		var out []string
		for _, w := range of(id).Words {
			out = append(out, quoted(w))
		}
		return says(out...)
	}
	left := flat(b.pages.Warned("oil"), []leaves.Block{
		bar("In the fridge", fsa), quotes("fridge"), bar("In the freezer", fsa), quotes("freezer"), bar("Allergens here", fsa),
		says("Of the " + figure(len(b.Laws.Allergens)) + " allergens that UK food law names, " + figure(len(here)) + " stand in this app as plants of their own: " + leaves.Joined(here) + "."),
	})
	right := []leaves.Block{bar("Germs on spices", "FDA"), quotes("germs"), bar("What this app leaves out", ""), says("Remedies, doses, oils to swallow and picking in the wild. A plant that a source calls poisonous says so on its page, in the source's words."),
		leaves.Note{Words: "The words are those of the pages as read on 29 December 2026; the authorities may have changed them since."}}
	return beside(leaves.Leaf{
		Title: "Keeping and safety", Kind: compendium.Sourced, Credit: authorities, Middle: back(Kitchen),
		Foot: []leaves.Button{b.to("The 14 allergens", told.Ref(law+"/"+allergens)), way("Recipes with oil", Kitchen, recipesView, withOil), way("What the law calls a spice", Kitchen, lawsView, "")},
	}, 1, left, right)
}

const allergens = "allergens-uk"

// fourteen are the allergens as the authority words them, those that are entries here with their pages (FR-075).
func (b *Book) fourteen() leaves.Leaf {
	t := b.one(law, allergens)
	rows := make([]leaves.Item, len(b.Laws.Allergens))
	for i, a := range b.Laws.Allergens {
		rows[i] = leaves.Item{Name: capital(a)}
		if to := ours[a]; to != "" {
			rows[i].End, rows[i].Act = "a plant here", b.pages.Act(to)
		}
	}
	list := func(across int) leaves.Items { return leaves.Items{Rows: rows, Across: across, Low: 84, Lines: 3} }
	note := leaves.Note{Words: "A recipe here may name others of the fourteen among what goes in. This app says of nothing that none of them is in it."}
	return b.own(law, t, b.all(law), leaves.Leaf{
		Title: t.Name, Kind: compendium.Sourced, Credit: "Contains public sector information licensed under the Open Government Licence v3.0. " + t.Words[0].From.Name + ".",
		Wide: []leaves.Column{{Share: 1, Blocks: []leaves.Block{leaves.Say{Words: t.Says()}, list(2), note}}}, Tall: []leaves.Block{leaves.Say{Words: t.Says()}, list(1), note},
		Foot: []leaves.Button{way("Keeping and safety", Kitchen, safetyView, "")},
	})
}

// labelHerbs are the names on the American list that are herbs by the rule of this app.
var labelHerbs = []string{"Basil", "Bay leaves", "Chervil", "Marjoram", "Oregano", "Parsley", "Rosemary", "Sage", "Savory", "Tarragon", "Thyme"}

// onTheLabel are the names of the American list.
func (b *Book) onTheLabel(r leaves.Room) (out []leaves.Mark) {
	const wide, air = 900, 3
	names, across := b.Laws.Label, 3
	if r.W > wide {
		across = 4
	}
	each, high := r.W/float64(across), r.H/float64(pagesOf(len(names), across))
	for i, n := range names {
		x, y, fill := each*float64(i%across), high*float64(i/across), yellow
		if slices.Contains(labelHerbs, n) {
			fill = herbFill
		}
		out = append(out, leaves.Box(x+air, y+air, each-2*air, high-2*air, fill, 3), leaves.Text{Words: n, X: x + each/2, Y: y + high/2 + 12, Px: smallPx, Least: leastPx, Room: each - 16, Looks: leaves.Bold, Anchor: leaves.Middle})
	}
	return out
}

// labels is what the law of two countries calls a spice (FR-083).
func (b *Book) labels() leaves.Leaf {
	names := len(b.Laws.Label)
	key := leaves.Key{Across: 2, Rows: []leaves.Keyed{{Fill: herbFill, Words: "a herb by our rule: " + figure(len(labelHerbs))}, {Fill: yellow, Words: "a spice by our rule: " + figure(names-len(labelHerbs))}}}
	var british []string
	for _, s := range b.one(law, "label-uk").Says() {
		if number, words, _ := strings.Cut(s, " "); number == "7." || number == "8." {
			british = append(british, quoted(words))
		}
	}
	left := []leaves.Block{bar("On a label in the United States", count(names, "names")), leaves.Draw{What: b.onTheLabel, Low: 560, Weight: 1}, key, says("The rule leaves out “onions, garlic and celery” as foods. For it basil is a spice.")}
	right := []leaves.Block{bar("On a label in the UK", ""), says(british...), says("There the two are named apart: a maker may write only “spices” for the one and “herbs” for the other. Neither is the rule of this app."),
		leaves.See{Ways: []leaves.Button{way("Herb or spice?", Herbs, ruleView, ""), b.to("Vanilla extract in the US", "law/vanilla-us"), b.to("The US rule", "law/label-us"), b.to("The UK rule", "law/label-uk")}}}
	return beside(leaves.Leaf{
		Title: "What the law calls a spice", Kind: compendium.Sourced, Middle: back(Kitchen),
		Credit: "US: 21 CFR 101.22, as in force on 1 December 2026, public domain. UK: Regulation (EU) No 1169/2011, Annex VII, as read on 29 December 2026, Open Government Licence v3.0.",
	}, 1.45, left, right)
}
