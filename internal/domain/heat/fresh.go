package heat

import "errors"

// ErrWater is for a fresh fruit whose water is not given or is all there is of it.
var ErrWater = errors.New("the water of the fresh fruit is not given")

// Dry is what a gram of the dry fruit holds where a gram of the fresh one holds a, by the water of the fresh in
// percent.
func (a Amounts) Dry(water float64) (Amounts, error) {
	const whole = 100
	if water <= 0 || water >= whole {
		return Amounts{}, ErrWater
	}
	by := whole / (whole - water)
	return Amounts{Capsaicin: a.Capsaicin * by, Dihydro: a.Dihydro * by, Nordihydro: a.Nordihydro * by}, nil
}
