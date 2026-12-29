// Package fit goes everywhere in the app that a tap leads and holds what stands there to its place.
package fit

import (
	"testing"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/domain/surface"
	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/testkit/leafkit"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/leaf"
	"remarkablepro-common/ui/screens"

	"infusica"
	"infusica/internal/application"
	"infusica/internal/ui/look"
	"infusica/testkit"
)

// leastPages is how many pages there are at the least, so that a way that was lost is seen.
const leastPages = 1000

// FR-005, FR-021, NFR-LEGIBLE-001: every page in both layouts holds its words, none is a dead end and
// nothing leads to nowhere.
func TestEveryPageFits(t *testing.T) {
	leafkit.Crawl{Book: testkit.Book(), Name: application.Name, Motto: application.Motto, Kinds: []string{"Sources", "Measured", "Worked out", "Schematic", diary.Yours}, Least: leastPages, Fronts: testkit.Fronts(), Single: true}.Everywhere(t)
}

// FR-014, FR-015: every line that Find shows is whole in both layouts, as is what it says when it finds nothing.
func TestWhatFindShowsFits(t *testing.T) {
	desk := leafkit.Desk(testkit.Book(), &commonkit.Kept[dials.Set]{})
	info, err := screens.NewAbout(infusica.Manifest, infusica.Logo)
	if err != nil {
		t.Fatal(err)
	}
	atlaskit.Over(t, 1, func(f atlaskit.Fit, l surface.Layout, _ int) {
		p := leaf.New(l, f.Fonts, info, application.Motto, leafkit.Grey)
		for _, letter := range "abcdefghijklmnopqrstuvwxyz" {
			f.EachPage("Find "+string(letter), func(page int) atlas.Drawn { return p.Find(desk.Find(string(letter)), page) })
		}
		for _, says := range atlaskit.Coming {
			f.Fits("nothing found", p.Find(desk.Find("zzz").Asking(func(string) string { return says }), 0))
		}
	})
}

// FR-004: what About says of the app and its sources ends above Back, with a blank strip between them.
func TestAboutEndsAboveBack(t *testing.T) {
	info, err := screens.NewInfo(screens.Files{
		Manifest: infusica.Manifest, Logo: infusica.Logo, Subtitle: application.Motto, Version: infusica.Version,
		Licence: infusica.Licence, Address: infusica.LicenceAddress, Credits: look.Credits,
	})
	if err != nil {
		t.Fatal(err)
	}
	atlaskit.Over(t, 1, func(f atlaskit.Fit, l surface.Layout, _ int) {
		f.About(leaf.New(l, f.Fonts, info.About, application.Motto, leafkit.Grey).Painter, info.About)
	})
}
