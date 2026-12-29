# Architecture

The requirements live in [REQUIREMENTS.md](REQUIREMENTS.md). The approved screens
are the golden images in `cmd/screenshot/testdata`, one for each layout.
[DECISIONS-TRADEOFFS.md](DECISIONS-TRADEOFFS.md) says what was chosen, over what and at what cost.

## 1. Invariants

| # | Invariant | Enforced by |
|---|---|---|
| I-1 | Dependencies point inwards: `ui → application → domain ← infrastructure`, across this module and the shared one alike | `tests/structural/structural_test.go`, which runs the shared guards (`remarkablepro-common/archtest`) |
| I-2 | The domain imports no I/O, concurrency or randomness package and never reads the wall clock | the same guard |
| I-3 | One home for colours, the shared `ui/theme`; pure hues, black, white and greys only | the same guard; the shared `ui/theme` tests |
| I-4 | No user-specific data in source, tests or docs | the same guard |
| I-5 | No Go file over 400 lines; none in the 381 to 399 band | the same guard |
| I-6 | Every screen draws exactly as its golden image; no word is cut | `cmd/screenshot/main_test.go`, `tests/fit` |
| I-7 | Nothing is fetched until the reader asks for an article | the shared `ui/atlas/loop` tests |
| I-8 | A panic while drawing or beside the loop is a line in the log and a screen that says so; the app goes on | the same tests |
| I-9 | Ink that cannot be saved stays on the page and is said to be unsaved | the shared `ui/writing` tests (`TestInkThatCannotBeSaved`) |
| I-10 | A sentence stands unchanged with its source beside it | `cmd/packinfusica` against the sources themselves; `TestAGoodListPasses` in it |
| I-11 | Whatever names another thing names one that is there | `TestBadDataIsRefused` in `internal/infrastructure/packed` |
| I-12 | The sums of the laboratory hold and each refuses what it has no answer for | `TestTheReferenceCases` in `internal/domain/workings`; `TestUnits` and `TestTakes` in `internal/domain/heat` |
| I-13 | A photograph that is not the one chosen or whose licence does not let it be passed on stops the packing | `TestEachPartFindsItsFault` in `cmd/packinfusica` |
| I-14 | What was measured of a chilli and what is quoted for it are never one figure | `domain/heat` keeps them apart; `TestTheHeatOfChillies` in `internal/application` |
| I-15 | A recipe that keeps or serves garlic or a herb in oil carries the words of the Centers for Disease Control and Prevention; one that has both apart has its reason in the data | `TestTheWarningOnOil` in `internal/application`, which reads every recipe |
| I-16 | Neither herbs nor spices are put first by the app's own choice | `TestHerbsAndSpicesAsEquals` in `internal/application` |
| I-17 | What the reader writes down is kept until the reader deletes it; what cannot be saved stays on the page and is said to be unsaved | the shared `application/diary` tests (`TestDeleting`, `TestASaveThatFails`); `TestEntriesAfterARestart` in the shared `infrastructure/records` |
| I-18 | A trial keeps the blend as it was on the day, the form of each part too | `TestATrialKeepsItsBlend` in `internal/application` |
| I-19 | A name of the reader's is kept whole; it is made shorter for show alone | `TestATrialKeepsItsBlend`, `TestPartsAndJarsKnowOfEachOther` in `internal/application` |
| I-20 | Pages may be drawn at the same time: no drawing keeps anything between two of them | `TestPagesAreDrawnAtOnce` in `tests/fit` |

## 2. Layers

```
internal/domain/
  blends                    what goes into each blend; which blends share it; what each lacks beside a shelf
  growing                   what two old books say of growing: beds, heights, seeds
  heat                      how hot chillies were found to be, what is quoted of them and two reckonings of heat
  measured                  the tables of the open papers, as printed
  own                       the shares of a blend of the reader's, what changed in it since a trial, where in its year a day is
  plants                    the plant behind each entry: its two names, its family, the lands it is wild in
  workings                  the arithmetic of the laboratory
  world                     places, harvests, protected names, the lists that laws give
internal/application        what the app does: Book (the page behind every link and every word it shows), with
                            files for each subject
internal/infrastructure/
  packed                    the data and photographs built in, read and held to itself
internal/ui/
  look                      what the app hands to the shared painters: its size, what About says of its sources
  shot                      one of each kind of screen in both layouts
cmd/infusica                the composition root
cmd/packinfusica            holds the data to its published sources; makes the photographs
cmd/genicon                 the launcher icon, from assets/app-icon.png
cmd/screenshot              writes the screens as pictures; holds the golden images
files.go                    the files built in from the repository's root
appload/                    the AppLoad manifest
testkit/                    what the tests share
tests/fit                   every page in both layouts: nothing cut, every letter drawn, no way that leads nowhere
tests/structural            the shared guards over this tree
tests/speed                 the pages timed, run on the tablet
```

