package blends

import (
	"slices"
	"testing"
)

var some = []Blend{
	{ID: "green", Holds: []string{"parsley", "garlic", "chilli"}},
	{ID: "red", Holds: []string{"chilli", "garlic", "cumin"}},
	{ID: "plain", Holds: []string{"cumin"}},
}

func names(of []Blend) (out []string) {
	for _, b := range of {
		out = append(out, b.ID)
	}
	return out
}

// FR-032, FR-034: the blends that all of some entries go into.
func TestWith(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		of   []string
		want []string
	}{{[]string{"garlic"}, []string{"green", "red"}}, {[]string{"garlic", "cumin"}, []string{"red"}}, {[]string{"parsley", "cumin"}, nil}} {
		if got := names(With(some, c.of...)); !slices.Equal(got, c.want) {
			t.Errorf("%v go into %v, not %v", c.of, got, c.want)
		}
	}
}

// FR-035: the blends like one share enough with it, that with the most first; it is not like itself.
func TestLike(t *testing.T) {
	t.Parallel()
	if got := names(Like(some, some[1], 1)); !slices.Equal(got, []string{"green", "plain"}) {
		t.Errorf("like the red one are %v", got)
	}
	if got := names(Like(some, some[1], 2)); !slices.Equal(got, []string{"green"}) {
		t.Errorf("with two in common: %v", got)
	}
}

// FR-036: what goes into the most blends stands first, what goes into as many in the order it is met.
func TestUses(t *testing.T) {
	t.Parallel()
	want := []Use{{"garlic", 2}, {"chilli", 2}, {"cumin", 2}, {"parsley", 1}}
	if got := Uses(some); !slices.Equal(got, want) {
		t.Errorf("%v, not %v", got, want)
	}
}
