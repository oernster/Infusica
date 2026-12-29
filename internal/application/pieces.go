package application

import (
	"slices"
	"strconv"
	"strings"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/domain/told"
)

// both are the blocks of a page that has the same in one column of the landscape layout as in the portrait
// one.
func both(of leaves.Leaf, blocks ...leaves.Block) leaves.Leaf {
	of.Wide, of.Tall = []leaves.Column{{Share: 1, Blocks: blocks}}, blocks
	return of
}

// beside is a page of two columns, which the portrait layout has one over the other.
func beside(of leaves.Leaf, share float64, left, right []leaves.Block) leaves.Leaf {
	of.Wide = []leaves.Column{{Share: share, Blocks: left}, {Share: 1, Blocks: right}}
	of.Tall = flat(left, right)
	return of
}

func flat(of ...[]leaves.Block) (out []leaves.Block) {
	for _, b := range of {
		out = append(out, b...)
	}
	return out
}

// pair is two columns within a page.
func pair(share float64, left, right []leaves.Block) leaves.Split {
	return leaves.Split{Parts: []leaves.Column{{Share: share, Blocks: left}, {Share: 1, Blocks: right}}}
}

// says is some words of the app's own, whole.
func says(words ...string) leaves.Say { return leaves.Say{Words: words, Whole: true} }

// briefly names tellers with a paper by its number alone, which the pages of the sources have with the rest; short of
// that a credit would take more than its room.
func briefly(of []cited.Words) string {
	out := make([]cited.Words, len(of))
	for i, w := range of {
		out[i] = cited.Words{Sentences: w.Sentences, From: w.From}
		if at := strings.LastIndex(w.From.Name, "(PMC"); at > 0 {
			out[i].From.Name = "paper " + strings.Trim(w.From.Name[at:], "()")
		}
	}
	return compendium.Tellers(out)
}

// brief is a paper by its writers and its number, "A and others (PMC1)" of "A and others, a journal, 2016 (PMC1)"; any
// other name as it is.
func brief(name string) string {
	who, rest, _ := strings.Cut(name, ", ")
	if at := strings.LastIndex(rest, " ("); at > 0 && strings.Contains(rest[at:], "PMC") {
		if one, other, two := strings.Cut(who, " and "); two && other != "others" {
			who = one + " and another"
		}
		const room, whole = 32, 3 // the last name and "and others" stay as they are
		if names := strings.Fields(who); len(who) > room && len(names) > whole {
			for i := range names[:len(names)-whole] {
				names[i] = string([]rune(names[i])[:1]) + "."
			}
			who = strings.Join(names, " ")
		}
		return who + rest[at:]
	}
	return name
}

func bar(title, right string) leaves.Bar { return leaves.Bar{Title: title, Right: right} }

func figure(n int) string { return strconv.Itoa(n) }

func count(n int, what string) string { return figure(n) + " " + what }

func capital(s string) string { return strings.ToUpper(s[:1]) + s[1:] }

// factOf is a fact of a thing by its name; empty where it has none.
func factOf(t *almanac.Thing, name string) string {
	i := slices.IndexFunc(t.Facts, func(f told.Fact) bool { return f.Name == name })
	if i < 0 {
		return ""
	}
	return t.Facts[i].Value
}

// groupsOf is how many groups some things are of.
func groupsOf(all []*almanac.Thing) int {
	of := map[string]bool{}
	for _, t := range all {
		of[t.Group] = true
	}
	return len(of)
}

// notKnown stands for whatever no source gives (FR-005).
const notKnown = "not known"

// chosen is a button that puts a dial.
func chosen(label, dial string, to int) leaves.Button {
	return leaves.Button{Label: label, Act: leaves.Put(leaves.Preset{Dial: dial, To: to})}
}

// upTo is a dial from 0 to a last one, by steps of one.
func upTo(last int) dials.Dial {
	return dials.Dial{Most: last, Per: 1, Taps: [][2]int{{max(last, 1), 1}}}
}
