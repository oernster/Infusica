// Package testkit holds what the app's tests share: what is built in, read once, with the day of every test.
// Only test files may import it; the structural guard refuses it anywhere else.
package testkit

import (
	"sync"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/record"
	common "remarkablepro-common/testkit"
	"remarkablepro-common/testkit/leafkit/ledger"

	"infusica/internal/application"
	"infusica/internal/infrastructure/packed"
	"infusica/internal/ui/shot"
)

// Held is what is built in, read once.
var Held = sync.OnceValue(Fresh)

// Fresh is what is built in, read again, for a test that changes it.
func Fresh() application.Held {
	h, err := packed.Load()
	if err != nil {
		panic(err) // a build defect, which packed's own test names
	}
	return h
}

// Today is the day of every test.
var Today = shot.Today

// Now is Today, as the app asks for it.
func Now() dates.Date { return Today }

// Keeps is what a diary with nothing in it works with.
func Keeps(today func() dates.Date) diary.Deps {
	return shot.Unwritten(today, &common.Log{})
}

// Book is the app over what is built in.
var Book = sync.OnceValue(func() *application.Book { return application.New(Held(), Keeps(Now)) })

// Fronts are the front pages of every day until every herb and every spice that has one has been that of a day.
func Fronts() (out []leaves.Front) {
	day := Today
	b := application.New(Held(), Keeps(func() dates.Date { return day }))
	herb, spice := false, false
	for {
		f := b.Front()
		if len(out) > 0 {
			herb, spice = herb || f.Link == out[0].Link, spice || f.Second.Link == out[0].Second.Link
		}
		if herb && spice {
			return out
		}
		out = append(out, f)
		day = day.AddDays(1)
	}
}

// Mine is the app with all that the reader may write in it at hand.
type Mine struct {
	*application.Book
	Store  *ledger.Store
	Copies *ledger.Copies
	Notes  *common.Notebooks[string]
	Log    *common.Log
}

// Wrote is the app over what the reader wrote before.
func Wrote(all ...record.Entry) *Mine { return Opened(&ledger.Store{All: all}) }

// Opened is the app over a store of its own.
func Opened(store *ledger.Store) *Mine {
	m := &Mine{Store: store, Copies: &ledger.Copies{}, Notes: &common.Notebooks[string]{}, Log: &common.Log{}}
	m.Book = application.New(Held(), diary.Deps{Store: store, Books: m.Notes, Copies: m.Copies, Today: Now, Log: m.Log})
	return m
}

// AYear are the entries of a reader who has written things down for a year: those of the pictures.
func AYear() []record.Entry { return shot.Sample() }

// The numbers of some of them: a blend, its first trial and two jars.
const (
	Curry     = shot.Curry
	First     = shot.First
	Cumin     = shot.Cumin
	LemonSalt = shot.LemonSalt
)

// Typed is words that were entered with the keys.
func Typed(s string) ink.Words { return ink.Words{Typed: s} }