## 3. How it runs

### 3.1 From the sources to the tablet

The lists are kept in `packed/data`. `cmd/packinfusica` holds every sentence in them to its source, at
the version recorded beside it; it makes the photographs and SOURCES.md. The app reads what is built in
once, at its start; `packed.Load` refuses data that points at something Infusica does not hold. The outlines of the
countries are the shared module's.

### 3.2 A page is data

Infusica draws nothing itself. `application.Book` answers a `leaves.Leaf` for each place in the app: a title,
what stands behind the page, its credit, its blocks for each layout and the ways that lead on. The shared `ui/leaf`
measures the blocks, shares the room between them and draws them. What does not fit, a letter the fonts lack and a
word cut short are all told by the painter, so `tests/fit` can hold every page to its place.

### 3.3 A subject

`application/book.go` names the subjects and sends a link to the one it belongs to; `rooms.go` names the pages that are of no one
thing; `front.go` holds the front page with its herb and its spice of the day. The pages of a moment, a person, a recipe and a list are those of the
shared `application/compendium`; the files of `application` add the pages that only Infusica has, such as `shelf.go`,
`hotness.go`, `islands.go` and `garden.go`. `finds.go` says what Find finds and by which names; `behind.go` what About these figures says.

### 3.4 One plant, two entries

An entry is what a cook takes in the hand: coriander leaf and coriander seed are two. The plant is a record of its own in `domain/plants`, which knows
the name Kew accepts, the one books still print and the lands. Two entries with one accepted name are a pair; the pages of
Two names and of Compare are laid out from that.

### 3.5 The laboratory

The settings are the shared `domain/dials`. `application/weighing.go`, `spoons.go`, `pan.go` and `laboratory.go` lay the tools out; each
reckoning is a function of `domain/workings` or `domain/heat` that answers a figure or says that it has none. What is refused
is told in words on the page.

### 3.6 My herbs and spices

What the reader writes down is a `record.Entry` of the shared module: a kind, a number never given again, its fields and its parts. `application/mine.go` says
which kinds Infusica keeps, a blend, a trial, a jar, a day in the garden and a tasting, with the fields of each; the shared `application/diary` writes, changes, deletes and copies them.
The pages that only Infusica has are in files of their own: `myhome.go`, `myblend.go`, `mytrial.go`, `mycost.go`, `myshelf.go`, `mypantry.go`, `mygarden.go` and `mytasting.go`, with `jars.go`
and `bars.go` for what they draw.

A trial takes the parts of its blend with it, so a later change of the blend leaves it alone. Whether a jar has what a blend asks for goes by its name alone; a jar with a name that has no
page is told on the page and counted for nothing. A tap that changes an entry is a `leaves.Write`; one that only leads on is a `leaves.To`, so the walk through every page changes nothing.

### 3.7 The loop

One goroutine, the shared `ui/atlas/loop`, owns the desk and the screen. A page records the
places on it that answer a tap as it draws them, so what is drawn and what answers cannot
differ. An act on a page is a link to another place, a setting changed or both; no subject has code of its own for a tap.

### 3.8 What is kept

| File | Holds |
|---|---|
| `~/.config/infusica/state.json` | the bookmarks, the order of the notes, the pens as they were last left |
| `~/.config/infusica/dials.json` | the settings of the tools and the choices on the pages |
| `~/.config/infusica/notes/` | one file for each thing written about |
| `~/.config/infusica/journal.json` | the reader's own entries, handwriting included |
| `~/infusica-journal/` | a folder for each day's copy: `entries.json`, `blends.csv`, `trials.csv`, `jars.csv`, `garden.csv` and `tastings.csv` |
| `~/.cache/infusica/articles/` | one file an article, with an index |
| `~/.cache/infusica/pictures/` | each picture as fetched |

