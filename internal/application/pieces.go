package application

import (
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/domain/text"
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

// capital is some words with a capital letter at their head.
var capital = text.Capital

// shortName is a name of the reader's for show within a sentence or on a button, where one of any length has no room. What
// is kept is always the whole of it.
func shortName(name string) string {
	const most = 28 // letters
	fits := func(s string) bool { return utf8.RuneCountInString(s) <= most }
	if out := text.FitWords(name, fits); out != text.Ellipsis {
		return out
	}
	return string([]rune(name)[:most]) + text.Ellipsis // one word longer than that
}

// fewOf are some names in a sentence, the first few of many: so many words at most, the last of them says how many more.
func fewOf(names []string, most int) string {
	if len(names) > most {
		names = append(slices.Clone(names[:most-1]), count(len(names)-most+1, "more"))
	}
	return leaves.Joined(names)
}

// small is a name with a small letter at its head; one that is written in capitals stays so.
func small(name string) string {
	first, size := utf8.DecodeRuneInString(name)
	if next, _ := utf8.DecodeRuneInString(name[size:]); unicode.IsUpper(next) {
		return name
	}
	return strings.ToLower(string(first)) + name[size:]
}

// within are names of the reader's within a sentence: short, with a small letter at the head of each.
func within(names []string) string {
	const most = 4
	all := make([]string, len(names))
	for i, n := range names {
		all[i] = shortName(small(n))
	}
	return fewOf(all, most)
}

// stopped is the end of a sentence with its full stop; a name that was cut short ends in dots of its own.
func stopped(s string) string {
	if strings.HasSuffix(s, text.Ellipsis) {
		return s
	}
	return s + "."
}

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
