// Command packinfusica holds the data built into the app to its published sources (REQUIREMENTS.md 6) and makes the
// photographs. The lists it reads are the ones built in, in internal/infrastructure/packed/data: it changes
// none of them and says what is wrong. Every answer is kept in build/sources, so a second run asks for nothing:
//
//	go run ./cmd/packinfusica
//	go run ./cmd/packinfusica -only photographs
//	go run ./cmd/packinfusica -kept
package main

import (
	"cmp"
	"regexp"
	"strings"

	"remarkablepro-common/infrastructure/compendium"
	"remarkablepro-common/infrastructure/sources"
	"remarkablepro-common/ui/canvas"

	"infusica/internal/application"
	"infusica/internal/infrastructure/packed"
)

// agent is how the command names itself to the sites it asks.
const agent = "Infusica-research/0.1 (https://paperdev.ink/)"

var heads = sources.Heads{
	Photographs: "# Sources of what is built in\n\n`cmd/packinfusica` writes this file from the data built into Infusica, so the two always agree.\n[NOTICE.md](NOTICE.md) says what each licence covers.\n\n## Photographs and pictures\n\nEach is made to fit the page and is otherwise unchanged; one marked \"cropped\" shows a part of the picture alone.\n\n| What | Picture | Maker | Licence |\n|---|---|---|---|\n",
	Articles:    "\n## Articles of Wikipedia\n\nQuoted sentences, each held to the revision named.\n\n",
	Pages:       "\n## Books, papers, tables and other pages\n\n| Source | Terms |\n|---|---|\n",
	Foot:        "\nThe harvests are those of FAO, FAOSTAT, Production: Crops and livestock products, CC BY 4.0. The outlines of the countries are those of Natural Earth, public domain.\nThe names, families and wild homes of the plants are those of Kew, World Checklist of Vascular Plants, CC BY 3.0; the names in other languages are those of Wikidata, CC0.\nThe water in fresh and dried herbs and the weight of a teaspoon are those of the USDA, FoodData Central, CC0.\nThe protected names are those of the UK register of protected food names, Open Government Licence v3.0.\n",
}

// kept is an address that names a page by another in which its words stand whole.
type kept struct {
	named *regexp.Regexp
	at    string
}

// elsewhere is where the words of an address are: those of a book of Project Gutenberg in its own page, those of a
// scan at the Internet Archive in the text read from it, those of a paper in the text its publisher hands to machines.
var elsewhere = []kept{
	{regexp.MustCompile(`^https://www\.gutenberg\.org/ebooks/(\d+)$`), "https://www.gutenberg.org/cache/epub/${1}/pg${1}.txt"},
	{regexp.MustCompile(`^https://archive\.org/details/([^/]+).*$`), "https://archive.org/download/${1}/${1}_djvu.txt"},
	{regexp.MustCompile(`^https://europepmc\.org/article/PMC/(PMC\d+)$`), "https://www.ebi.ac.uk/europepmc/webservices/rest/${1}/fullTextXML"},
}

func at(address string) (string, error) {
	for _, k := range elsewhere {
		if k.named.MatchString(address) {
			return k.named.ReplaceAllString(address, k.at), nil
		}
	}
	return address, nil
}

// misread says that the text at an address was read from a scan by a machine.
func misread(address string) bool { return strings.HasPrefix(address, "https://archive.org/") }

// broken is a line of a recipe that its book prints in two rows, with the weight between them.
var broken = map[string]string{"Chinese turmeric 4 oz.": "Chinese 4 oz. turmeric"}

// apart is what goes into a recipe as its source has it: what one line of ours has behind a colon are lines of a list
// there or the cells of a table's row.
func apart(lines []string) (out []string) {
	for _, l := range lines {
		head, list, several := strings.Cut(cmp.Or(broken[l], l), ": ")
		out = append(out, head)
		if several {
			out = append(out, strings.Split(list, ", ")...)
		}
	}
	return out
}

// quoted is what of the app is in the words of others.
func quoted(h application.Held) compendium.Quoted {
	for _, r := range h.Almanac.Recipes.All() {
		h.Almanac.Recipes.One(r.ID).Amounts = apart(r.Amounts)
	}
	return compendium.Quoted{
		Of: h.Almanac, Words: packed.Beside(h), Also: packed.Figures(h), Heads: heads, Within: compendium.Photographs,
	}
}

func parts(h application.Held, by sources.Holding) []sources.Part {
	return quoted(h).Parts(by, sources.Reading{At: at, Misread: misread}, canvas.Whole)
}

func main() {
	sources.Command(agent, func(by sources.Holding) ([]sources.Part, error) {
		h, err := packed.Load()
		if err != nil {
			return nil, err
		}
		return parts(h, by), nil
	})
}
