// Package world is where herbs and spices come from: places on the map, harvests over the years, names that the law
// protects and the lists that laws give.
package world

import (
	"remarkablepro-common/domain/harvests"
	"remarkablepro-common/domain/told"
)

// Dot is a place on the map. Kind is why it is there.
type Dot struct {
	ID, Kind, Country string
	Lon, Lat          float64
}

// Grower is a country with its harvests.
type Grower struct {
	Name   string
	Series harvests.Series
}

// Crop is a harvest as the FAO counts it, which may be of several spices in one. Item is its name there, Of the entries
// it is of, Top the countries with the most in the last year of all Growers.
type Crop struct {
	ID, Name, Item string
	Of             []told.Ref
	World          harvests.Series
	Growers        int
	Top            []Grower
}

// Last is the last year with a figure for the whole world.
func (c Crop) Last() int { return c.World.Years[len(c.World.Years)-1] }

// Most is the largest figure of a series.
func Most(of harvests.Series) (top float64) {
	for _, v := range of.Values {
		top = max(top, v)
	}
	return top
}

// Protected is a name that the law protects: Of what is protected, Kind of what sort the protection is.
type Protected struct {
	Name, Of, Country, Kind, Since, Address string
	See                                     []told.Ref
}

// Laws are the lists that laws and authorities give: what the United States lets a label call a spice, the allergens the
// United Kingdom has named. Days are the dates the authorities' pages bear, by the warning.
type Laws struct {
	Label, Allergens, UK []string
	Days                 [][2]string
}

// Day is the date on the page a warning is from; empty for none.
func (l Laws) Day(of string) string {
	for _, d := range l.Days {
		if d[0] == of {
			return d[1]
		}
	}
	return ""
}

// Led is what a recipe is led by, herb or spice, with the entries it uses and what else its page says of it. Apart is why one
// that has oil as well as garlic or a herb needs no warning: the two do not stand together.
type Led struct {
	ID, Led string
	Uses    []string
	Note    string
	Facts   [][2]string
	Alcohol bool
	Apart   string
}
