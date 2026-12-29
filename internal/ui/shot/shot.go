// Package shot draws the app's screens as the tablet shows them, one of each in both layouts. They are the
// pictures in the README and on the project site, written by cmd/screenshot; they are also how a change to a
// screen is looked at.
package shot

import (
	"image"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/application/logging"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/surface"
	data "remarkablepro-common/domain/told"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/shots"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/leaf"
	"remarkablepro-common/ui/screens"

	"infusica/internal/application"
	"infusica/internal/ui/look"
)

// Screen is a page by the name of its drawing.
type Screen struct {
	Name string
	At   leaves.Link
}

// All are the screens that were drawn before the app was written.
func All(b *application.Book) []Screen {
	see := func(name, ref string) Screen { return Screen{name, b.Leads(data.Ref(ref))} }
	home := func(name string, s leaves.Subject) Screen { return Screen{name, leaves.At(s, "", "")} }
	return append([]Screen{
		{Name: "front"},
		home("herbs", application.Herbs), see("herb", "herb/basil"), see("short", "herb/lavender"), see("rule", "page/rule"), {"families", leaves.At(application.Herbs, "family", "")}, {"grown", leaves.At(application.Herbs, "grown", "basil")},
		home("spices", application.Spices), see("spice", "spice/nutmeg"),
		home("twonames", application.Names), {"pair", leaves.At(application.Names, "pair", "coriander-leaf+coriander-seed")}, {"kewname", leaves.At(application.Names, "changed", "")},
		home("compare", application.Compare),
		home("blends", application.Blends), see("blend", "blend/garam-masala"), {"opened", leaves.At(application.Blends, "holds", "")}, {"curry", leaves.At(application.Blends, "curry", "")},
		home("chillies", application.Chillies), see("chilli", "chilli/jalapeno"), see("heats", "page/heats"), {"heathow", leaves.At(application.Chillies, "measured", "")}, {"coolhot", leaves.At(application.Chillies, "feel", "")},
		home("science", application.Science), {"smell", leaves.At(application.Science, "smell", "")}, see("molecules", "page/molecules"), see("molecule", "molecule/eugenol"), {"mirror", leaves.At(application.Science, "mirror", "")},
		see("green", "page/green"), see("oilweek", "page/oilweek"), {"inside", leaves.At(application.Science, "inside", "")}, see("fake", "page/fake"), see("theme", "theme/drying-and-keeping"),
		home("world", application.World), see("islands", "page/islands"), see("place", "place/banda-islands"), see("harvest", "page/harvests"), {"crop", leaves.At(application.World, "crop", "cloves")}, {"protected", leaves.At(application.World, "protected", "")},
		home("garden", application.Garden), {"grow", leaves.At(application.Garden, "bed", "basil")}, {"seeds", leaves.At(application.Garden, "seeds", "")},
		home("kitchen", application.Kitchen), see("method", "method/temper"), {"tools", leaves.At(application.Kitchen, "tools", "")}, see("recipes", "page/recipes"), see("recipe", "recipe/rosemary-bread"), see("recipe-oil", "recipe/pesto-i"),
		see("safety", "page/safety"), see("law", "page/law"), see("allergens", "law/allergens-uk"), see("fault", "fault/green-lost"),
		home("history", application.History), see("herb-history", "page/herbs-alone"), see("moment", "moment/the-last-silphium"), see("moment-banda", "moment/the-conquest-of-banda"),
		{"people", leaves.At(application.History, compendium.PeopleView, "")}, see("customs", "page/customs"), see("person", "person/gerard"), see("war-and-slavery", "page/war-and-slavery"),
		home("laboratory", application.Laboratory),
	}, tools()...)
}

// tools are the tools of the laboratory as each first starts.
func tools() (out []Screen) {
	for _, t := range [][2]string{{"shares", "shares"}, {"shares-not", "own-shares"}, {"weigh", "own-weights"}, {"freshdry", "fresh"}, {"spoon", "spoon"}, {"grind", "grind"}, {"heatunits", "units"}, {"hotmix", "hot-with-mild"}, {"oilwater", "oil-and-water"}} {
		out = append(out, Screen{t[0], leaves.At(application.Laboratory, t[1], "")})
	}
	return out
}

// Fresh are the dials as they first start.
type Fresh struct{}

func (Fresh) Read() (application.Settings, error) { return nil, nil }
func (Fresh) Write(application.Settings) error    { return nil }

// Draw draws every screen over what is built in.
func Draw(held application.Held, today func() dates.Date, about screens.About, pictures atlas.Pictures, log logging.Logger) ([]shots.Shot, error) {
	fonts, err := canvas.NewFonts()
	if err != nil {
		return nil, err
	}
	var out []shots.Shot
	book := application.New(held, today)
	painters := look.Painters(fonts, about, pictures)
	for l, p := range map[surface.Layout]*leaf.Painter{surface.Landscape: painters.Landscape, surface.Portrait: painters.Portrait} {
		for _, s := range All(book) {
			out = append(out, shots.Of("infusica", s.Name, l, leaf.Shown(s.Desk(book, log), p, "").Frame))
		}
		out = append(out, shared(Screen{}.Desk(book, log), p, l, about)...)
	}
	return out, nil
}

// Desk is the app with the page of the screen open.
func (s Screen) Desk(book *application.Book, log logging.Logger) *leaves.Desk {
	d := leaves.Open(book, Fresh{}, shots.Nowhere[leaves.Page]{}, &shots.Notebooks{}, log)
	if s.At.Subject != 0 {
		d.Do(leaves.To(s.At))
	}
	return d
}

// shared are the screens that every such app has: Find with what it finds and with nothing, About these
// figures and About.
func shared(d *leaves.Desk, p *leaf.Painter, l surface.Layout, about screens.About) (out []shots.Shot) {
	const some, none = "cur", "zzz"
	quiet := func(string) string { return "" }
	for _, s := range []struct {
		name string
		img  *image.RGBA
	}{
		{"find", p.Find(d.Find(some).Asking(quiet), 0).Frame}, {"find-none", p.Find(d.Find(none).Asking(quiet), 0).Frame},
		{"figures", p.Story(d.Figures(), 0)}, {"about", p.About(about)},
	} {
		out = append(out, shots.Of("infusica", s.name, l, s.img))
	}
	return out
}
