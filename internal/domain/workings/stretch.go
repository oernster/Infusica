package workings

import (
	"cmp"
	"math"
	"slices"
)

// Finest is how many steps a percent has that shares are stretched to.
const Finest = 100

// Stretched are some shares made larger or smaller alike until they make a whole, each to a hundredth of a percent. What
// rounding would leave over goes to those that it cuts the most, so that their sum is a whole and no less.
func Stretched(shares []float64) ([]float64, error) {
	of, err := Shares(shares)
	if err != nil {
		return nil, err
	}
	left := whole * Finest
	order := make([]int, len(of))
	out := make([]float64, len(of))
	for i, s := range of {
		order[i] = i
		out[i] = math.Floor(s * Finest)
		left -= int(out[i])
	}
	slices.SortStableFunc(order, func(i, j int) int { return cmp.Compare(of[j]*Finest-out[j], of[i]*Finest-out[i]) })
	for _, i := range order[:left] {
		out[i]++
	}
	for i := range out {
		out[i] /= Finest
	}
	return out, nil
}
