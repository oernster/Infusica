package application

import (
	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/told"
)

// cut is a spice cut thin under the microscope: its photograph, the entry it is of (if there is one) and what the
// paper's letters stand for in plain words.
type cut struct {
	shot, name string
	of         told.Ref
	times      string
	letters    [][2]string
}

const insideEach = 2

// cuts are the photographs of the paper, two to a page.
var cuts = []cut{
	{"clove-inside", "Clove", "spice/clove", "400 times", [][2]string{{"OG", "oil glands: rooms full of oil"}, {"CU, EP", "skin"}, {"VB", "vessels"}, {"AER", "airy tissue"}, {"COL", "the column in the middle"}, {"SPH", "a cluster of crystals"}}},
	{"ajwain-inside", "Ajwain", "spice/ajwain", "100 times", [][2]string{{"VT", "oil tubes under the ridges"}, {"SC", "cells that give off oil"}, {"RD, EP", "ridges, skin"}, {"ME, EC", "middle and inner wall"}, {"EN", "food store of the seed"}, {"CP", "the stalk between two halves"}}},
	{"garlic-inside", "Garlic", "spice/garlic", "", [][2]string{{"CU, EP", "skin"}, {"CO", "outer tissue"}, {"EN", "innermost layer of that"}, {"VB", "vessels"}, {"MT", "soft tissue in the middle"}}},
	{"black-cardamom-inside", "Black cardamom", "spice/black-cardamom", "", [][2]string{{"TE", "coat of the seed"}, {"SC", "hard cells"}, {"OG", "drops of oil"}, {"EN", "food store of the seed"}}},
	{"mustard-inside", "Mustard seed", "spice/black-mustard", "", [][2]string{{"TE", "coat of the seed"}, {"EN, CEN", "food store"}, {"CO", "seed leaf"}, {"EM", "the young plant"}}},
	{"chilli-inside", "Chilli seed", "spice/chilli", "", [][2]string{{"SC", "coat of the seed"}, {"RG", "ridges"}, {"CO", "seed leaves"}, {"EN", "food store"}, {"EM", "the young plant"}}},
	{"indian-bay-inside", "Indian bay leaf", "herb/indian-bay-leaf", "", [][2]string{{"VC", "room for oil"}, {"CU, EP", "skin"}, {"PC, MC", "green tissue and rooms for slime"}, {"XY, PH", "vessels for water and for sap"}, {"SC, STC", "hard cells"}, {"LP, PP, CO", "filling tissue"}}},
	{"cinnamon-inside", "Cinnamon bark", "spice/ceylon-cinnamon", "", [][2]string{{"OC", "room for oil"}, {"CT", "cork"}, {"PF", "fibres"}, {"SC", "hard cells"}, {"SP", "inner bark"}, {"MR, MC", "rays and cells of slime"}}},
	{"coriander-inside", "Coriander seed", "spice/coriander-seed", "", [][2]string{{"RD", "ridges"}, {"EP, ME, EC", "outer, middle and inner wall"}, {"TS", "coat of the seed"}, {"EN", "food store of the seed"}, {"CP", "the stalk between two halves"}}},
	{"cumin-inside", "Cumin", "spice/cumin", "", [][2]string{{"VT", "oil tubes"}, {"RD", "ridges"}, {"EP, ME, EC", "outer, middle and inner wall"}, {"TS", "coat of the seed"}, {"EN", "food store of the seed"}, {"CP", "the stalk between two halves"}}},
	{"turmeric-inside", "Turmeric", "spice/turmeric", "", [][2]string{{"OC", "cells of oil and resin"}, {"OC.C, IC.C", "outer and inner cork"}, {"SG", "grains of starch"}, {"PT", "filling tissue"}, {"FB, VS", "fibres and vessels"}}},
	{"cardamom-inside", "Green cardamom", "spice/cardamom", "", [][2]string{{"OC", "layer of oil cells"}, {"EP", "skin"}, {"LU", "hollow"}, {"SC, PS", "hard cells"}, {"EN", "food store of the seed"}, {"RH", "the seam of the seed"}}},
	{"fennel-inside", "Fennel", "spice/fennel", "", [][2]string{{"VT", "oil tubes"}, {"RD", "ridges"}, {"EP, ME, EC", "outer, middle and inner wall"}, {"VB, RP", "vessels and the seam"}, {"EN", "food store of the seed"}}},
	{"star-anise-inside", "Star anise", "spice/star-anise", "", [][2]string{{"OC", "room for oil"}, {"EP, ME, EC", "outer, middle and inner wall"}, {"GT", "filling tissue"}, {"TS", "coat of the seed"}, {"CO", "seed leaf"}, {"LU", "hollow"}}},
	{"nutmeg-inside", "Nutmeg", "spice/nutmeg", "", [][2]string{{"OC", "room for oil"}, {"SP, DP", "airy and wide cells"}, {"EN", "food store of the seed"}, {"PIG", "dark folds that grow inwards"}}},
	{"mace-inside", "Mace", "spice/mace", "", [][2]string{{"OC, VO", "rooms for oil and the oil in them"}, {"VB", "vessels"}, {"GP", "filling tissue"}}},
	{"black-pepper-inside", "Black pepper", "spice/black-pepper", "", [][2]string{{"OG", "drops of oil"}, {"PC", "wall of the fruit"}, {"RD", "ridges"}, {"PS, EN", "food stores of the seed"}}},
	{"pomegranate-inside", "Pomegranate seed", "", "", [][2]string{{"SC", "coat of the seed"}, {"EN", "food store"}, {"EM", "the young plant"}, {"P.LA", "coloured layer"}, {"C.CO", "coiled seed leaves"}}},
	{"fenugreek-inside", "Fenugreek", "spice/fenugreek", "", [][2]string{{"TS", "coat of the seed"}, {"EN, CEN", "food store"}, {"EM", "the young plant"}, {"CO", "the two seed leaves"}}},
	{"ginger-inside", "Ginger", "spice/ginger", "", [][2]string{{"OC", "outer cork; in b also the cells of oil and resin"}, {"IC", "inner cork"}, {"CO, GT", "filling tissue"}, {"SG", "grains of starch"}, {"FVB, FB", "vessels and fibres"}}},
}

