package growing

import (
	"strconv"
	"strings"
)

// How many centimetres a foot and an inch have.
const (
	Foot = 30.48
	Inch = 2.54
)

// Tall is a height as a book prints it in feet or inches, in centimetres: its least and its most. It is false for words
// without a unit.
func Tall(printed string) (least, most float64, known bool) {
	unit, half := 0.0, "½"
	var of []float64
	for _, w := range strings.Fields(printed) {
		v, err := strconv.ParseFloat(strings.TrimSuffix(w, half), 64)
		switch {
		case strings.HasPrefix(w, "inch"):
			unit = Inch
		case w == "foot" || w == "feet":
			unit = Foot
		case w == "a" && len(of) == 0:
			of = append(of, 1)
		case err == nil && strings.HasSuffix(w, half):
			of = append(of, v+.5)
		case err == nil:
			of = append(of, v)
		}
		if unit > 0 {
			break
		}
	}
	if unit == 0 || len(of) == 0 {
		return 0, 0, false
	}
	return of[0] * unit, of[len(of)-1] * unit, true
}

// Middle is what lies half way between the least and the most of a figure; false for none.
func Middle(of []float64) (float64, bool) {
	if len(of) == 0 {
		return 0, false
	}
	return (of[0] + of[len(of)-1]) / 2, true
}
