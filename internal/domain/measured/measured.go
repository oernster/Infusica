// Package measured is the tables of the open papers: what was found of what, as printed.
package measured

import (
	"slices"

	"remarkablepro-common/domain/cited"
)

// Cell is a figure as printed. One that is not Known is not in the table or was not detected, which is not none.
type Cell struct {
	Printed, Unit string
	Known         bool
	Value, Spread float64
}

// Row is a row of a table by what it is of.
type Row struct {
	Of    string
	Cells []Cell
}

// Table is a table of a paper: Table says which one, Basis what its figures are parts of.
type Table struct {
	ID, Name, Table, Basis string
	Heads                  []string
	From                   cited.Source
	Rows                   []Row
}

// Cell is that of a row and a head; one that is not known where there is none.
func (t Table) Cell(of, head string) Cell {
	h := slices.Index(t.Heads, head)
	r := slices.IndexFunc(t.Rows, func(r Row) bool { return r.Of == of })
	if h < 0 || r < 0 {
		return Cell{}
	}
	return t.Rows[r].Cells[h]
}

// One is a table of some by its ID; the zero one for none.
func One(of []Table, id string) Table {
	i := slices.IndexFunc(of, func(t Table) bool { return t.ID == id })
	if i < 0 {
		return Table{}
	}
	return of[i]
}

// Oil is how much of a molecule one named oil of a plant held.
type Oil struct {
	Plant, Molecule string
	Value           float64
	Unit, Of        string
	From            cited.Source
}

// Of are the oils of some that hold a molecule, the most first.
func Of(all []Oil, molecule string) (out []Oil) {
	for _, o := range all {
		if o.Molecule == molecule {
			out = append(out, o)
		}
	}
	slices.SortStableFunc(out, func(a, b Oil) int {
		if a.Value > b.Value {
			return -1
		}
		return 1
	})
	return out
}
