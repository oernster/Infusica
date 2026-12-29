package application

import (
	"cmp"
	"slices"
	"strings"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/told"

	"infusica/internal/domain/world"
)

// The lists of recipes besides those of a group.
const (
	withOil   = "oil"
	ofCurry   = "curry"
	ledEach   = 8
	oldSource = "Wikibooks"
)

// led is what else is known of a recipe.
func (b *Book) led(id string) world.Led {
	return b.Led[slices.IndexFunc(b.Led, func(l world.Led) bool { return l.ID == id })]
}

// ledBy are the recipes led by the one sort, those with a photograph of their own dish or things first by their names.
func (b *Book) ledBy(sort string) []*almanac.Recipe {
	out := b.Almanac.Recipes.Where(func(r *almanac.Recipe) bool { return b.led(r.ID).Led == sort })
	slices.SortStableFunc(out, func(x, y *almanac.Recipe) int {
		return cmp.Compare(strings.ToLower(x.Name), strings.ToLower(y.Name))
	})
	return out
}

// groups are the kinds of recipes with how many each has, the most first.
func (b *Book) groups() (names []string, many map[string]int) {
	many = map[string]int{}
	for _, r := range b.Almanac.Recipes.All() {
		if many[r.Group] == 0 {
			names = append(names, r.Group)
		}
		many[r.Group]++
	}
	slices.SortStableFunc(names, func(x, y string) int { return cmp.Compare(many[y], many[x]) })
	return names, many
}

// severals are the kinds of recipes in the plural.
var severals = map[string]string{
	"dry blend": "Dry blends", "paste or sauce": "Pastes and sauces", "salad or dish": "Salads and dishes", "drink": "Drinks", "bake": "Bakes", "mulling mix": "Mulling mixes", "vinegar": "Vinegars", "butter": "Butters",
}

// fromWhere is whose the recipes of a list are; a source that none of them is from is not named.
func fromWhere(of []*almanac.Recipe) string {
	open := 0
	for _, r := range of {
		if strings.HasPrefix(r.Book, oldSource) {
			open++
		}
	}
	var from []string
	if open > 0 {
		from = append(from, count(open, "from the ")+cookbook)
	}
	if old := len(of) - open; old > 0 {
		from = append(from, count(old, "from old public-domain books"))
	}
	return strings.Join(from, "; ") + "."
}

// fromAnywhere is whose all the recipes are.
func (b *Book) fromAnywhere() string {
	return fromWhere(b.Almanac.Recipes.Where(func(*almanac.Recipe) bool { return true }))
}

func (b *Book) recipeRow(r *almanac.Recipe) leaves.Item {
	return leaves.Item{Name: r.Name, Under: r.Group, Act: b.pages.Act(told.Ref(almanac.RecipeSort + "/" + r.ID))}
}

// recipes are the recipes by what leads them or a list of some of them (FR-071).
func (b *Book) recipes(at leaves.Link) (leaves.Leaf, bool) {
	if at.ID != "" {
		return b.someRecipes(at)
	}
	herbs, spices := b.ledBy("herbs"), b.ledBy("spices")
	most := max(len(herbs), len(spices))
	part := leaves.PartOf(most, ledEach, at.From)
	column := func(title string, all []*almanac.Recipe) []leaves.Block {
		rows := leaves.Items{Low: 84}
		for _, r := range cutAt(all, part.Page, ledEach) {
			rows.Rows = append(rows.Rows, b.recipeRow(r))
		}
		return []leaves.Block{bar(title, figure(len(all))), rows}
	}
	names, many := b.groups()
	kinds := leaves.Items{Low: 66, Most: 90}
	for _, n := range names {
		kinds.Rows = append(kinds.Rows, leaves.Item{Name: severals[n], End: figure(many[n]), Act: leaves.To(leaves.At(Kitchen, recipesView, n))})
	}
	half := kinds
	half.Rows, kinds.Rows = kinds.Rows[:len(names)/2], kinds.Rows[len(names)/2:]
	all := kinds
	all.Rows = append(slices.Clone(half.Rows), kinds.Rows...)
	say := says("Every recipe is whole, as its source has it. One that keeps or serves garlic or herbs in oil carries the CDC's warning on its page.")
	left, right, kind := column("Led by herbs", herbs), column("Led by spices", spices), bar("By kind", "")
	return leaves.Leaf{
		Title: "Recipes", Kind: compendium.Sourced, Credit: b.fromAnywhere(), Middle: back(Kitchen), Listing: leaves.Listing{Rows: most, Wide: ledEach, Tall: ledEach},
		Wide: []leaves.Column{{Share: 1, Blocks: left}, {Share: 1, Blocks: right}, {Share: .8, Blocks: []leaves.Block{kind, all, say}}},
		Tall: []leaves.Block{pair(1, left, right), kind, pair(1, []leaves.Block{half}, []leaves.Block{kinds}), say},
		Foot: []leaves.Button{{Label: "Led by", On: true}, way("By kind", Kitchen, kindsView, "")},
	}, true
}

