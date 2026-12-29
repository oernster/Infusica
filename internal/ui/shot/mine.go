package shot

import (
	"errors"
	"slices"
	"strconv"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/application/logging"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/record"
	"remarkablepro-common/ui/atlas/shots"

	"infusica/internal/application"
)

// ownNames is what the names of the pictures of My herbs and spices begin with; copiesIn is the folder that copies are
// said to be in.
const (
	ownNames = "mine-"
	copiesIn = "/home/root/infusica-journal"
)

// Own is a page of My herbs and spices with the app as it stands then.
type Own struct {
	Name string
	Book *application.Book
	At   leaves.Link
}

// Unwritten is a diary with nothing in it yet.
func Unwritten(today func() dates.Date, log logging.Logger) diary.Deps {
	return diary.Deps{Store: &shots.Entries{}, Books: &shots.Notebooks{}, Copies: &shots.Copies{In: copiesIn}, Today: today, Log: log}
}

// taps does what stands under some labels at the foot of a page, one after another; a picture of a label that is not
// there would be of another page, so that it panics.
func (o Own) taps(labels ...string) Own {
	for _, label := range labels {
		of, _ := o.Book.Leaf(o.At, nil)
		i := slices.IndexFunc(of.Foot, func(b leaves.Button) bool { return b.Label == label })
		if i < 0 {
			panic("no " + label + " on " + of.Title)
		}
		if act := of.Foot[i].Act; act.Do != nil {
			o.At = act.Do()
		} else {
			o.At = act.Link
		}
	}
	return o
}

// Mine are the pages of My herbs and spices: those that were drawn before they were built, then the rest.
func Mine(held application.Held, log logging.Logger) []Own {
	over := func(store *shots.Entries, copies map[string][]record.Entry) *application.Book {
		keeps := Unwritten(func() dates.Date { return Today }, log)
		keeps.Store, keeps.Copies = store, &shots.Copies{In: copiesIn, Kept: copies}
		return application.New(held, keeps)
	}
	const some = 12 // of the entries are in the copy that is brought in
	bare, kept := over(&shots.Entries{}, nil), over(&shots.Entries{All: Sample()}, nil)
	at := func(view, id, with string) leaves.Link {
		return leaves.Link{Subject: application.Mine, Place: leaves.Place{View: view, ID: id, With: with}}
	}
	page := func(name, view, id, with string) Own { return Own{ownNames + name, kept, at(view, id, with)} }
	of := func(name, view string, no int) Own { return page(name, view, strconv.Itoa(no), "") }
	empty := func(name, view string) Own { return Own{ownNames + name, bare, at(view, "", "")} }
	fresh := func(o Own, copies map[string][]record.Entry, err error) Own { // one that is tapped has a book of its own
		o.Book = over(&shots.Entries{All: Sample(), Err: err}, copies)
		return o
	}
	begun := func(what, view string) Own {
		return Own{ownNames + "new-" + what, over(&shots.Entries{}, nil), at(view, "", "")}.taps("New " + what)
	}
	first, curry := strconv.Itoa(First), strconv.Itoa(Curry)
	return []Own{
		empty("empty", ""), page("home", "", "", ""), page("blends", "mixes", "", ""), of("blend", application.MyBlend, Curry), page("part", diary.LineView, curry, "0"),
		of("trial", application.MyTrial, First), page("shelf", "shelf", "", ""), of("jar", application.MyJar, Cumin), page("pantry", "pantry", "", ""),
		page("year", "year", "", ""), of("garden", application.MyGarden, Basil), of("tasting", application.MyTasting, Tasted), of("words", "marks", Tasted),
		page("side", "side", application.MyBlend, "1,2,4"), of("cost", diary.CostView, Curry), fresh(page("copy", diary.CopyView, "", ""), nil, nil).taps("Write a copy"), of("remove", diary.RemoveView, Curry),
		page("which", "which", curry, "7"), page("held", diary.HeldView, "", ""), page("tastings", "tastings", "", ""), page("trials", "trials", "", ""), page("side-tastings", "side", application.MyTasting, "50,51,52"),
		of("trial-same", application.MyTrial, Second), of("jar-bare", application.MyJar, LemonSalt), of("parts", diary.LinesView, Roast), page("shelf-by-left", "shelf", "", "left"), of("blend-copied", application.MyBlend, Beeton),
		of("blend-by-hand", application.MyBlend, Roast), page("pick", diary.PickView, application.MyBlend, "1,2"), page("scale", diary.ScaleView, curry, "0"), page("price", diary.FigureView, curry, "line/0/price"),
		page("type", diary.TypeView, curry, diary.Name), page("day", diary.DayView, first, "on"), page("what", diary.ChoiceView, strconv.Itoa(Cumin), "what"), page("opened", diary.ChoiceView, strconv.Itoa(Cumin), "opened"),
		fresh(page("coming", diary.CopyView, "", ""), map[string][]record.Entry{"2026-12-01": Sample()[:some]}, nil).taps("Bring a copy in"),
		fresh(page("not-saved", application.MyBlend, curry, ""), nil, errors.New("the tablet is full")).taps("Make a trial"),
		empty("no-blends", "mixes"), empty("no-shelf", "shelf"), empty("no-pantry", "pantry"), empty("no-year", "year"), empty("no-tastings", "tastings"),
		begun("blend", "mixes"), begun("jar", "shelf"), begun("entry", "year"), begun("tasting", "tastings"),
	}
}