// insides are two spices cut thin (FR-053).
func (b *Book) insides(from int) leaves.Leaf {
	part := leaves.PartOf(len(cuts), insideEach, from)
	out := leaves.Leaf{
		Title: "Inside a spice", Kind: compendium.Sourced, Middle: back(Science), Listing: leaves.Listing{Rows: len(cuts), Wide: insideEach, Tall: insideEach},
		Credit: "Photographs: PMC11054362, CC BY 4.0, cut in two by us; the letters are the paper's, the plain words ours.",
	}
	for _, c := range cuts[part.From:part.To] {
		over, shot := bar(c.name, c.times), leaves.Shot{Picture: b.pages.Picture(c.shot), Low: 340, Weight: 1}
		out.Wide = append(out.Wide, leaves.Column{Share: 1, Blocks: []leaves.Block{over, shot, leaves.Facts{Rows: c.letters}}})
		half := (len(c.letters) + 1) / 2
		out.Tall = append(out.Tall, over, shot, pair(1, []leaves.Block{leaves.Facts{Rows: c.letters[:half]}}, []leaves.Block{leaves.Facts{Rows: c.letters[half:]}}))
		if c.of != "" {
			out.Foot = append(out.Foot, b.to(c.name, c.of))
		}
	}
	if part.From == 0 {
		out.Tall = append(out.Tall, says("A clove keeps its oil in round rooms close under the skin; ajwain keeps it in tubes under its ridges."))
	}
	return out
}

// insideOf is the way to the page with an entry cut thin; false where there is none.
func insideOf(ref told.Ref) (leaves.Button, bool) {
	for i, c := range cuts {
		if c.of == ref {
			to := leaves.At(Science, insideView, "")
			to.From = i / insideEach * insideEach
			return leaves.Button{Label: "Inside it, cut thin", Act: leaves.To(to)}, true
		}
	}
	return leaves.Button{}, false
}
