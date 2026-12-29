package application_test

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/leaves"

	"infusica/testkit"
)

// FR-004: each subject says what it holds, what it leaves out and when its sources were read, then names them with
// their licences; no count claims to be all there is.
func TestAboutTheseFigures(t *testing.T) {
	t.Parallel()
	b := testkit.Book()
	var all []string
	for s := range b.Subjects() {
		of := b.Behind(leaves.Subject(s + 1))
		if len(of) < 3 || !strings.Contains(of[1], "Left out") || !strings.Contains(of[1], "read in December 2026") {
			t.Errorf("%s: %q", b.Subjects()[s], of)
		}
		all = append(all, of...)
	}
	for _, says := range []string{"84 herbs", "89 spices", "54 blends", "37 names", "64 molecules", "56 places and the 9 rows", "103 recipes", "110 moments, 25 people and 34 customs", "10 plants"} {
		if !slices.ContainsFunc(all, func(w string) bool { return strings.Contains(w, says) }) {
			t.Errorf("nothing says %q", says)
		}
	}
	whole := regexp.MustCompile(`(?i)\b(every|all) (herb|spice|blend|chill|molecule|recipe)`)
	for _, w := range all {
		if whole.MatchString(w) {
			t.Errorf("it claims to have all there is: %q", w)
		}
	}
}
