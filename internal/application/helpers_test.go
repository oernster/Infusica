package application_test

import (
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/domain/told"
	"remarkablepro-common/testkit/leafkit"

	"infusica/internal/application"
	"infusica/testkit"
)

func at(s leaves.Subject, view string) leaves.Link { return leaves.At(s, view, "") }

// with is the dials with some of them put, each settled as a tap would.
func with(puts ...leaves.Preset) dials.Set {
	b, set := testkit.Book(), dials.Set{}
	for _, p := range puts {
		set = b.Settled(b.Rack().With(set, p.Dial, p.To), p.Dial)
	}
	return set
}

// page is one of the app's own with some dials put.
func page(t *testing.T, at leaves.Link, puts ...leaves.Preset) leafkit.Page {
	t.Helper()
	of, has := testkit.Book().Leaf(at, with(puts...))
	if !has {
		t.Fatalf("there is no page at %v", at)
	}
	return leafkit.Of(of)
}

// see is the page that a name in the data leads to.
func see(t *testing.T, ref string) leafkit.Page {
	t.Helper()
	return page(t, leads(ref))
}

func leads(ref string) leaves.Link { return testkit.Book().Leads(told.Ref(ref)) }

// holds says which of some words a page has not.
func holds(t *testing.T, p leafkit.Page, want ...string) {
	t.Helper()
	said := p.Says()
	for _, w := range want {
		if !strings.Contains(said, w) {
			t.Errorf("%q is not in: %.900s", w, said)
		}
	}
}

func lacks(t *testing.T, p leafkit.Page, never ...string) {
	t.Helper()
	for _, w := range never {
		if strings.Contains(p.Says(), w) {
			t.Errorf("%q is on the page: %.900s", w, p.Says())
		}
	}
}

// goes says which of some things a page has no way to.
func goes(t *testing.T, p leafkit.Page, to ...string) {
	t.Helper()
	for _, ref := range to {
		if link := leads(ref); link.Subject == 0 {
			t.Errorf("%s is nowhere", ref)
		} else {
			reaches(t, p, link)
		}
	}
}

// reaches says which of some places a page has no way to.
func reaches(t *testing.T, p leafkit.Page, to ...leaves.Link) {
	t.Helper()
	for _, link := range to {
		if !slices.ContainsFunc(p.Acts, func(a leaves.Act) bool { return a.Kind == leaves.Goes && a.Link == link }) {
			t.Errorf("no way to %v from: %.300s", link, p.Says())
		}
	}
}

// ids are the IDs of the things of a sort.
func ids(sort string) (out []string) {
	for _, one := range testkit.Held().Almanac.Things {
		if one.Sort == sort {
			out = append(out, one.ID)
		}
	}
	return out
}

// every is each part of a list, page by page.
func every(t *testing.T, at leaves.Link) (out []leafkit.Page) {
	t.Helper()
	for {
		of, has := testkit.Book().Leaf(at, nil)
		if !has {
			t.Fatalf("there is no page at %v", at)
		}
		out = append(out, leafkit.Of(of))
		if of.Listing.Tall == 0 || at.From+of.Listing.Tall >= of.Listing.Rows {
			return out
		}
		at.From += of.Listing.Tall
	}
}

// ways is how many places of a sort of page the pages of a list lead to, each counted once.
func ways(pages []leafkit.Page, view string) map[string]int {
	out := map[string]int{}
	for _, p := range pages {
		on := map[string]bool{}
		for _, a := range p.Acts {
			if a.Kind == leaves.Goes && a.Link.View == view && !on[a.Link.ID] {
				on[a.Link.ID] = true
				out[a.Link.ID]++
			}
		}
	}
	return out
}

// changed is the page of a book over what is built in with something changed, for what the data has no case of.
func changed(t *testing.T, change func(*application.Held), at leaves.Link) leafkit.Page {
	t.Helper()
	h := testkit.Fresh()
	change(&h)
	of, has := application.New(h, testkit.Keeps(testkit.Now)).Leaf(at, nil)
	if !has {
		t.Fatalf("there is no page at %v", at)
	}
	return leafkit.Of(of)
}

// pressed are the dials after the button of a name on a page.
func pressed(t *testing.T, at leaves.Link, set dials.Set, label string) dials.Set {
	t.Helper()
	b := testkit.Book()
	of, _ := b.Leaf(at, set)
	for _, f := range of.Foot {
		if f.Label == label {
			out := dials.Set{}
			for k, v := range set {
				out[k] = v
			}
			if f.Act.Kind == leaves.Resets {
				for _, d := range f.Act.Dials {
					delete(out, d)
				}
			}
			for _, p := range f.Act.Sets {
				out = b.Settled(b.Rack().With(out, p.Dial, p.To), p.Dial)
			}
			return out
		}
	}
	t.Fatalf("no button is called %q", label)
	return nil
}
