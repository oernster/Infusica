package application_test

import (
	"strings"
	"testing"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/molecules"

	"infusica/internal/application"
	"infusica/testkit"
)

// FR-034, FR-035: 54 blends, each opened into what its sources name; an entry leads to it and it to the entry.
func TestTheBlends(t *testing.T) {
	t.Parallel()
	for _, view := range []string{"", "place"} {
		if on := ways(every(t, at(application.Blends, view)), "blend"); len(on) != 54 {
			t.Errorf("%q has %d blends", view, len(on))
		}
	}
	zaatar := see(t, "blend/zaatar")
	goes(t, zaatar, "spice/sumac", "spice/sesame", "herb/syrian-oregano")
	lacks(t, zaatar, "With no page here")
	reaches(t, page(t, leaves.At(application.Spices, "blends", "sumac")), leads("blend/zaatar"))
	holds(t, see(t, "blend/garam-masala"), "Its sources also name cinnamon without saying which kind.", "With no page here: nuts.")
	holds(t, see(t, "blend/pesto"), "With no page here: Parmesan, pecorino and pine nuts.")
	holds(t, page(t, leaves.At(application.Blends, "like", "garam-masala")), "Ras el hanout", "in common")
}

// FR-036: a dot for each thing that a blend is said to hold, by number or by name.
func TestWhatGoesIn(t *testing.T) {
	t.Parallel()
	link := at(application.Blends, "holds")
	holds(t, page(t, link), "Chilli is named in more blends than anything else; among herbs it is parsley.", "of 54", "Sort by name")
	holds(t, page(t, link, to("holds.sort", 1)), "Sort by number")
	set := pressed(t, link, nil, "Other blends")
	if set["holds.blends"] != 1 {
		t.Errorf("the button turns to %v", set)
	}
}

// FR-037: five curry powders by their shares, worked out from the ounces printed.
func TestTheCurryPowders(t *testing.T) {
	t.Parallel()
	holds(t, page(t, at(application.Blends, "curry")), "Turmeric is 48 parts in a hundred of the one with the most", "52", "24")
}

// FR-040, FR-041, FR-042: what is quoted of a chilli stands apart from what was measured.
func TestTheHeatOfChillies(t *testing.T) {
	t.Parallel()
	for _, view := range []string{"", "species"} {
		if on := ways(every(t, at(application.Chillies, view)), "chilli"); len(on) != 37 {
			t.Errorf("%q has %d chillies", view, len(on))
		}
	}
	holds(t, page(t, at(application.Chillies, "heats")), "35 of them", "Quoted only: 15", "Neither: 6", "Of the 11 names that have a sample and a quoted range, 8 have every sample outside it.")
	if on := ways(every(t, at(application.Chillies, "quoted")), "chilli"); len(on) != 15 {
		t.Errorf("%d are quoted only", len(on))
	}
	if on := ways(every(t, at(application.Chillies, "neither")), "chilli"); len(on) != 6 {
		t.Errorf("%d are neither", len(on))
	}
	hot := see(t, "chilli/jalapeno")
	holds(t, hot, "263", "116,159", "303,603", "4,000 to 8,500 SHU", "Whether of fresh or dried fruit is not stated.")
	holds(t, see(t, "chilli/chipotle"), "Our sources quote no range for it.", "No paper that we read measured it.")
	holds(t, see(t, "chilli/sweet-pepper"), "none found that could be measured", "Our sources say nothing of it that can stand by itself.")
	holds(t, see(t, "chilli/gochugaru"), "1,500 SHU")
}

// FR-043, FR-044: how heat is measured and what else the mouth takes for heat, cold or a tingle.
func TestFeelings(t *testing.T) {
	t.Parallel()
	holds(t, page(t, at(application.Chillies, "measured")), "16.1 for capsaicin and dihydrocapsaicin, 9.3 for nordihydrocapsaicin", "others use 15 or 16", "the hills are of no one sample")
	holds(t, page(t, at(application.Chillies, "feel")), "Scoville units belong to chillies alone", "Sichuan pepper: a tingle")
	holds(t, page(t, at(application.Chillies, "tingle")), "the amplitude of 50 Hz vibration applied to the upper lip")
	holds(t, page(t, at(application.Chillies, "cold")), "menthol")
	holds(t, page(t, at(application.Chillies, "heat")), "Mustard: a sting")
}

