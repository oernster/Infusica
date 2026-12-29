// Package packed holds the data built into the app. The files in data are lists written once from the research;
// cmd/packinfusica holds each to the published sources and makes the photographs (REQUIREMENTS.md 6).
package packed

import (
	"embed"
	"errors"
	"fmt"
	"image"
	"io/fs"

	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/told"
	"remarkablepro-common/infrastructure/compendium"
	"remarkablepro-common/infrastructure/countries"
	"remarkablepro-common/infrastructure/sources"

	"infusica/internal/application"
	"infusica/internal/domain/plants"
)

// The lists that are this app's own.
const (
	PlantsFile    = "plants.json"
	PairsFile     = "pairs.json"
	BlendsFile    = "blends.json"
	HeatFile      = "heat.json"
	PlacesFile    = "places.json"
	HarvestsFile  = "harvests.json"
	ProtectedFile = "protected.json"
	LawsFile      = "laws.json"
	LedFile       = "led.json"
	GardenFile    = "garden.json"
	TablesFile    = "tables.json"
	OilsFile      = "oils.json"
	MoleculesFile = "molecules.json"
	WatersFile    = "waters.json"
	SpoonsFile    = "spoons.json"
	AmountsFile   = "amounts.json"
	OutsideFile   = "outside.json"
)

// Lists are those of them that hold one list each.
var Lists = []string{PlantsFile, PairsFile, BlendsFile, HeatFile, PlacesFile, HarvestsFile, ProtectedFile, LedFile, TablesFile, OilsFile, MoleculesFile, WatersFile, SpoonsFile, AmountsFile, OutsideFile}

//go:embed data
var built embed.FS

// Folder is the data's folder within this one.
const Folder = "data"

func files() fs.FS {
	in, err := fs.Sub(built, Folder)
	if err != nil {
		panic(err) // the folder's name is written here and is a valid one
	}
	return in
}

// Load is everything built in, with the outlines of the countries.
func Load() (application.Held, error) { return Read(files()) }

// Read is everything in some files, held to itself: whatever a page leads to is there.
func Read(in fs.FS) (application.Held, error) {
	var h application.Held
	var of []plants.Plant
	for name, into := range map[string]any{
		PlantsFile: &of, PairsFile: &h.Pairs, BlendsFile: &h.Blends, HeatFile: &h.Heat, PlacesFile: &h.Dots, HarvestsFile: &h.Crops, ProtectedFile: &h.Protected, LawsFile: &h.Laws, LedFile: &h.Led, GardenFile: &h.Garden,
		TablesFile: &h.Tables, OilsFile: &h.Oils, MoleculesFile: &h.Molecules, WatersFile: &h.Waters, SpoonsFile: &h.Spoons, AmountsFile: &h.Amounts, OutsideFile: &h.Outside,
	} {
		if err := compendium.File(in, name, into); err != nil {
			return h, err
		}
	}
	var err error
	if h.Almanac, err = compendium.Read(in, application.Pages()...); err != nil {
		return h, err
	}
	outlines, err := countries.Load()
	if err != nil {
		return h, err
	}
	h.Outlines, h.Plants = outlines.Apart(), plants.New(of)
	return h, faults(h)
}

// faults are what the app's own lists name that is nowhere.
func faults(h application.Held) error {
	var wrong []error
	unless := func(right bool, words string, args ...any) {
		if !right {
			wrong = append(wrong, fmt.Errorf("%w: %s", compendium.ErrData, fmt.Sprintf(words, args...)))
		}
	}
	has := func(ref told.Ref, who string) { unless(h.Almanac.Has(ref), "%s: no %q", who, ref) }
	entry := func(id, who string) {
		unless(h.Almanac.Of("herb").One(id) != nil || h.Almanac.Of("spice").One(id) != nil, "%s: no entry %q", who, id)
	}
	for _, p := range h.Plants.All() {
		entry(p.ID, "plants")
		for _, code := range append(append([]string{}, p.Home...), p.Brought...) {
			unless(h.Outlines.Land(code) != nil, "%s: no outline of %q", p.ID, code)
		}
	}
	for _, p := range h.Pairs {
		entry(p[0], "pairs")
		entry(p[1], "pairs")
		unless(h.Plants.One(p[0]).Accepted == h.Plants.One(p[1]).Accepted, "%s and %s are two plants", p[0], p[1])
	}
	for _, b := range h.Blends {
		has(told.Ref("blend/"+b.ID), "blends")
		for _, id := range b.Holds {
			entry(id, b.ID)
		}
	}
	for _, c := range h.Heat {
		has(told.Ref("chilli/"+c.ID), "heat")
	}
	for _, d := range h.Dots {
		has(told.Ref("place/"+d.ID), "places")
	}
	for _, c := range h.Crops {
		unless(c.World.Holds(), "%s: a harvest of %d years has %d figures and %d letters", c.Name, len(c.World.Years), len(c.World.Values), len(c.World.Flags))
		for _, g := range c.Top {
			unless(g.Series.Holds(), "%s in %s: a harvest whose years, figures and letters do not match", c.Name, g.Name)
		}
		for _, ref := range c.Of {
			has(ref, c.Name)
		}
	}
	for _, p := range h.Protected {
		for _, ref := range p.See {
			has(ref, p.Name)
		}
	}
	for _, l := range h.Led {
		unless(h.Almanac.Recipes.One(l.ID) != nil, "led: no recipe %q", l.ID)
		for _, id := range l.Uses {
			entry(id, l.ID)
		}
	}
	unless(len(h.Led) == len(h.Almanac.Recipes.All()), "%d recipes and what leads %d", len(h.Almanac.Recipes.All()), len(h.Led))
	for _, a := range h.Amounts {
		unless(h.Almanac.Recipes.One(a.Recipe) != nil, "amounts: no recipe %q", a.Recipe)
	}
	for _, b := range h.Garden.Beds {
		entry(b.ID, "garden")
	}
	for _, s := range h.Spoons {
		if s.Of != "" {
			entry(s.Of, s.Food)
		}
	}
	drawn := map[string]bool{}
	for _, m := range h.Molecules {
		drawn[m.ID] = true
	}
	for _, t := range h.Almanac.Things {
		unless(t.Sort != "molecule" || drawn[t.ID], "the molecule %q is not drawn", t.ID)
	}
	for _, t := range h.Tables {
		for _, r := range t.Rows {
			unless(len(r.Cells) == len(t.Heads), "%s: a row of %d cells under %d heads", t.ID, len(r.Cells), len(t.Heads))
		}
	}
	return errors.Join(wrong...)
}

// Picture is a photograph by its ID, whole for its page or small for a list.
func Picture(id string, small bool) (image.Image, error) {
	return compendium.Picture(files(), id, small)
}

// Figures are the sources of the drawings and the figures that stand outside the almanac.
func Figures(h application.Held) (out []cited.Source) {
	for _, m := range h.Molecules {
		out = append(out, m.From)
	}
	for _, t := range h.Tables {
		out = append(out, t.From)
	}
	for _, o := range h.Oils {
		out = append(out, o.From)
	}
	return out
}

// Beside are the sentences of others that stand outside the almanac: the heats usually quoted and the books on the
// garden.
func Beside(h application.Held) (out []sources.Told) {
	for _, q := range h.Outside {
		out = append(out, sources.Told{Of: q.Of, Words: cited.Words{Sentences: q.Sentences, From: q.From}})
	}
	for _, bed := range h.Garden.Beds {
		for _, w := range bed.Words {
			out = append(out, sources.Told{Of: bed.ID, Words: w})
		}
	}
	return out
}
