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
	see := func(name, ref string) Screen { return Screen{Name: name, At: b.Leads(data.Ref(ref))} }
	home := func(name string, s leaves.Subject) Screen { return Screen{Name: name, At: leaves.At(s, "", "")} }
	return append([]Screen{
		{Name: "front"},
		home("herbs", application.Herbs), see("herb", "herb/basil"), see("short", "herb/lavender"), see("rule", "page/rule"), {Name: "families", At: leaves.At(application.Herbs, "family", "")}, {Name: "grown", At: leaves.At(application.Herbs, "grown", "basil")},
		home("spices", application.Spices), see("spice", "spice/nutmeg"),
		home("twonames", application.Names), {Name: "pair", At: leaves.At(application.Names, "pair", "coriander-leaf+coriander-seed")}, {Name: "kewname", At: leaves.At(application.Names, "changed", "")},
		home("compare", application.Compare),
		home("blends", application.Blends), see("blend", "blend/garam-masala"), {Name: "opened", At: leaves.At(application.Blends, "holds", "")}, {Name: "curry", At: leaves.At(application.Blends, "curry", "")},
		home("chillies", application.Chillies), see("chilli", "chilli/jalapeno"), see("heats", "page/heats"), {Name: "heathow", At: leaves.At(application.Chillies, "measured", "")}, {Name: "coolhot", At: leaves.At(application.Chillies, "feel", "")},
		home("science", application.Science), {Name: "smell", At: leaves.At(application.Science, "smell", "")}, see("molecules", "page/molecules"), see("molecule", "molecule/eugenol"), {Name: "mirror", At: leaves.At(application.Science, "mirror", "")},
		see("green", "page/green"), see("oilweek", "page/oilweek"), {Name: "inside", At: leaves.At(application.Science, "inside", "")}, see("fake", "page/fake"), see("theme", "theme/drying-and-keeping"),
		home("world", application.World), see("islands", "page/islands"), see("place", "place/banda-islands"), see("harvest", "page/harvests"), {Name: "crop", At: leaves.At(application.World, "crop", "cloves")}, {Name: "protected", At: leaves.At(application.World, "protected", "")},
		home("garden", application.Garden), {Name: "grow", At: leaves.At(application.Garden, "bed", "basil")}, {Name: "seeds", At: leaves.At(application.Garden, "seeds", "")},
		home("kitchen", application.Kitchen), see("method", "method/temper"), {Name: "tools", At: leaves.At(application.Kitchen, "tools", "")}, see("recipes", "page/recipes"), see("recipe", "recipe/rosemary-bread"), see("recipe-oil", "recipe/pesto-i"),
		see("safety", "page/safety"), see("law", "page/law"), see("allergens", "law/allergens-uk"), see("fault", "fault/green-lost"),
		home("history", application.History), see("herb-history", "page/herbs-alone"), see("moment", "moment/the-last-silphium"), see("moment-banda", "moment/the-conquest-of-banda"),
		{Name: "people", At: leaves.At(application.History, compendium.PeopleView, "")}, see("customs", "page/customs"), see("person", "person/gerard"), see("war-and-slavery", "page/war-and-slavery"),
		home("laboratory", application.Laboratory),
	}, tools()...)
}

// tools are the tools of the laboratory as each first starts.
func tools() (out []Screen) {
	for _, t := range [][2]string{{"shares", "shares"}, {"shares-not", "own-shares"}, {"weigh", "own-weights"}, {"freshdry", "fresh"}, {"spoon", "spoon"}, {"grind", "grind"}, {"heatunits", "units"}, {"hotmix", "hot-with-mild"}, {"oilwater", "oil-and-water"}} {
		out = append(out, Screen{Name: t[0], At: leaves.At(application.Laboratory, t[1], "")})
	}
	return out
}

// Fresh are the dials as they first start.
type Fresh struct{}

func (Fresh) Read() (application.Settings, error) { return nil, nil }
func (Fresh) Write(application.Settings) error    { return nil }

// Draw draws the screens that are wanted over what is built in, all of them where wants is nil. What a picture had no
// room for is told to the log.
func Draw(held application.Held, today func() dates.Date, about screens.About, pictures atlas.Pictures, log logging.Logger, wants func(name string) bool) ([]shots.Shot, error) {
	fonts, err := canvas.NewFonts()
	if err != nil {
		return nil, err
	}
	book := application.New(held, Unwritten(today, log))
	var out []shots.Shot
	painters := look.Painters(fonts, about, pictures)
	for l, p := range map[surface.Layout]*leaf.Painter{surface.Landscape: painters.Landscape, surface.Portrait: painters.Portrait} {
		draw := func(name string, frame func() *image.RGBA) {
			if wants == nil || wants(name) {
				out = append(out, shots.Of("infusica", name, l, frame()))
			}
		}
		page := func(s Screen, over *application.Book) {
			draw(s.Name, func() *image.RGBA {
				d := leaf.Shown(s.Desk(over, log), p, "")
				if len(d.Cut) > 0 {
					log.Printf("%s, %s: no room for %q", s.Name, l, d.Cut)
				}
				return d.Frame
			})
		}
		for _, s := range All(book) {
			page(s, book)
		}
		for _, o := range Mine(held, log) {
			page(Screen{Name: o.Name, At: o.At}, o.Book)
		}
		for name, frame := range shared(Screen{}.Desk(book, log), p, about) {
			draw(name, frame)
		}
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
func shared(d *leaves.Desk, p *leaf.Painter, about screens.About) map[string]func() *image.RGBA {
	const some, none = "cur", "zzz"
	quiet := func(string) string { return "" }
	return map[string]func() *image.RGBA{
		"find": func() *image.RGBA { return p.Find(d.Find(some).Asking(quiet), 0).Frame }, "find-none": func() *image.RGBA { return p.Find(d.Find(none).Asking(quiet), 0).Frame },
		"figures": func() *image.RGBA { return p.Story(d.Figures(), 0) }, "about": func() *image.RGBA { return p.About(about) },
	}
}