// FR-049, FR-050, FR-051: the molecules, each with its skeleton and the plants that hold it.
func TestTheMolecules(t *testing.T) {
	t.Parallel()
	if on := ways(every(t, at(application.Science, "molecules")), "molecule"); len(on) != 64 {
		t.Errorf("%d molecules", len(on))
	}
	if on := ways(every(t, at(application.Science, "group")), "molecule"); len(on) != 64 {
		t.Errorf("%d molecules by their sorts", len(on))
	}
	holds(t, see(t, "molecule/myristicin"), "C₁₁H₁₂O₃", "192.21 g/mol", "Hydrogen is left out")
	holds(t, see(t, "molecule/minus-carvone"), "Two smells in a mirror")
	none := 0
	for _, id := range ids("molecule") {
		if strings.Contains(see(t, "molecule/"+id).Says(), "PubChem gives no figure") {
			none++
		}
	}
	if none != 2 {
		t.Errorf("%d molecules have no figure of oil and water", none)
	}
	holds(t, page(t, leaves.At(application.Science, "which", "myristicin")), "Parsley", "Dill leaf", "never of the plant in your kitchen")
	holds(t, page(t, leaves.At(application.Science, "plant", "sage")), "Thujone", "Camphor")
	holds(t, every(t, at(application.Science, "plant"))[0], "Basil")
	holds(t, page(t, at(application.Science, "mirror")), "each is the other as a mirror shows it")
	holds(t, page(t, at(application.Science, "pairs")), "(−)-menthol", "(+)-limonene")
}

// FR-046, FR-047, FR-048, FR-052, FR-053, FR-054, FR-055: what papers measured, each said to be of its own samples.
func TestWhatWasMeasured(t *testing.T) {
	t.Parallel()
	for view, want := range map[string][]string{
		"smell": {"Thymus quinquecostatus", "a round gland, full of oil"}, "green": {"−14.0", "40 °C: 8 h 30", "70 °C: 2 h 30", "the paper's own fitted curves"}, "oil": {"In this one study", "327 mg", "97.8 ± 1.27 mg", "200 g"},
		"jar": {"19 of that study's samples, of 78 tested", "it says nothing of any maker"}, "inside": {"oil glands: rooms full of oil", "the letters are the paper's"}, "themes": {"Mirror images"}, "": {"219 sentences, by theme"},
	} {
		holds(t, page(t, at(application.Science, view)), want...)
	}
	if on := every(t, at(application.Science, "inside")); len(on) != 10 {
		t.Errorf("%d pages of spices cut thin", len(on))
	}
	for _, id := range ids("theme") {
		if len(see(t, "theme/"+id).Words) < 3 {
			t.Errorf("the theme %s says nothing", id)
		}
	}
	// each page of a molecule has one source and one basis behind an amount
	for _, o := range testkit.Held().Oils {
		if o.Of == "" || o.Unit == "" {
			t.Errorf("an amount of %s is of nothing said", o.Molecule)
		}
	}
}

// FR-049: a skeleton that lacks a join is drawn all the same; so is an atom alone.
func TestASmallMolecule(t *testing.T) {
	t.Parallel()
	one := changed(t, func(h *application.Held) {
		for i, m := range h.Molecules {
			if m.ID == "thymol" {
				small := *m
				small.Atoms, small.Bonds = []molecules.Atom{{N: 1, Sign: "O"}}, nil
				h.Molecules[i] = &small
			}
		}
	}, leads("molecule/thymol"))
	holds(t, one, "O, oxygen")
	lacks(t, one, "N, nitrogen")
}
