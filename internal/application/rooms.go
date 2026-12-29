package application

import (
	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/told"
)

func room(name string, s leaves.Subject, view string) compendium.Room {
	return compendium.Room{Name: name, Link: leaves.At(s, view, "")}
}

// rooms are the pages that are of no one thing, by the names that the data gives them.
var rooms = map[string]compendium.Room{
	"rule":            room("Herb or spice?", Herbs, ruleView),
	"names":           room("One plant, two names", Names, ""),
	"heats":           room("One name, many heats", Chillies, heatsView),
	"molecules":       room("Molecules", Science, moleculesView),
	"green":           room("Colour lost in drying", Science, greenView),
	"oilweek":         room("Oil by the week", Science, oilweekView),
	"fake":            room("What was in the jar", Science, fakeView),
	"garden":          room("The garden", Garden, ""),
	"islands":         room("Clove islands", World, islandsView),
	"harvests":        room("Who grows how much", World, harvestView),
	"recipes":         room("Recipes", Kitchen, recipesView),
	"safety":          room("Keeping and safety", Kitchen, safetyView),
	"law":             room("What the law calls a spice", Kitchen, lawsView),
	"herbs-alone":     room("Herbs alone", History, herbsView),
	"war-and-slavery": room("War and slavery", History, slaveryView),
	"customs":         room("Customs", History, customsView),
	"shares":          room("A blend by weight", Laboratory, sharesView),
	"freshdry":        room("Fresh for dried", Laboratory, freshView),
	"spoons":          room("Spoons and grams", Laboratory, spoonView),
	"grind":           room("Grind and surface", Laboratory, grindView),
	"units":           room("Heat units", Laboratory, unitsView),
	"mix":             room("Hot with mild", Laboratory, hotmixView),
	"oilwater":        room("Oil and water", Laboratory, waterView),
}

// Pages are the names of the app's own pages, for the check of what the data leads to.
func Pages() (out []string) {
	for name := range rooms {
		out = append(out, name)
	}
	return out
}

// Leads is the way to a page by what the data calls it; the front page for what there is not.
func (b *Book) Leads(ref told.Ref) leaves.Link {
	to, _ := b.pages.Link(ref)
	return to.Link
}
