// Package workings is the arithmetic of the laboratory. Each reckoning refuses what it has no answer for.
package workings

import (
	"errors"
	"math"
)

// What is refused.
var (
	ErrNothing  = errors.New("there is nothing to share out")
	ErrNotWhole = errors.New("the shares do not make a whole")
	ErrWater    = errors.New("the water is not between none and all of it")
	ErrWidth    = errors.New("the width is not above 0")
)

const (
	whole = 100
	// Near is how far from 100 some shares may be, in percent, for they are rounded.
	Near = .05
)

func sum(of []float64) (all float64) {
	for _, v := range of {
		all += v
	}
	return all
}

// Shares are what each weight is of them all, in percent.
func Shares(grams []float64) ([]float64, error) {
	all := sum(grams)
	if all <= 0 {
		return nil, ErrNothing
	}
	out := make([]float64, len(grams))
	for i, g := range grams {
		out[i] = whole * g / all
	}
	return out, nil
}

// Missing is what some shares lack of a whole, in percent; below 0 for what is too much. It is 0 for what
// rounding leaves.
func Missing(shares []float64) float64 {
	const slack = 1e-9 // of the sum itself
	if off := whole - sum(shares); math.Abs(off) > Near+slack {
		return off
	}
	return 0
}

// Weighed are the weights for a total by shares that make a whole.
func Weighed(shares []float64, total float64) ([]float64, error) {
	if Missing(shares) != 0 {
		return nil, ErrNotWhole
	}
	out := make([]float64, len(shares))
	for i, s := range shares {
		out[i] = total * s / whole
	}
	return out, nil
}

// Fresh is how many grams of the fresh plant hold as much dry matter as a gram of the dried one, by the water of
// each in percent.
func Fresh(waterFresh, waterDried float64) (float64, error) {
	for _, w := range []float64{waterFresh, waterDried} {
		if w < 0 || w >= whole {
			return 0, ErrWater
		}
	}
	return (whole - waterDried) / (whole - waterFresh), nil
}

// Surface is the skin of a ball for each cubic millimetre of it, by its width in millimetres.
func Surface(wide float64) (float64, error) {
	const ofBall = 6 // π d² over π d³ ÷ 6
	if wide <= 0 {
		return 0, ErrWidth
	}
	return ofBall / wide, nil
}

// Ground is a ball cut into smaller ones of one size: how many times as much skin they have and how many they are.
func Ground(from, to float64) (surface, balls float64, err error) {
	if from <= 0 || to <= 0 {
		return 0, 0, ErrWidth
	}
	const solid = 3
	return from / to, math.Pow(from/to, solid), nil
}

// InOil is the part of a molecule that is in the oil once all has settled: logP is the logarithm of how many times as
// much of it a volume of oil holds as the same volume of water.
func InOil(logP, oil, water float64) (float64, error) {
	if oil <= 0 && water <= 0 {
		return 0, ErrNothing
	}
	const ten = 10
	much := math.Pow(ten, logP) * oil
	return much / (much + water), nil
}

// Water is the water in the fresh and in the dried of one herb, by one table of food, in percent.
type Water struct {
	Kind                 string
	Fresh, Dried         float64
	FreshName, DriedName string
}

// Ratio is how many grams of the fresh stand for a gram of the dried; the data has it that both are parts of a whole.
func (w Water) Ratio() float64 {
	r, _ := Fresh(w.Fresh, w.Dried)
	return r
}

// Spoon is what an American teaspoon of a food in one form weighs; Of is the entry it is, empty for none.
type Spoon struct {
	Food, Form, Of string
	Grams          float64
}

// Name is the food with its form.
func (s Spoon) Name() string {
	if s.Form == "" {
		return s.Food
	}
	return s.Food + ", " + s.Form
}

// Line is a line of a recipe with its weight and its share of the blend, 0 for none.
type Line struct {
	Line         string
	Grams, Share float64
}

// Amounts are the weights of a blend's recipe. One that is Whole has every weight; else Without is what has none.
type Amounts struct {
	Recipe  string
	Whole   bool
	Without []string
	Rows    []Line
}
