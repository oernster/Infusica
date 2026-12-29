// Package heat is how hot chillies were found to be, in Scoville heat units (SHU), what is quoted of them and the two
// reckonings of heat: from the three molecules that burn and of a mixture.
package heat

import (
	"errors"
	"slices"
)

// Sample is one sample that a paper measured: its heat with the spread the paper prints, 0 for none. Low says that
// capsaicin alone was counted, so that the figure is too low; None that the paper found none it could measure.
type Sample struct {
	SHU, Spread    float64
	Of, Paper, How string
	Low, None      bool
}

// Chilli is a name with its samples and the range that is quoted for it, 0 to 0 where none is.
type Chilli struct {
	ID        string
	Samples   []Sample
	Low, High float64
}

// Quoted says that a range is quoted.
func (c Chilli) Quoted() bool { return c.High > 0 }

// Measured says that a paper measured a sample.
func (c Chilli) Measured() bool { return len(c.Samples) > 0 }

// Outside says that a chilli has both and that no sample of it lies within the range quoted.
func (c Chilli) Outside() bool {
	return c.Quoted() && c.Measured() && !slices.ContainsFunc(c.Samples, func(s Sample) bool { return !s.None && s.SHU >= c.Low && s.SHU <= c.High })
}

// One is a chilli of some by its ID; the zero one for none.
func One(of []Chilli, id string) Chilli {
	i := slices.IndexFunc(of, func(c Chilli) bool { return c.ID == id })
	if i < 0 {
		return Chilli{}
	}
	return of[i]
}

// The factors of the paper whose table the tool uses: units of heat for a millionth part of each molecule.
const (
	Strong = 16.1 // capsaicin and dihydrocapsaicin
	Weak   = 9.3  // nordihydrocapsaicin
	// millionths are how many milligrams of a molecule in a kilogram a milligram in a gram is.
	millionths = 1000
)

// Amounts are milligrams of the three molecules in a gram of the dry fruit.
type Amounts struct{ Capsaicin, Dihydro, Nordihydro float64 }

// Added are the units that each of the three adds.
func (a Amounts) Added() [3]float64 {
	return [3]float64{a.Capsaicin * millionths * Strong, a.Dihydro * millionths * Strong, a.Nordihydro * millionths * Weak}
}

// Units is the heat of all three.
func (a Amounts) Units() float64 {
	of := a.Added()
	return of[0] + of[1] + of[2]
}

// What may be put into a mixture besides a chilli that was measured.
var (
	ErrNotMeasured = errors.New("no paper that we read measured it")
	ErrOtherBurn   = errors.New("it burns by another molecule")
	ErrNothing     = errors.New("nothing is in it")
)

// Part is a part of a mixture.
type Part struct{ Grams, SHU float64 }

// Mixed is the heat of a mixture by the weight of its parts.
func Mixed(of ...Part) (float64, error) {
	all, heat := 0.0, 0.0
	for _, p := range of {
		all += p.Grams
		heat += p.Grams * p.SHU
	}
	if all <= 0 {
		return 0, ErrNothing
	}
	return heat / all, nil
}

// Takes answers whether something may be put into a mixture: other says that it is hot by another molecule than
// that of a chilli.
func Takes(c Chilli, other bool) error {
	if other {
		return ErrOtherBurn
	}
	if !slices.ContainsFunc(c.Samples, func(s Sample) bool { return !s.None }) {
		return ErrNotMeasured
	}
	return nil
}
