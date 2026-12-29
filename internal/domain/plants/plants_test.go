package plants

import (
	"slices"
	"testing"
)

var some = New([]Plant{
	{ID: "coriander-leaf", Asked: "Coriandrum sativum", Accepted: "Coriandrum sativum", Family: "Apiaceae", Home: []string{"IL"}, HomeAreas: 3},
	{ID: "coriander-seed", Asked: "Coriandrum sativum", Accepted: "Coriandrum sativum", Family: "Apiaceae", Brought: []string{"IN"}, HomeAreas: 3},
	{ID: "curry-leaf", Asked: "Murraya koenigii", Accepted: "Bergera koenigii", Family: "Rutaceae", HomeAreas: 1},
	{ID: "peppermint", Asked: "Mentha × piperita", Family: "Lamiaceae"},
	{ID: "sage", Asked: "Salvia officinalis", Accepted: "Salvia officinalis", Family: "Lamiaceae", HomeAreas: 9},
	{ID: "stone-flower"},
})

// FR-026, FR-028: two names, no wild home and nothing to put on a map.
func TestAPlant(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		id                        string
		renamed, homeless, mapped bool
	}{{"coriander-leaf", false, false, true}, {"coriander-seed", false, false, true}, {"curry-leaf", true, false, false}, {"peppermint", false, true, false}, {"stone-flower", false, false, false}, {"none", false, false, false}} {
		if p := some.One(c.id); p.Renamed() != c.renamed || p.Homeless() != c.homeless || p.Mapped() != c.mapped {
			t.Errorf("%s: renamed %v, homeless %v, mapped %v", c.id, p.Renamed(), p.Homeless(), p.Mapped())
		}
	}
	if len(some.All()) != 6 {
		t.Errorf("%d plants", len(some.All()))
	}
}

// FR-027: the families by how many entries they hold and then by name, herbs and spices counted apart.
func TestFamilies(t *testing.T) {
	t.Parallel()
	got := some.Families(func(id string) bool { return id != "coriander-seed" })
	if want := []Family{{"Apiaceae", 1, 1}, {"Lamiaceae", 2, 0}, {"Rutaceae", 1, 0}}; !slices.Equal(got, want) {
		t.Errorf("%v, not %v", got, want)
	}
}

// FR-030: two entries of one accepted name are a pair; two without one are none.
func TestTwins(t *testing.T) {
	t.Parallel()
	if got := some.Twins(); !slices.Equal(got, [][2]string{{"coriander-leaf", "coriander-seed"}}) {
		t.Errorf("the pairs are %v", got)
	}
}