// recipeKinds are the kinds of recipes as a list.
func (b *Book) recipeKinds() leaves.Leaf {
	l := compendium.List{Title: "Recipes by kind", Credit: b.fromAnywhere(), Middle: back(Kitchen), Foot: []leaves.Button{way("Led by", Kitchen, recipesView, ""), {Label: "By kind", On: true}}}
	names, many := b.groups()
	for _, n := range names {
		l.Rows = append(l.Rows, leaves.Item{Name: severals[n], End: count(many[n], "recipes"), Act: leaves.To(leaves.At(Kitchen, recipesView, n))})
	}
	return l.Leaf(0)
}

// someRecipes are those of a kind, those with the warning on oil or those of curry powder.
func (b *Book) someRecipes(at leaves.Link) (leaves.Leaf, bool) {
	l := compendium.List{Title: severals[at.ID], Middle: way("Recipes", Kitchen, recipesView, ""), Foot: []leaves.Button{way("By kind", Kitchen, kindsView, "")}}
	is := func(r *almanac.Recipe) bool { return r.Group == at.ID }
	switch at.ID {
	case withOil:
		l.Title, l.Tall = "Recipes with oil", 15
		l.Foot = []leaves.Button{way("Keeping and safety", Kitchen, safetyView, "")}
		l.Over = []leaves.Block{says("Each of these has garlic or a herb in oil or in ghee: as a paste, a sauce, a dressing or something near it. So it carries the CDC's warning.")}
		is = func(r *almanac.Recipe) bool { return slices.Contains(r.Warns, withOil) }
	case ofCurry:
		l.Title = "Recipes for curry powder"
		l.Middle = way("Five powders", Blends, curryView, "")
		is = func(r *almanac.Recipe) bool { return r.Of == "blend/curry-powder" }
	}
	listed := b.Almanac.Recipes.Where(is)
	l.Credit = fromWhere(listed)
	for _, r := range listed {
		row := b.recipeRow(r)
		row.Under, row.End = r.Book, b.led(r.ID).Led
		l.Rows = append(l.Rows, row)
	}
	return l.Leaf(at.From), len(l.Rows) > 0
}

// recipe is one whole, with the ways to what leads it and to its blend (FR-072, FR-073).
func (b *Book) recipe(id string, from int) (leaves.Leaf, bool) {
	r := b.Almanac.Recipes.One(id)
	if r == nil {
		return leaves.Leaf{}, false
	}
	l := b.led(id)
	var foot []leaves.Button
	for _, e := range l.Uses {
		if b.sortOf(e)+"s" == l.Led {
			foot = append(foot, b.to("", b.refTo(e)))
			if i := slices.IndexFunc(b.driable, func(d string) bool { return d == e }); i >= 0 {
				foot = append(foot, leaves.Button{Label: "Fresh for dried", Act: leaves.To(leaves.At(Laboratory, freshView, ""), leaves.Preset{Dial: herbDial, To: i})})
			}
			break
		}
	}
	if more, can := b.lab.Times(id); can {
		foot = append(foot, more)
	}
	out, has := b.pages.Recipe(id, from, foot...)
	if thing := b.shownBy(r); thing != "" {
		captioned(out.Tall, thing)
		for _, c := range out.Wide {
			captioned(c.Blocks, thing)
		}
	}
	if r.Of != "" {
		out.Foot[0].Label += ", the blend"
	}
	return out, has
}

// shownBy is the thing that the photograph on the page of a recipe is of; empty where it is the dish's own.
func (b *Book) shownBy(r *almanac.Recipe) string {
	for _, t := range slices.Concat(b.either, b.inOrder[blend]) {
		if len(r.Photographs) > 0 && slices.Contains(t.Photographs, r.Photographs[0]) {
			return t.Name
		}
	}
	return ""
}

// captioned gives the photographs among some blocks other words.
func captioned(of []leaves.Block, words string) {
	for i, block := range of {
		switch x := block.(type) {
		case leaves.Shot:
			x.Says = words
			of[i] = x
		case leaves.Split:
			for _, c := range x.Parts {
				captioned(c.Blocks, words)
			}
		}
	}
}
