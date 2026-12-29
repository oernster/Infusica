package blends

import (
	"slices"
	"testing"
)

// The blend that lacks the least comes first; one of which too little is told is left out, as is one that a shelf has
// nothing of.
func TestBlendsBesideAShelf(t *testing.T) {
	t.Parallel()
	of := []Blend{
		{ID: "far", Holds: []string{"a", "x", "y"}},
		{ID: "whole", Holds: []string{"a", "b"}, Unsure: []string{"mint"}},
		{ID: "short", Holds: []string{"a", "b"}},
		{ID: "near", Holds: []string{"a", "b", "c", "x"}},
		{ID: "none", Holds: []string{"x", "y", "z"}},
		{ID: "kind", Holds: []string{"a", "b", "c"}, Unsure: []string{"cinnamon"}},
		{ID: "larger", Holds: []string{"a", "b", "c", "a"}},
	}
	on := func(names ...string) func(string) bool {
		return func(n string) bool { return slices.Contains(names, n) }
	}
	got := Beside(of, 3, on("a", "b", "c"), on("mint"))
	var ids []string
	for _, w := range got {
		ids = append(ids, w.ID)
		if len(w.Has)+len(w.Lacks) != w.Named() {
			t.Errorf("%s: %v and %v are not all of it", w.ID, w.Has, w.Lacks)
		}
	}
	if !slices.Equal(ids, []string{"larger", "whole", "near", "kind", "far"}) {
		t.Errorf("in order: %v", ids)
	}
	if !slices.Equal(got[3].Lacks, []string{"cinnamon"}) {
		t.Errorf("the kind lacks %v", got[3].Lacks)
	}
}
