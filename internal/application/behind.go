package application

import (
	"fmt"

	"remarkablepro-common/application/leaves"
)

const authority = "Food Standards Agency, Open Government Licence v3.0; CDC and FDA, public domain"

const names = "Wikidata, names in other languages, CC0; no speaker has checked them"

// sources are, for each subject, whose words and figures it is told by.
var sources = [][]string{
	{wiki, kew, usda, names},
	{wiki, kew, usda, names},
	{kew, wiki, usda, names},
	{wiki, cookbook, oldBooks},
	{wiki, papers},
	{wiki, pubchem, papers},
	{usdaBook + ", public domain", kainsBook + ", public domain", wiki},
	{wiki, fao, "UK register of protected food names, Open Government Licence v3.0", outlines},
	{cookbook, oldBooks, wiki, authority, "21 CFR 101.22 and 169, public domain", "Regulation (EU) No 1169/2011, Open Government Licence v3.0"},
	{wiki},
	{wiki, kew, usda, papers},
	{usda, pubchem, papers, cookbook, oldBooks},
	{"What you wrote and measured yourself", "The blends to copy: " + cookbook, "How the old books grow a plant: " + usdaBook + ", public domain"},
}

// left is what every subject leaves out and when its sources were read.
const left = "Left out everywhere: remedies, doses, picking in the wild and what shops charge. The sources were read in December 2026."

// holds is what the list of a subject has and what it leaves out, counted from the data.
func (b *Book) holds(of leaves.Subject) string {
	a := b.Almanac
	n := func(sort string) int { return len(b.all(sort)) }
	switch of {
	case Herbs:
		return fmt.Sprintf("%d herbs that our sources describe, not all there are. Green parts are herbs and all else spices: a rule of ours.", n(herb))
	case Spices:
		return fmt.Sprintf("%d spices that our sources describe, not all there are. Green parts are herbs and all else spices: a rule of ours.", n(spice))
	case Names:
		return fmt.Sprintf("%d plants that stand on the shelf twice and the names that Kew has changed. Other names are in use.", len(b.Pairs))
	case Blends:
		return fmt.Sprintf("%d blends, with what their sources name. A dot missing from a table means not named, not absent.", n(blend))
	case Chillies:
		return fmt.Sprintf("%d names, not all there are. Measured heat is that of the samples of open papers; quoted ranges are Wikipedia's. The two are never averaged.", n(chilli))
	case Science:
		return fmt.Sprintf("%d molecules out of the many that a smell is made of. Amounts are of one study's plants, never of your jar.", n(molecule))
	case Garden:
		return "How two American books of 1912 and 1946 grow the plants that they tell of. Their months are for the United States."
	case World:
		return fmt.Sprintf("%d places and the %d rows in which FAO counts harvests. Leafy herbs other than mint, saffron and turmeric have no row there.", n(place), len(b.Crops))
	case Kitchen:
		return fmt.Sprintf("%d recipes, whole, from the Wikibooks Cookbook and old books. None was cooked for this app.", len(a.Recipes.All()))
	case History:
		return fmt.Sprintf("%d moments, %d people and %d customs, in the sentences of Wikipedia. It writes far more of spices than of herbs.", len(a.Moments.All()), len(a.People.All()), n(custom))
	case Mine:
		return "What you write down is yours. It stays on this tablet until you delete it, through every update. Infusica works out shares and costs from your figures; it checks none of them and says of no jar that it is still good."
	case Compare:
		return "Two herbs or spices side by side, with what the sources give for both. What one of them lacks is not known."
	}
	return "Arithmetic from what you set and from the figures of the sources. Each tool says what it takes for granted and what it refuses."
}

// Behind is a subject's part of About these figures: what it holds, then its sources (FR-004).
func (b *Book) Behind(of leaves.Subject) []string {
	return append([]string{b.holds(of), left}, sources[of-1]...)
}

// NotFor ends each part of About these figures.
func (*Book) NotFor() string { return "Infusica is not connected with any of its sources." }
