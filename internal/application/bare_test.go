package application_test

import (
	"strings"
	"testing"

	"remarkablepro-common/application/leaves"

	"infusica/internal/application"
	"infusica/testkit"
)

// bare is a page of a book from whose data something was taken away.
func bare(t *testing.T, at leaves.Link, take func(*application.Held), lacking ...string) {
	t.Helper()
	lacks(t, changed(t, take, at), lacking...)
}

// FR-005, FR-020: what the data lacks is left out of a page and does no harm.
func TestWhatIsLacking(t *testing.T) {
	t.Parallel()
	bare(t, leads("blend/zaatar"), func(h *application.Held) { h.Blends = nil }, "What the sources put in it")
	bare(t, at(application.Blends, "curry"), func(h *application.Held) { h.Amounts = nil })
	noShots := func(h *application.Held) {
		for _, sort := range []string{"herb", "spice", "chilli"} {
			for _, id := range ids(sort) {
				h.Almanac.Of(sort).One(id).Photographs = nil
			}
		}
	}
	bare(t, at(application.Laboratory, "units"), noShots, "Hutson")
	h := testkit.Fresh()
	noShots(&h)
	front := application.New(h, testkit.Keeps(testkit.Now)).Front()
	if front.Name != "" || front.Second.Name != "" || !strings.Contains(front.Heading, "of the day") {
		t.Errorf("without photographs the day is %q and %q", front.Name, front.Second.Name)
	}
	if _, has := testkit.Book().Leaf(leaves.At(application.Compare, "blends", "none"), nil); has {
		t.Error("there is a page of the blends of nothing")
	}
}

// FR-057: the heights and the grains stand in one row where the page is wide, in two where it is not.
func TestDrawingsTurn(t *testing.T) {
	t.Parallel()
	width := func(s string, px int, _ leaves.Looks) float64 { return float64(len(s)*px) / 2 }
	drawn := func(at leaves.Link, w, h float64) (marks int) {
		of, _ := testkit.Book().Leaf(at, nil)
		for _, c := range of.Wide {
			for _, b := range c.Blocks {
				if d, is := b.(leaves.Draw); is {
					marks += len(d.What(leaves.Room{W: w, H: h, Width: width}))
				}
			}
		}
		return marks
	}
	for _, at := range []leaves.Link{at(application.Garden, ""), at(application.Laboratory, "hot-with-mild")} {
		if wide, narrow := drawn(at, 2000, 600), drawn(at, 900, 900); wide == 0 || narrow == 0 {
			t.Errorf("%v draws %d marks where it is wide and %d where it is narrow", at, wide, narrow)
		}
	}
}
