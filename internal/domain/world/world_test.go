package world

import (
	"testing"

	"remarkablepro-common/domain/harvests"
)

// FR-065, FR-066: the last year of a harvest and its largest figure.
func TestACrop(t *testing.T) {
	t.Parallel()
	c := Crop{World: harvests.Series{Years: []int{2022, 2023, 2024}, Values: []float64{5, 9, 7}}}
	if c.Last() != 2024 || Most(c.World) != 9 {
		t.Errorf("the last year is %d and the most is %v", c.Last(), Most(c.World))
	}
}

// FR-074: the day of an authority's page, empty for one that bears none.
func TestADay(t *testing.T) {
	t.Parallel()
	l := Laws{Days: [][2]string{{"oil", "26 February 2026"}}}
	if l.Day("oil") != "26 February 2026" || l.Day("none") != "" {
		t.Errorf("the days are %q and %q", l.Day("oil"), l.Day("none"))
	}
}
