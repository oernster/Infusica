package growing

import (
	"math"
	"slices"
	"testing"
)

// FR-058: a plant is there once; each book that has it gives a bed of its own.
func TestTheGarden(t *testing.T) {
	t.Parallel()
	g := Garden{Beds: []Bed{{ID: "basil", Book: "1946"}, {ID: "dill", Book: "1946"}, {ID: "basil", Book: "1912"}}}
	if got := g.Plants(); !slices.Equal(got, []string{"basil", "dill"}) {
		t.Errorf("the plants are %v", got)
	}
	if of := g.Of("basil"); len(of) != 2 || of[0].Book != "1946" || of[1].Book != "1912" {
		t.Errorf("the beds of basil are %+v", of)
	}
	if of := g.Of("none"); of != nil {
		t.Errorf("nothing has the beds %+v", of)
	}
}

// FR-057: heights as the books print them; one without a number or a unit is not drawn.
func TestTall(t *testing.T) {
	t.Parallel()
	const near = 1e-9
	for printed, want := range map[string][2]float64{
		"about 2 feet": {60.96, 60.96}, "4 to 6 feet by 2 feet": {121.92, 182.88}, "8 to 10 inches": {20.32, 25.4}, "1 to 1½ feet": {30.48, 45.72}, "a foot": {30.48, 30.48}, "1 foot": {30.48, 30.48},
	} {
		least, most, known := Tall(printed)
		if !known || math.Abs(least-want[0]) > near || math.Abs(most-want[1]) > near {
			t.Errorf("%q is %v to %v, %v", printed, least, most, known)
		}
	}
	for _, printed := range []string{"", "tall", "2 to 3", "some feet"} {
		if least, most, known := Tall(printed); known || least != 0 || most != 0 {
			t.Errorf("%q is %v to %v", printed, least, most)
		}
	}
}

func TestMiddle(t *testing.T) {
	t.Parallel()
	if v, has := Middle([]float64{30, 40}); !has || v != 35 {
		t.Errorf("half way is %v, %v", v, has)
	}
	if _, has := Middle(nil); has {
		t.Error("nothing has a middle")
	}
}