Every file is written whole or not at all. Nothing is ever removed to save space. Notes that
cannot be read are moved aside and kept.

## 4. What comes from the shared module

| Shared piece | Used for |
|---|---|
| `domain/cited`, `domain/told` | the words and pictures of others with who made them; what one thing leads to |
| `domain/dates`, `infrastructure/clock` | the day and what has its turn on it |
| `domain/almanac`, `infrastructure/compendium`, `application/compendium` | things, moments, people, recipes and warnings: held, read, held to their sources and shown |
| `domain/harvests`, `domain/molecules` | a crop's years with their flags; the atoms and joins of a molecule |
| `domain/dials` | the settings of a tool and their limits |
| `domain/record`, `domain/ink`, `application/diary`, `infrastructure/records` | the reader's own entries: what one holds, its handwriting, its pages, its file and its copies |
| `application/leaves`, `ui/leaf` | pages as data; the one painter of them; the desk over them |
| `infrastructure/sources`, `infrastructure/pinned` | holding the data to its sources and making the photographs |
| `application/atlas`, `ui/atlas`, `ui/atlas/loop` | bookmarks, notes, moves, the head and foot of a page, the search with its way to Wikipedia, the run loop |
| `ui/reader`, `infrastructure/shelf` | fetching, keeping and showing a Wikipedia article |
| `infrastructure/launch`, `statefile`, `notebooks`, `awake`, `genicon`, `pngfile` | the start, the files kept, staying awake while fetching, the launcher icon, the pictures of the screens |
| `domain/geography`, `domain/countries`, `infrastructure/countries` | the countries of today on a map |
| `domain/surface`, `infrastructure/qtfb` | the screen: turns, taps, the pen and parts shown again |
| `ui/canvas`, `ui/theme`, `ui/screens` | drawing, the pure hues, the menu, About and the licence |
| `testkit`, `testkit/leafkit`, `testkit/atlaskit`, `testkit/sourcekit`, `archtest` | golden images, the walk through every tap, the fake screen, a source with a planted fault, the guards |
| `gate.ps1`, `build-app.ps1`, `deploy-app.ps1` and their `.sh` twins | what the scripts here run |

## 5. Design decisions

| Decision | Chosen | Rejected | Why |
|---|---|---|---|
| A page | data, laid out by one painter | a layout and a painter for each page | seventy kinds of page in two layouts would be a hundred and forty pieces of drawing to keep in step |
| Herb or spice | a rule by the part eaten, told on a page | the habits of the shops | without a rule the shelves cannot be counted |
| An entry | what a cook buys, tied to a plant | the plant itself | coriander is one plant and two jars |
| The Latin name | Kew's, with the one that books print beside it | one of the two | a reader has the old one on the jar |
| The heat of a chilli | each sample as a mark, the quoted range as a hatched bar | one figure for a name | samples of one name differ a hundredfold and more |
| Curry powders | the five whose parts all have a weight | all, with spoons turned into grams | a spoon is no weight |
| Fresh for dried | by dry matter, from one table | a rule of thumb | the ratio differs for each herb and the table says from what |
| Where trees were taken | lines from place to place | the way the ships went | no source gives the way |
| The two growing books | a bed for each, with its year | one bed from both | they differ; an average is nobody's advice |
| The law | its own words with the day it was read | a summary | a summary of a law is a claim about it |
| What the shelf can make | by the name on each jar, whole or ground alike | a form that has to match | a recipe seldom says which it means and the reader can grind |
| A level in a jar | six steps to tap | a weight | nobody weighs a jar to write it down |
| Words for a tasting | 24 of the app's own beside boxes for the pen | a published wheel | others' wheels are not free |
| The counts on the front page | counted from the data | written down | a herb added would make them wrong |
| What has no photograph | a page laid out without one | an empty box or a picture of something else | a picture of something else is a wrong statement |
| The settings of the tools | a file of their own | the bookmarks' file | they outlive the app's run, whatever page it was left on |

See [TESTING.md](TESTING.md) for the gate and what each suite proves;
[DEVELOPMENT.md](DEVELOPMENT.md) says how to build it.
