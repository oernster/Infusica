package measured

import "testing"

// FR-005, FR-055: a figure is that of its row and its head; one that is not there is not known, never none.
func TestATable(t *testing.T) {
	t.Parallel()
	one := Table{ID: "a", Heads: []string{"fresh", "dried"}, Rows: []Row{{Of: "basil", Cells: []Cell{{Known: true, Value: 3}, {Printed: "nd"}}}}}
	if c := one.Cell("basil", "fresh"); !c.Known || c.Value != 3 {
		t.Errorf("fresh basil has %+v", c)
	}
	for _, at := range [][2]string{{"basil", "dried"}, {"basil", "none"}, {"none", "fresh"}} {
		if c := one.Cell(at[0], at[1]); c.Known {
			t.Errorf("%v has %+v", at, c)
		}
	}
	if One([]Table{one}, "a").ID != "a" || One([]Table{one}, "b").ID != "" {
		t.Error("a table is not found by its ID")
	}
}

// FR-050: the oils that hold a molecule, that with the most first.
func TestOils(t *testing.T) {
	t.Parallel()
	all := []Oil{{Plant: "basil", Molecule: "eugenol", Value: 4}, {Plant: "thyme", Molecule: "thymol", Value: 40}, {Plant: "clove", Molecule: "eugenol", Value: 87}, {Plant: "bay", Molecule: "eugenol", Value: 1}}
	of := Of(all, "eugenol")
	if len(of) != 3 || of[0].Plant != "clove" || of[1].Plant != "basil" || of[2].Plant != "bay" {
		t.Errorf("eugenol is in %+v", of)
	}
}
