# Infusica: Requirements

Written on 2026-12-29 from the user's plan and from two pieces of research read the same day. No page is built before its
drawings are approved.

## 1. Introduction

### 1.1 Purpose

The world of herbs and spices, for the reMarkable Paper Pro. It lets the reader go from a leaf or a seed to its plant, to the
place it comes from, to the blends it goes into and to the molecule that makes its smell. It shows why one plant can stand on the
shelf under two names, how far the heat of one chilli can lie from the heat people quote for it, where in a leaf the smell is kept
and what five curry powders of the nineteenth century held. A small laboratory lets the reader work the weights. Each statement
says who makes it. What is built in needs no network; a full article is fetched when the reader asks for one.

### 1.2 Intended audience

Whoever reads it on the tablet and whoever builds and maintains it.

### 1.3 Scope

Two phases. **Both are in scope.** Each phase ends in a release; work on the next one starts after it.

| Phase | Release | Subjects |
|---|---|---|
| 1 | 1.0.0 | Herbs, Spices, Two names, Blends, Chillies, Smell and science, The garden, The world, The kitchen with its recipes, History, Compare, Laboratory (a blend by weight, fresh for dried, spoons and grams, grind and surface, heat units, hot with mild, oil and water), handwritten notes, a herb and a spice of the day |
| 2 | 1.1.0 | My herbs and spices: the reader's own blends, a pantry, a growing journal, tastings, comparing them, what a blend cost; a copy of it all out and in |

Won't this time:

- Newer figures by download: newer figures come with a new version of the app.
- A growing calendar by region: the two growing books speak of the United States of 1912 and 1946; no free calendar for other climates was held.
- Trade between countries: FAO's figures are held, their page is not drawn; harvests come first.
- Names in letters the type does not hold (Arabic, Hindi, Chinese and others): Find reads those in Latin letters only.
- Drying loss, release from a ball or a sheet over time, temperature: worked cases are held; no page of the first release asks for them.
- Links to InkCacao, InkBrew or another app of the family: none of them has to be there.

Out of scope (decided, not deferred):

- Remedies, doses, essential oils to swallow, health advice, how much to eat.
- Gathering in the wild: no page tells a plant for picking.
- Prices of shops, shops, brands and orders of quality. The reader may write down prices of their own (FR-104).
- One heat for one name of a chilli.
- Saying that anything is free of an allergen; saying how long a thing keeps, unless a food safety authority says it.
- Which goes with which, worked out from shared molecules.
- The flavour wheels and sensory standards of others.
- Text written or summarised by AI.
- Animation, sound, scrolling, accounts and telemetry.
- Choosing the layout by hand: it follows the way the tablet is held (FR-008).

### 1.4 Definitions

| Term | Meaning |
|---|---|
| Tablet | The reMarkable Paper Pro this runs on |
| AppLoad | Community xovi extension that adds application launchers to the tablet's interface |
| Subject | One part of the app, with a tile of its own on the front page |
| Label | What stands behind what is showing: Sources (words and figures of a named source), Measured (values a named study printed), Worked out (the app's own arithmetic), Schematic (a drawing that explains, not to scale) or Yours (what the reader wrote down) |
| Entry | One herb or one spice as a cook knows it. Two entries may come of one plant |
| Herb | An entry of which the leaf, the stem or the whole green top is eaten, with lavender the one flower among them. A rule of this app's own |
| Spice | Every other entry: fruit, seed, bark, root, bud, stigma, bulb, resin and one lichen. The same rule |
| Page of an entry | Full or short: how much the sources give |
| Accepted name | The Latin name that Kew uses. The cook's name for the plant may be older |
| Home land | Where Kew says that the plant is native |
| Blend | A mixture with a name of its own and at least one source that says what goes into it |
| Chilli | A name of a fruit of *Capsicum*: a kind, a shape or a word of the trade |
| Heat | Scoville heat units (SHU), worked out from the capsaicinoids a study measured |
| Quoted heat | The range that Wikipedia prints beside a name, whatever stands behind it |
| Sample | One lot of plants or powder that a study measured |
| Basis | What a value is counted against: dry weight, fresh weight, a share of the oil |
| Moment | One dated event, each with its sort and with herb, spice or both |
| Harvest | What FAO gives for a country in a year, in tonnes; China is the mainland alone |
| Kept | Stored on the tablet, readable with no network |

### 1.5 References

- ISO/IEC/IEEE 29148:2018 (requirement quality characteristics)
- Kew, World Checklist of Vascular Plants, extract of 4 June 2026
- FAO, FAOSTAT, crops and livestock products
- M. S. Lowman and Miriam Birdseye, Savory Herbs, United States Department of Agriculture, 1946
- M. G. Kains, Culinary Herbs, 1912
- InkCacao: REQUIREMENTS.md, the nearest app in shape; InkBrew and InkFromage for the reader's own pages of phase 2
- Wikipedia: <https://en.wikipedia.org>
- Wikimedia Commons: <https://commons.wikimedia.org>
- InkBoard: REQUIREMENTS.md, FR-030 and FR-043 (turning), NFR-COLOUR-002 (colours)

## 2. Overall description

### 2.1 Product perspective

An AppLoad application beside the other eInk apps, sharing their code through the `reMarkablePro-common` module.

### 2.2 User classes

One: the reader. A jar from the corner shop is as welcome as a bunch from the garden.

### 2.3 Operating environment

The tablet as measured in InkBoard's section 2.3: aarch64, AppLoad 0.6.0 on xovi, one 1620 × 2160 qtfb surface in
RGB565, taps in surface pixels and a rotation code on connecting and on every turn. The tablet falls asleep within
seconds of the last touch and every program on it stands still until it wakes; the shared `awake` package holds it awake
while a program asks.

What the research holds, read on 2026-12-29. The counts below were taken from its files by a script:

| Source | What it gives | Counted |
|---|---|---|
| Wikipedia, Kew | Entries | 173 entries: 84 herbs and 89 spices; 116 with enough for a full page (54 herbs, 62 spices), 48 for a card, 9 for a line in a list; 166 have a photograph |
| Wikipedia | Blends | 54 blends from 14 regions, of which 9 old or new recipes give a mass for every part |
| Open papers, Wikipedia | Chillies | 37 names; 16 measured in 35 samples of 5 papers; 11 with both a sample and a quoted range, 8 of them with every sample outside that range; 15 quoted only; 6 with neither |
| Open papers | Smell, colour, drying, storing, fraud | 53 tables |
| PubChem | Molecules to draw | 64 |
| Eight national food tables | Composition | 348 rows, of which 172 repeat the American table and are never shown as a second opinion |
| United States Department of Agriculture | Weight of a spoon | 153 rows |
| Two old growing books | Sowing, rows, spacing, height | 38 rows for 25 plants; seeds in an ounce for 11 |
| FAOSTAT | Harvests | 17 crops, 1961 to 2024. No row for saffron, turmeric or any leafy herb but mint; nutmeg, mace and cardamom are one row; the seed spices are another |
| Wikipedia, old books | History | 110 moments (79 of spices, 27 of herbs, 4 of both), 16 of them contested; 25 people; 56 places; 34 customs |
| Wikibooks, old cookery books | Recipes | 103: 50 led by herbs, 53 by spices; 89 from Wikibooks |
| Laws and food safety bodies | Definitions, warnings | 10 laws and labels, 5 matters of safety |
| Register of the United Kingdom | Protected names | 45; the register of the European Union was not read |
| Wikimedia Commons, open papers | Photographs | 384 looked at and credited, of which not all are used |

No free photograph was found of sassafras leaf powder, yomogi, jimbu, safflower, celery seed, lesser galangal or calabash
nutmeg. No heat, measured or quoted, was found for chipotle, pasilla, cascabel, facing heaven,
Padrón or piri piri. History leans to spices because the sources do; the app says so and gives herbs a page of history of their own.

The counts are those of the research. Built into 1.0.0: 84 herbs, 89 spices, 64 molecules, 56 places, 54 blends, 44 protected names, 37 chillies, 34 customs,
18 tables of papers, 15 themes in the words of the sources, 11 ways, 11 faults, 10 works in the garden for 25 plants, 9 crops, 6 tools and 4 laws; 110 moments, 25 people, 103 recipes
and 356 photographs. Of the food tables only the American one is used: for the weight of a spoon and for the water of a herb.

### 2.4 Constraints

- C-1: The application runs under AppLoad 0.6.0 on xovi. Its launcher is named "Infusica"; its folder is
  `/home/root/xovi/exthome/appload/infusica`.
- C-2: All application files live under `/home`.
- C-3: No API keys: every source is free and keyless.
- C-4: No user-specific data in source code, documentation or tests.
- C-5: Code the other apps share comes from `reMarkablePro-common` through a `replace` directive to the sibling folder; a
  piece a second app needs moves there rather than being copied.
- C-6: Clean architecture as in the other apps: ui → application → domain ← infrastructure, held by structural tests;
  domain and application at 100% coverage.
- C-7: All data is built into the application. Commands run by the maintainer make it from named versions of the
  sources, each sentence held to the revision or the page it names.
- C-8: No data or picture is released until its source's terms allow it to be passed on, commercially as well.
- C-9: Go only: no Python, no C or C++ on the tablet or in the commands.
- C-10: Quantities are held in SI units; the unit is part of the type's name. Mass and volume are never exchanged for one
  another but by the weight of a spoon of that food in that form (FR-092).
- C-11: Herbs and spices have equal weight: wherever a page chooses examples of its own, it shows both.

### 2.5 Assumptions and dependencies

| ID | Assumption | Checked by | Confirm by |
|---|---|---|---|
| A-1 | The pages InkCacao and InkBrew share for lists, history, people, recipes and the laboratory serve this app without a change to how theirs look | Their golden images | Before the first page of Infusica is built |
| A-2 | The small pictures under the microscope, about 750 px wide for four, are clear on the panel | The user's eye on the tablet | Before 1.0.0 is released |

## 3. Requirements

Priorities use MoSCoW: Must, Should, Could, Won't. Within a phase every requirement is needed for that phase's release.
Words in quotation marks are the words on a button.

### 3.1 Functional requirements: every subject

**FR-001 Front page** (Must, phase 1)
Infusica shall show a front page with one tile for each subject in that release; a tap on a tile opens its subject. Herbs and
Spices shall have one tile each, of one size, side by side.
Acceptance: 1.0.0 shows twelve tiles; 1.1.0 shows My herbs and spices as well, which says "yours to write"; the number under each other tile equals the one a test counts in the data.

**FR-002 Label of a page** (Must, phase 1)
Infusica shall show on every subject's page the word Sources, Measured, Worked out or Schematic for what is showing.
Acceptance: inspection of the golden images of every subject in both layouts.

**FR-003 Credit** (Must, phase 1)
Infusica shall name on every subject's page the source of its figures, words and pictures with their licence; a photograph
also names its maker. A list of small photographs says that each is credited on its own page.
Acceptance: inspection of the golden images; a test finds the credit of every photograph on the page a list leads to.

**FR-004 About these figures** (Must, phase 1)
When the reader taps About these figures in the corner menu, Infusica shall show for each subject what its list holds, what it
leaves out, when its sources were read and whose they are, each with its licence.
Acceptance: a test finds the counts of the data and the sources on those pages; no count there claims to be all there is.

**FR-005 Missing value** (Must, phase 1)
If a source has no value for a figure, then Infusica shall write "not known" in its place.
Acceptance: the heat of pasilla shows "not known", never 0; "not detected" in a paper stays "not detected".

**FR-006 Bookmarks** (Must, phase 1)
Infusica shall list the bookmarks, the latest first, offer "Keep this page" above them and a cross on each that removes
it; a tap on one shows that page.
Acceptance: a bookmark is there after a restart and shows the same page.

**FR-007 Bookmark not saved** (Must, phase 1; the failure path of FR-006)
If a bookmark cannot be saved, then Infusica shall say so on the screen and log the reason.
Acceptance: with the folder read-only, the words are shown.

**FR-008 Layout follows the tablet** (Must, phase 1)
When AppLoad reports a rotation, Infusica shall draw whatever is showing again in the landscape layout for codes 1 and 2
and in the portrait layout for codes 0 and 3, keeping the choices, the letters entered, the settings of a tool and an article's page.
Acceptance: a test per screen turning a fake screen and then tapping a control of the new layout.

**FR-009 Start on the front page** (Must, phase 1)
When Infusica starts, it shall show the front page. "Contents" at the foot of every page leads back to it. Until the app is closed, the choices made
and the settings of each tool stay as they were left.
Acceptance: set the herb to basil in "Fresh for dried", go to the front page, open the tool: it is still basil.

**FR-010 Corner menu** (Must, phase 1)
Infusica shall offer in the shared corner menu, which opens over the page showing: Back, About these figures, About,
Licence and Close Infusica.
Acceptance: Close returns to the tablet's interface.

**FR-011 Words shown** (Must, phase 1)
Infusica shall describe each thing with whole sentences of its source, unchanged, taken from a revision or a page that is
recorded. The short lines that are the app's own say only what the data on that page shows.
Acceptance: a test compares every built-in sentence with its recorded source; none opens with a word that leans on a sentence not shown.

**FR-012 Read about it** (Must, phase 1)
When the reader taps "Read about it", Infusica shall show the Wikipedia article of what is showing in the shared reader
(its credits at the end) and keep it with its pictures. A page with no such article offers no such button.
Acceptance: Back returns to the same page; the article opens again with the network off.

**FR-013 Article that cannot be had** (Must, phase 1; the failure path of FR-012)
If an article is not kept and cannot be fetched, then Infusica shall say on the page whether Wi-Fi is needed, Wikipedia is
busy or it has no such article.
Acceptance: with the network off, the page says that Wi-Fi is needed to read it the first time.

**FR-014 Find** (Must, phase 1)
When the reader enters letters on the shared keys, Infusica shall list what matches: a word starting with them in a name of the app, in a Latin name
or in a name in another language, with the sort of each match and with the Latin or foreign name where that is what matched. Herbs and spices come first. Accents count for nothing.
Acceptance: "cur" lists curry leaf and curry plant first, then mango ginger, turmeric and zedoary, each with its *Curcuma* under it.

**FR-015 Nothing found** (Must, phase 1; the failure path of FR-014)
If nothing matches, then Infusica shall say so, keep what was entered and offer "Look on Wikipedia", which asks Wikipedia for an article of that name and
follows FR-012 and FR-013.
Acceptance: "zzz" shows the words; nothing is asked of the network before the tap.

**FR-016 Notes by hand** (Must, phase 1)
When the reader taps Notes on a page about one thing, Infusica shall open the shared notebook for it; everything written
is listed from Bookmarks. A page about no one thing offers no Notes.
Acceptance: a note on basil is there after a restart; the list of herbs has no Notes.

**FR-017 Ink that cannot be saved** (Must, phase 1; the failure path of FR-016)
If a note cannot be saved, then Infusica shall say so on the notebook's page and keep the ink on the screen.
Acceptance: with the folder read-only, the words are shown and the strokes stay.

**FR-018 Words in English** (Must, phase 1)
Infusica shall show everything in English but proper names, Latin names and the names a thing has where it comes from; foreign names say that no speaker checked them.
Acceptance: everything listed has an English name; no picture's own words are in another language but on an old map or page shown as such.

**FR-019 A herb and a spice of the day** (Must, phase 1)
Infusica shall show on the front page one herb and one spice, each of those with a photograph. They shall be the same all day, change at midnight by the tablet's clock and need no network.
Acceptance: the same date gives the same two on every start; none comes twice before each of its kind has come once.

**FR-020 No picture held** (Must, phase 1)
If no free photograph or drawing of a thing is held, then Infusica shall lay the page out without a place for one.
In a list of photographs by name those without one come last and the list says so.
Acceptance: a test finds no empty box on any page; no card without a photograph stands before one with it.

**FR-021 No way to nowhere** (Must, phase 1)
If a thing has no recipe, blend, measurement, moment or article, then Infusica shall show no button for it.
Acceptance: a test finds something behind every button of every page.

### 3.2 Phase 1: Herbs and Spices

**FR-022 The two shelves** (Must)
Infusica shall list the herbs and the spices on shelves of their own, with photographs, by name; "Sort" offers the order by name, by part, by family and by place,
of which "By part eaten" and "By family" are reached at once.
Acceptance: 84 herbs and 89 spices; each entry stands on one shelf only.

**FR-023 One entry** (Must)
Infusica shall show for an entry its photograph, its names, the part eaten, its plant, its words and what it leads to: the other half of a pair, its blends, its molecules, its places,
its moments, "Compare", "Where it grows"; each is a button named after the thing it opens.
Acceptance: basil leads to Thai basil, to pesto, to Boccaccio's pot and to "Colour lost in drying"; nutmeg leads to mace, to the Banda Islands, to the blends with nutmeg and to myristicin.

**FR-024 As much page as is known** (Must)
Infusica shall show a full page where the sources give enough and a short page where they give less. A short page shall say so and how many are like it.
Acceptance: 116 full, 57 short; no entry is without a page.

**FR-025 Herb or spice?** (Must)
Infusica shall show its rule on a page of its own: what part of a plant makes an entry a herb and what makes it a spice, with the number of entries for each part, the words "a rule of our own" and the cases
the rule decides against habit (lavender, garlic, onion, shallot, stone flower). "Herbs by part" and "Spices by part" open the shelves in that order; "What the law says" opens FR-083.
Acceptance: the numbers of the drawing add up to 169; the three bulbs and the lichen beside it make 173; the lichen is not called a plant.

**FR-026 Kew's name and the cook's** (Must)
Where Kew's accepted name differs from the one cooks and shops use, Infusica shall show both and say which is which, on the entry's page and together on one page; "How we use the names" says it in words.
Acceptance: 8 plants are on that page, curry leaf, hyssop and roselle among them.

**FR-027 By family** (Must)
Infusica shall show the families that hold the most entries, herbs and spices told apart by hue and by word, with "By name", "By part eaten" and "By place" as other ways to sort.
Acceptance: Lamiaceae and Zingiberaceae each show their number; the page says how many families it does not draw.

**FR-028 Where it grows** (Must)
When the reader taps "Where it grows", Infusica shall show Kew's home lands of the plant on a map, with the lands it was taken to in another pattern and the key on the page; where Wikipedia's sentence says otherwise, both are shown with their source.
Acceptance: basil shows Kew's lands and Wikipedia's sentence; the three that people made say so: rose, Tahitian vanilla and black lime.

### 3.3 Phase 1: Two names

**FR-030 One plant, two names on the shelf** (Must)
Two names shall open on the plants that stand on the shelf twice, each with a photograph of both and the words herb or spice; "Names Kew has changed" and "Herb or spice?" lead on and "Compare two" opens FR-032.
Acceptance: 10 pairs.

**FR-031 One pair** (Must)
Infusica shall show both halves with their photographs (a photograph that both share stands there once), tastes in the words of their source and what differs between them; "The leaf", "The seed" or the names that fit open each entry.
Acceptance: coriander shows leaf and seed; the note on the smell of the leaf names the study it is from.

**FR-032 Any two side by side** (Must)
When the reader chooses two entries by "Change the first" and "Change the second", Infusica shall show them side by side by the same rows; a row that neither has is left out and a row that one lacks reads "not known". "Blends with both" lists them.
Acceptance: rosemary beside thyme shows family, life, water, height; no row orders them by quality.

### 3.4 Phase 1: Blends

**FR-034 The blends** (Must)
Blends shall list the blends by name, those with a photograph first, "By place" and "By what is in them".
Acceptance: 54 blends; za'atar is reached from both ways.

**FR-035 A blend, opened** (Must)
Infusica shall show for a blend its photograph, its words and a small photograph of each thing its sources put in, each leading to its page; "A recipe by weight" is there where a recipe gives weights and "Blends like it" where others share its parts.
Acceptance: garam masala says that its make-up differs by region; a name without its kind, such as cinnamon, is said to be so.

**FR-036 What goes into them** (Must)
Infusica shall show blends against what goes into them as a table of dots, spices and herbs told apart, with the number of all blends that name each thing; "Other blends" and "Other things" turn it, "Sort by name" changes the order. The page says that an empty square means not named.
Acceptance: the numbers equal those a test counts over all 54.

**FR-037 Five curry powders** (Must)
Infusica shall show the five curry powders of the nineteenth century whose parts all have a mass, side by side as shares by mass, with the year, the book and the key on the page; "The recipes" shows each as printed.
Acceptance: turmeric is 48% of the one with the most; no blend with a part given by spoon is on the page.

### 3.5 Phase 1: Chillies

**FR-040 The names** (Must)
Chillies shall list the names, those with a photograph first; under each it shall say how much is measured: a number of samples, "a quoted range only" or "nothing measured"; "By species" sorts them.
Acceptance: 37 names; the page says that none of them has one heat.

**FR-041 One name, many heats** (Must)
Infusica shall draw on one scale by powers of ten each measured sample as a mark and the quoted range as a hatched bar, told apart in the key; it shall never join, average or merge the two. What was not detected stands off the scale. "How it is measured" opens FR-043; "Quoted only: 15" and "Neither: 6", each with its number, list the names without a sample.
Acceptance: jalapeño shows its three samples (263, 116,159 and 303,603, to a whole unit) outside the quoted 4,000 to 8,500; 8 of 11 names have every sample outside.

**FR-042 One chilli** (Must)
Infusica shall show for a chilli its photograph, its words, each sample with its place, basis, paper and spread as printed, the quoted range with its source and what the fruit is called when dried or smoked ("Chipotle, the same fruit smoked").
Acceptance: no heat stands under a name without the word sample or quoted beside it.

**FR-043 How heat is measured** (Must)
Infusica shall show the way from fruit to figure as steps drawn by the app, marked Schematic, name the factors used and say that other papers use others.
Acceptance: 16.1 and 9.3 are named with their paper, 15 and 16 as what others use.

**FR-044 Heat, cold, sting and tingle** (Must)
Infusica shall show that chilli, pepper, ginger, mustard, mint and Sichuan pepper act by different molecules, sorted by "Heat", "Cold" and "Tingle"; heat units are given to chillies alone.
Acceptance: Sichuan pepper's 50 Hz is said to be a pitch matched on the lip in one experiment.

### 3.6 Phase 1: Smell and science

**FR-046 The ways in** (Must)
Smell and science shall open on tiles for where the smell is kept, the molecules, two smells in a mirror, the green that goes, inside a spice, oil by the week, what was in the jar.
Acceptance: each tile opens its page.

**FR-047 Where the smell is kept** (Must)
Infusica shall show the glands of leaves under the electron microscope, small, each letter on a picture explained beside it, with the plant the paper names; "Inside a spice", "What the oil is made of" and "Oil by the week" lead on.
Acceptance: the thyme shown is called *Thymus quinquecostatus*, never garden thyme; no letter is without its key.

**FR-048 Inside a spice** (Must)
Infusica shall show spices cut through under the microscope with the letters of the paper and plain words for them; it says how many times each is enlarged. The arrows go through all that are held.
Acceptance: clove shows its rooms of oil, ajwain its tubes; the page says that the picture was cut in two.

**FR-049 The molecules** (Must)
Infusica shall list the molecules drawn from recorded positions of their atoms, "By smell, burn or colour" and "By plant".
Acceptance: 64 molecules; each atom that is not carbon has its letter or its key.

**FR-050 One molecule** (Must)
Infusica shall show for a molecule its drawing, formula, molar mass, words and the measured share in one named oil; "In which plants" lists the entries that hold it and "Oil and water" opens that tool with it.
Acceptance: eugenol leads to clove and to "Inside a clove"; a share is said to be of that study's oil, never of the reader's jar.

**FR-051 Two smells in a mirror** (Must)
Infusica shall show the two carvones as mirror pictures with spearmint and caraway beside them, "Other mirror pairs" where others are held; both have one formula and one mass on the page.
Acceptance: a test finds the two drawings mirror pictures of each other.

**FR-052 The green that goes** (Must)
Infusica shall chart how basil loses its green at the heats one study measured, a point for each measurement, joined by lines that say they are not measured, each line told apart by its dashes.
Acceptance: the points equal the paper's table; nothing is drawn past the last measurement.

**FR-053 Oil by the week** (Must)
Infusica shall chart how much oil one study distilled from equal lots of rosemary, fresh and after each week of drying in the shade, with "Hanging and drying" and "The green that goes" as ways on.
Acceptance: the values and their spread equal the paper's; the page says "in this one study".

**FR-054 What was in the jar** (Must)
Infusica shall show what one study found in the samples it bought, as samples of that study, with the number tested; it shall name no brand and say nothing of the reader's jar.
Acceptance: the numbers equal the paper's; the words "of that study's samples" are on the page.

**FR-055 One study, one basis** (Must)
Infusica shall hold the values of one study on one basis in each chart, in the unit the study printed, with the spread where it is printed.
Acceptance: a test finds one source and one basis behind every chart.

### 3.7 Phase 1: The garden

**FR-057 The garden** (Must)
The garden shall open on the plants the two books give a height for, drawn side by side to one scale; "The 25 plants" lists all, "Seeds in an ounce" and "Gathering and drying" lead on.
Acceptance: no plant is drawn without a height in one of the books.

**FR-058 In the ground** (Must)
Infusica shall draw for a plant its rows and spacing from above, to scale, one bed for each book with its year, never one bed from both; "Next plant" goes on.
Acceptance: basil shows 91 cm between rows in 1946 and 38 to 46 cm in 1912.

**FR-059 Seeds in an ounce** (Must)
Infusica shall draw one dot for each thousand seeds in an ounce for the 11 plants of the 1912 book and say which figures the book itself calls near or hearsay.
Acceptance: the dots drawn equal the figure divided by a thousand.

**FR-060 No wild plants, no calendar of its own** (Must)
Infusica shall say that the growing words are those of two American books and shall give no month as advice for the reader's own garden; it tells nobody how to know a wild plant.
Acceptance: inspection of the golden images; a test finds no word for gathering in the wild.

### 3.8 Phase 1: The world

**FR-062 The map of places** (Must)
The world shall open on a map with every place held, told apart by what it was (home of a plant, field, market, workshop, find, name) by hue and shape with the key on the page; a tap opens the place; "The list" shows them by name.
Acceptance: 56 places; the page says that a mark is a town or an island, not a country's fields.

**FR-063 The clove and nutmeg islands** (Must)
Infusica shall show the small islands that cloves and nutmeg came from on a map of their own, reached by "Clove islands", with a second map of where the trees were taken; the lines say from and to, never the way sailed.
Acceptance: Ternate, Tidore, Ambon, Banda and Run are named; a year is shown only where a source gives it.

**FR-064 One place** (Must)
Infusica shall show a place's photograph, words, moments and entries; a killing or slavery stands in the plain words of its source, near the top. "The islands, mapped" leads back to FR-063.
Acceptance: the page of the Banda Islands tells the conquest of 1621.

**FR-065 Who grows how much** (Must)
Infusica shall show the world's harvests of the last year held with the first country and its share, chart one crop through time ("Cloves over the years") and say in "What FAO's words cover" which spices share a row and which have none.
Acceptance: nutmeg, mace and cardamom are one bar; the page says that leafy herbs but mint, saffron and turmeric have none; an estimated figure carries that word on its crop's page.

**FR-066 Never added up twice** (Must)
Infusica shall never add FAO's rows for China to one another, nor write China for the mainland alone.
Acceptance: the world's harvest equals FAO's own row.

### 3.9 Phase 1: The kitchen

**FR-068 The kitchen** (Must)
The kitchen shall open on tiles for ways of using herbs and spices, tools, recipes, what goes wrong, keeping and safety.
Acceptance: the numbers on the tiles equal those a test counts in the data.

**FR-069 One way** (Must)
Infusica shall show a way such as tempering in hot fat as steps with a drawing marked Schematic, the source's words and the entries it is used for; "Other ways" lists the rest. Tempering leads to cumin, curry leaf and panch phoron.
Acceptance: no time or heat is given that no source gives.

**FR-070 Tools** (Must)
Infusica shall show the tools with photographs and words ("Mortar and pestle", "Burr mill" and the grater among them); grinding leads to "Grind and surface".
Acceptance: no maker is named as better.

**FR-071 The recipes** (Must)
Infusica shall list the recipes, "Led by" herbs or spices side by side and "By kind", with the source of each.
Acceptance: 50 led by herbs, 53 by spices; each is in the list once.

**FR-072 One recipe** (Must)
Infusica shall show a recipe whole: amounts as printed, its steps, its source and its way to the entries and the blend ("Pesto, the blend"). "Make more or less" shows its amounts ½, 2 or 3 times over in the printed units and turns no spoon into a mass.
Acceptance: "2 cups" made twice over reads "4 cups"; the page says that time and heat do not grow with it.

**FR-073 Garlic or herbs in oil** (Must; the failure path of FR-072)
If a recipe keeps or serves garlic or herbs in oil, as an oil, a paste, a sauce, a dressing or something near it, then Infusica shall show the sentence of the Centers for Disease Control and Prevention on the same page, whole, before the ingredients, in a frame of its own.
Acceptance: a test goes over the ingredients and the steps of all recipes. Each that has oil or ghee together with garlic or a herb carries the sentence or has it written down why the two stand apart: 23 carry it, 5 have a reason, rosemary bread among them.

**FR-074 Keeping and safety** (Must)
Infusica shall show the words of food safety authorities on the fridge, the freezer, oil and Salmonella in spices, each with its body and its date; it shall lead to "The 14 allergens", "Recipes with oil" and "What the law calls a spice".
Acceptance: no figure of how much is safe to eat is on the page.

**FR-075 Allergens** (Must)
Infusica shall list the 14 allergens of the United Kingdom as the authority words them and mark those that are entries here (celery, mustard, sesame); it shall say of nothing that it is free of one. A recipe or a blend that names a nut, a grain or another of the 14 says so in its source's words.
Acceptance: a test finds no "free of" and no "free from".

**FR-076 What goes wrong** (Must)
Infusica shall show for a fault its words and what its sources name as possible causes; it shall say "may be".
Acceptance: no cause is called certain.

### 3.10 Phase 1: History

**FR-078 Through time** (Must)
History shall open on the moments in order below one line of time for herbs, one for spices and one for both, each date as its source writes it; "By place" and "By sort" choose. Marks with no room beside one another are drawn as one with their number.
Acceptance: 27 herbs, 79 spices, 4 both; "about" is written where the source writes it.

**FR-079 Herbs alone** (Must)
Infusica shall offer the moments of herbs with photographs on a page of their own that says that the sources write more of spices.
Acceptance: the page opens from History in one tap and holds no moment of spices.

**FR-080 One moment** (Must)
Infusica shall show a moment's date, place, sort, words and picture; a contested one says what is not agreed. It leads to its place, its people and its entries.
Acceptance: 16 moments carry such words; silphium leads to Cyrene, asafoetida and Pliny the Elder.

**FR-081 War, slavery and killing** (Must)
Infusica shall show moments of war, slavery and killing in the time line and on the page of their place, in the words of their source, reached together by "War and slavery". Where counts of the dead differ, each stands with the article that gives it.
Acceptance: the conquest of Banda gives 2,800 killed and 1,700 enslaved from one article, 15,000 before and 1,000 after from another and leads to Jan Pieterszoon Coen; Edmond Albius's page says that he was born into slavery.

**FR-082 People and customs** (Must)
Infusica shall list the people in the order they lived, with a portrait where a sound one is held. It shall list the customs with their country, "Herbs" and "Spices" apart; each person and custom opens a page with its words.
Acceptance: 25 people, 34 customs; a portrait whose sitter is doubtful says so.

**FR-083 What the law calls a spice** (Must)
Infusica shall show how the law of the United States and that of the United Kingdom name spices on a label, each in its own words with the day it was read; "Vanilla extract in the US" leads on; it shall say that neither is this app's rule.
Acceptance: garlic, onion and celery are said not to be spices on an American label.

### 3.11 Phase 1: Laboratory

**FR-085 Every tool** (Must)
Infusica shall list the tools and show on each its settings with their units, its result, a chart or a drawing, how it is worked out, what it takes for granted, its source and "Start again"; a tool leads to the entry, the sample or the molecule it shows (oregano, chile de árbol, thymol); the button "Tools" leads back to the list.
Acceptance: "Start again" gives the settings of the first start; 1.0.0 shows 7.

**FR-086 Limits of a setting** (Must; the failure path of FR-085)
If a step would take a setting past its limit, then Infusica shall leave it at the limit; the limits are written under the setting and the arrow at its end is grey.
Acceptance: a mass runs from 0 to 10,000 g and no further.

**FR-087 A blend by weight** (Must)
When the reader sets the mass of each part, Infusica shall show the share of each; when the reader sets a total, it shall show the mass of each for that total. "Another blend" offers those whose parts all have a mass, "Set the shares" turns the tool round and "The recipe" shows where it came from.
Acceptance: 20, 10 and 10 g are 50, 25 and 25%; 80 g of it are 40, 20 and 20 g. Three equal parts show 33.3% each and say that the shown shares are rounded.

**FR-088 Shares that make no whole** (Must; the failure path of FR-087)
If the shares set do not make 100% within 0.05, then Infusica shall show what is missing or too much, weigh out nothing and offer "Add a part" and "Stretch to 100%"; it stretches only when asked.
Acceptance: 50, 25 and 20% show "Missing 5%" and no masses. A mass left empty is asked for, never taken as 0.

**FR-089 Fresh for dried** (Must)
When the reader chooses a herb and a mass, Infusica shall show the fresh mass for the dried one by dry matter, "The other way" the dried for the fresh; it shall say that this tells nothing of flavour.
Acceptance: 5 g of dried thyme are 13.2 g fresh; basil's ratio is 11.29.

**FR-090 No figure, no answer** (Must; the failure path of FR-089 and FR-092)
If an entry has no water content for fresh and dried in one food table (or no weight of a spoon in that form), then Infusica shall not offer it in that tool.
Acceptance: 8 are offered by the American table; saffron is not among them.

**FR-092 Spoons and grams** (Must)
When the reader chooses a food, its form and a number of spoons, Infusica shall show the grams by the American table's weight of that food in that form, "Grams to spoons" the other way; it shall say that the spoon holds 4.93 mL and that the table rests on a few weighings.
Acceptance: two teaspoons of whole cumin are 4.2 g; ground thyme and leaves of thyme give two answers.

**FR-093 Grind and surface** (Must)
When the reader sets a width before and after, Infusica shall show how many times the surface grows, drawn as one ball beside many; "Mortar or mill" leads to the tools. A width of 0 is refused.
Acceptance: 5 mm to 0.5 mm gives 10 times the surface and 1,000 balls; the page says that real powder is not balls.

**FR-094 Heat units** (Must)
When the reader sets three capsaicinoids in mg per g of dry fruit, Infusica shall show the heat units with each part's share and the factors with their paper; "Another sample" fills in a measured one. Contents of fresh fruit are refused until its water is given.
Acceptance: 5.22, 6.25 and 1.07 mg/g give 194,600 SHU, beside the paper's own 194,591.9.

**FR-095 Hot with mild** (Must)
When the reader sets two or three masses ("Add a third") and their heats, Infusica shall show the heat of the mixture; "Chillies measured" fills in a sample. It shall say that this is not what a tongue feels.
Acceptance: 90 g at 0 and 10 g at 30,000 give 3,000 SHU.

**FR-096 What has no heat units** (Must; the failure path of FR-095)
If the reader chooses a chilli with no measured heat (or pepper, ginger, mustard or Sichuan pepper), then Infusica shall refuse it and say why.
Acceptance: pasilla and black pepper are both refused, with different words.

**FR-097 Oil and water** (Must)
When the reader chooses a molecule and the volumes of oil and water ("Change the pan"), Infusica shall show the share that settles in the oil; it shall say that the figure behind it is for octanol, at rest, worked out by PubChem.
Acceptance: a figure of 3 with 10 mL of oil and 1,000 mL of water gives 0.909; no oil and no water is refused; a molecule without the figure is not offered.

### 3.12 Phase 2: My herbs and spices

Each page is drawn in both layouts for the user's approval before it is built. FR-002 to FR-005, FR-011 to FR-021 hold for each.

**FR-100 My blends** (Must, phase 2)
When the reader starts a blend or takes a copy of one built in, Infusica shall keep it apart from those built in, with its parts by mass, its trials and how each came out, by hand first and by keys where wanted.
A copy has the weights where every part of the recipe has one and never a guessed one.
Acceptance: changing the blend later leaves an earlier trial as it was; 40 g of 94 g is 42.6%.

**FR-101 My shelf** (Must, phase 2)
When the reader enters a jar, Infusica shall keep what it is, whole or ground, where it came from, the day it was opened and what is left.
Infusica shall set the jars beside the blends built in and name what each lacks. A jar counts as the herb or spice whose name it bears; an empty jar counts for nothing; plain "cinnamon" in a blend means any.
Blends of which the source names fewer than three parts are left out and the page says so.
Acceptance: an update of the app leaves it as it was; the app says of no jar that it is still good; with every part of a blend on the shelf it says so and with those jars empty it does not; a jar that has no page here is named as not counted.

**FR-102 My garden** (Must, phase 2)
When the reader writes down a sowing or a picking, Infusica shall keep it with its day, its plant and its notes.
Acceptance: the days are the reader's own; the app adds no reminder of its own; a plant with a day on 1 January or on 31 December keeps its name in sight.

**FR-103 Tastings and comparing** (Must, phase 2)
When the reader writes down a tasting, Infusica shall keep it and show two or three side by side; words offered for taste are 24 of the app's own and the page says that they are no standard; what one lacks reads "not written down". Blends stand beside one another too, by the shares of their parts.
Acceptance: a test with an entry that has only a name; a blend with nothing weighed is said to have no bar.

**FR-104 What a blend cost** (Should, phase 2)
When the reader enters what a part cost, Infusica shall show the cost of the blend; an unknown cost is named, never left out silently.
Acceptance: 40 g at 9.00 a kg add 0.36; with the price of clove missing the page names clove and says that the blend cost more.

**FR-105 A copy out and in** (Must, phase 2)
When the reader asks for a copy, Infusica shall write all entries as JSON and as CSV into one folder on the tablet and name it; when the
reader brings a copy in, Infusica shall say what is new and what is already there before it adds anything.
Acceptance: a copy brought in twice adds nothing the second time.

**FR-106 A copy that cannot be read** (Must, phase 2; the failure path of FR-105)
If a copy is not whole or not Infusica's, then Infusica shall say so, name the place of the fault and change nothing.
Acceptance: a file cut short leaves the entries as they were.

**FR-107 Taking an entry away** (Must, phase 2)
When the reader asks to delete an entry, Infusica shall ask first, naming it and what goes with it.
Acceptance: "No" leaves the file as it was.

**FR-108 An entry that cannot be saved** (Must, phase 2; the failure path of FR-100 to FR-104)
If an entry cannot be saved, then Infusica shall say so and keep what was entered on the screen.
Acceptance: with the folder read-only, the words are shown.

### 3.13 Non-functional requirements

| ID | Requirement | Measured by |
|---|---|---|
| NFR-SPEED-001 | From a tap to the frame handed to AppLoad takes at most 2 seconds on every page; the panel's own redraw is not counted | A timing run on the tablet |
| NFR-START-001 | A page shows within 5 seconds of launch | Stopwatch on the tablet |
| NFR-ACCURATE-001 | Every built-in value equals its source's, digit for digit, unit conversions aside | Making the data again, which must give the same files |
| NFR-ACCURATE-002 | Every result of the laboratory agrees with reference values worked out in two ways apart from the app to 1 part in 1,000,000,000 | The worked cases of the research in the domain's tests |
| NFR-DIGITS-001 | No value shows more digits than its source gives; a result shows at most four | A test over every value shown |
| NFR-EQUAL-001 | On the front page, in Compare, in Find's order and in the recipes neither herbs nor spices come first by the app's own choice more often than the other by over one tile, row or example | A test counting both on those pages |
| NFR-COLOUR-001 | Every colour drawn is one of ff0000, ff8000, ffff00, 00ff00, 00ffff, 0000ff and 8000ff, black, white or a grey; photographs keep their own | A test over the theme |
| NFR-COLOUR-002 | Text on a colour is black or white, whichever has the higher WCAG 2 contrast | A test over the theme |
| NFR-COLOUR-003 | The screen is opened in AppLoad's content refresh mode, without which the panel shows green as grey | The shared `qtfb` test |
| NFR-COLOUR-004 | Nothing is told by colour alone: areas differ in pattern, lines in their dashes, marks in their shape or a word | Greyscale review of the golden images |
| NFR-LEGIBLE-001 | Sentences, buttons and figures are at least 34 px, labels, notes and credits at least 30 px | A test over the size table |
| NFR-NET-001 | Nothing is fetched except an article the reader asks for | A test counting requests |
| NFR-AWAKE-001 | The tablet is kept awake only while an article is being fetched, for at most 30 seconds after it ends | The shared `awake` tests |
| NFR-DATA-001 | Losing power during a save leaves the file as it was before or after it, never part of each | The shared atomic write's test |
| NFR-PRIV-001 | Nothing leaves the tablet but requests for articles and pictures, each naming the app, its version and its public page, with nothing about the reader | A test of the request |
| NFR-LOG-001 | Failures go to a log under `/home`, capped as the other apps' is | The shared runtime's test |

Not claimed: that it holds every herb, spice, blend or chilli; that a study's figures are those of the reader's jar. Both are said in About these figures.

### 3.14 External interfaces

- Wikipedia's MediaWiki API and page HTML; Wikimedia Commons by picture name.
- AppLoad's qtfb protocol and the marker's device through the shared module.

### 3.15 Data requirements

- **Entries:** a stable name, other names, the kind by the app's rule, the part eaten, the plant with its accepted and its asked name, home lands, words with their source and what each leads to.
- **Blends, places, people, moments, customs:** the same, with what each source puts into a blend and how exact a date is.
- **Chillies:** each sample with place, basis, paper and spread; the quoted range with its revision, never in one field with a sample.
- **Measurements:** the value as printed, its unit, basis, method and spread; whether it repeats another table.
- **Recipes:** amounts as printed, a mass only where printed or weighed for that food and form, steps, cautions.
- **Laws and safety:** the words, the body and the day they were read.
- **Photographs:** each with its maker, its page, its licence and what was changed.
- **State kept on the tablet:** bookmarks, notes, the settings of the tools, the pens as last left and articles; from 1.1.0 the reader's own
  entries. They stay until the reader deletes them; no update removes them and there is no storage limit.

## 4. Other requirements

### 4.1 Legal

The app's own code is GPL-3.0. Each source keeps its own terms, which NOTICE.md sets out:

| Source | Terms | Used |
|---|---|---|
| Wikipedia, Wikibooks | CC BY-SA 4.0 | Sentences, recipes and articles, each from a recorded revision |
| Open papers | CC BY, paper by paper | Measurements, sentences, pictures under the microscope |
| Kew, World Checklist of Vascular Plants | CC BY 3.0 | Names and home lands |
| Wikidata | CC0 | Names in other languages |
| PubChem | Public | Molecules |
| FAOSTAT | CC BY 4.0 with terms of FAO's own (Q-1) | Harvests |
| FoodData Central of the United States | CC0 | The weight of a spoon, the water of a herb |
| Old books: Acton, Beeton, Santiagoe, Kains, the 1946 bulletin | Public domain in the United States, as Project Gutenberg and the department say | Recipes, growing |
| Centers for Disease Control and Prevention, Food and Drug Administration, laws of the United States | Works of the United States government | Words on oil, definitions of spices |
| Food Standards Agency, legislation.gov.uk, register of protected food names | Open Government Licence v3.0 | Allergens, labels, protected names |
| Wikimedia Commons | Public domain, CC0, CC BY or CC BY-SA, picture by picture | Photographs, each with its maker, its licence and links to both |
| Natural Earth | Public domain | Maps |

A law shown is that of the day it was read; the app says which day. A picture cut from a larger one says so. Infusica is not connected with any of these bodies, nor with any grower, shop or brand.

### 4.2 Localisation

English only, in British spelling. A quoted sentence keeps its source's spelling. Names in other languages keep their accents.

### 4.3 Risk

A personal reader; FMEA is disproportionate. The main risk is garlic or herbs kept in oil: FR-073 answers it. The next is a study's figure taken for the reader's own jar: FR-041, FR-055. The next is a plant taken for
food by its picture: no page helps to know a wild plant. The next is an allergen: the app never says that anything is free of one. The next is a light tone over killing and slavery: FR-081.

## Appendix A: Where this differs from the original plan

| Plan | Here | Why |
|---|---|---|
| Launch with 30 to 40 entries, later 120 to 200 | 173 at the start: 116 full pages and 57 short ones | The research gave enough for that many; the rest is not dressed up as a full page |
| Herbs and spices side by side with no rule for garlic, onion or rose | A rule of the app's own, by the part eaten, on a page that says so | Without a rule the shelves cannot be counted |
| "Latin name from a documented authority" | Kew's name with the cook's beside it | Kew moves 8 names away from those on the jar |
| Native range as a layer of one map | Kew's on the map, Wikipedia's words beside it | They do not always agree |
| Calling every entry a plant | "Entry" | Stone flower is a lichen |
| A chart of heat with one place for each chilli | Dots for samples, a pale bar for what is quoted | 8 of the 11 names with both have every sample outside the quoted range |
| FAO harvests for its crops | 9 rows, some of them shared; what is missing is named | FAO has no row for saffron, turmeric or leafy herbs but mint |
| A fresh to dried ratio | One for each herb, by dry matter | The eight ratios run from 2.6 to 11.9 |
| Pantry, blend builder, notes and journal in the first run | Notes by hand now; the rest as My herbs and spices in 1.1.0 | The reference need not wait for it |
| Regional growing calendars, reminders | Two old books, each with its year; no reminder | No free calendar for other climates was held; the app does not run in the background |
| Pairing foods by shared molecules | Left out | No source in hand shows that shared molecules make a good pair |
| A flavour wheel | Left out | Others' wheels are not free |
| Infusing as minutes for a cup or a pot | Grind and surface, oil and water | The research holds ideal curves only: no minutes could be promised |
| Fourteen sections | Twelve tiles, thirteen with My herbs and spices; Find, Bookmarks and About these figures from every page | As the other apps |
| Coloured papers and muted greens | Pure colours on white | Muted shades read as grey on this panel |
| Original summaries | Sentences of the sources, unchanged | No text written by AI |

## Appendix B: Open questions

| ID | Question | Who | Answer |
|---|---|---|---|
| Q-1 | FAO's own terms bar the use of its figures "for or in conjunction with the promotion of a commercial enterprise". The user agreed to them for InkBrew and InkCacao; do they hold for Infusica as well? | The user | Answered on 29 December 2026: yes, the harvest figures are shown |
| Q-2 | Garlic, onion and shallot stand with the spices by the app's rule. Is that acceptable to the user? | The user | Answered on 29 December 2026: yes; the rule is said on its page and Find reaches them by name |
| Q-3 | One source has nutmeg on Grenada in 1817, another in 1843. Show both? | The user | Answered on 29 December 2026: both on the page of that moment, 1843 on the map |
| Q-4 | Does the microscope page stay if its small pictures are not clear on the panel? | The user, on the tablet | Open: see A-2. Recommended: keep it, one picture larger to a page |

## Appendix C: Traceability

| Requirement | The test that fails when it breaks |
|---|---|
| FR-001 | `cmd/screenshot`: `TestTheScreensMatchTheirGoldens`; `application`: `TestTheFrontPage` |
| FR-002 | the golden images of `cmd/screenshot`, each looked at beside its drawing |
| FR-003 | the golden images of `cmd/screenshot`, each looked at beside its drawing; `application`: `TestEveryPageIsThere`, `TestEverySentenceHasItsSource` |
| FR-004 | `application`: `TestAboutTheseFigures`; `tests/fit`: `TestAboutEndsAboveBack` |
| FR-005 | `application`: `TestEveryPageIsThere`, `TestWhatIsLacking`; `domain/measured`: `TestATable` |
| FR-006 | `application/leaves`: `TestBookmarks` and the `ui/atlas/loop` tests, in reMarkablePro-common |
| FR-007 | `application/leaves`: `TestBookmarks`, in reMarkablePro-common |
| FR-008 | the `ui/atlas/loop` tests, in reMarkablePro-common |
| FR-009 | `application`: `TestASettingStays` |
| FR-010 | `ui/atlas/loop`: `TestTheMenu`, in reMarkablePro-common |
| FR-011 | `cmd/packinfusica`: `TestAGoodListPasses`, `TestEachPartFindsItsFault`; `application`: `TestEverySentenceHasItsSource` |
| FR-012 | `application`: `TestArticlesAreAskedFor`; the `ui/atlas/loop` and `infrastructure/wikipedia` tests, in reMarkablePro-common |
| FR-013 | `ui/atlas/loop`: `TestArticlesThatDoNotCome`, in reMarkablePro-common |
| FR-014 | `application`: `TestFindsByEveryName`; `tests/fit`: `TestWhatFindShowsFits`; `application/atlas`: `TestFurtherNames`, in reMarkablePro-common |
| FR-015 | `tests/fit`: `TestWhatFindShowsFits`; the tests of `asked_test.go` in `application/atlas` and `ui/atlas/loop`, in reMarkablePro-common |
| FR-016 | `ui/atlas/loop`: `TestNotes`, in reMarkablePro-common |
| FR-017 | `ui/writing`: `TestInkThatCannotBeSaved`, in reMarkablePro-common |
| FR-018 | `cmd/packinfusica`: `TestTheFontsHaveEveryLetter`; `application`: `TestFindsByEveryName`, `TestChangedNames`; the golden images of `cmd/screenshot`, each looked at beside its drawing |
| FR-019 | `application`: `TestTheThingsOfTheDay` |
| FR-020 | `application`: `TestShortPages`, `TestWhatIsLacking` |
| FR-021 | `application`: `TestEveryPageIsThere`, `TestNoPageForNothing`; `tests/fit`: `TestEveryPageFits` |
| FR-022 | `application`: `TestTheShelves` |
| FR-023 | `application`: `TestAnEntryLeadsOn` |
| FR-024 | `application`: `TestShortPages` |
| FR-025 | `application`: `TestTheRule` |
| FR-026 | `application`: `TestChangedNames`; `domain/plants`: `TestAPlant` |
| FR-027 | `application`: `TestTheShelves`; `domain/plants`: `TestFamilies` |
| FR-028 | `application`: `TestWhereItGrows`; `domain/plants`: `TestAPlant` |
| FR-030 | `application`: `TestThePairs`; `domain/plants`: `TestTwins` |
| FR-031 | `application`: `TestThePairs` |
| FR-032 | `application`: `TestComparing`; `domain/blends`: `TestWith` |
| FR-034 | `application`: `TestTheBlends` |
| FR-035 | `application`: `TestTheBlends`; `domain/blends`: `TestLike` |
| FR-036 | `application`: `TestWhatGoesIn`; `domain/blends`: `TestUses` |
| FR-037 | `application`: `TestTheCurryPowders` |
| FR-040 | `application`: `TestTheHeatOfChillies` |
| FR-041 | `application`: `TestTheHeatOfChillies`; `domain/heat`: `TestAChilli` |
| FR-042 | `application`: `TestTheHeatOfChillies` |
| FR-043 | `application`: `TestFeelings` |
| FR-044 | `application`: `TestFeelings` |
| FR-046 | `application`: `TestWhatWasMeasured` |
| FR-047 | `application`: `TestWhatWasMeasured` |
| FR-048 | `application`: `TestWhatWasMeasured` |
| FR-049 | `application`: `TestTheMolecules`, `TestASmallMolecule` |
| FR-050 | `application`: `TestTheMolecules`; `domain/measured`: `TestOils` |
| FR-051 | `application`: `TestTheMolecules`; the golden images of `cmd/screenshot`, each looked at beside its drawing |
| FR-052 | `application`: `TestWhatWasMeasured` |
| FR-053 | `application`: `TestWhatWasMeasured` |
| FR-054 | `application`: `TestWhatWasMeasured` |
| FR-055 | `application`: `TestWhatWasMeasured`; `domain/measured`: `TestATable` |
| FR-057 | `application`: `TestTheGarden`, `TestDrawingsTurn`; `domain/growing`: `TestTall` |
| FR-058 | `application`: `TestTheGarden`; `domain/growing`: `TestTheGarden` |
| FR-059 | `application`: `TestTheGarden` |
| FR-060 | `application`: `TestNoCalendar`, `TestWhatNoPageSays` |
| FR-062 | `application`: `TestThePlaces` |
| FR-063 | `application`: `TestThePlaces` |
| FR-064 | `application`: `TestThePlaces` |
| FR-065 | `application`: `TestTheHarvests`; `domain/world`: `TestACrop` |
| FR-066 | `application`: `TestTheHarvests` |
| FR-068 | `application`: `TestTheKitchen` |
| FR-069 | `application`: `TestTheKitchen` |
| FR-070 | `application`: `TestTheKitchen` |
| FR-071 | `application`: `TestTheRecipes` |
| FR-072 | `application`: `TestTheRecipes`, `TestMoreOrLess` |
| FR-073 | `application`: `TestTheWarningOnOil` |
| FR-074 | `application`: `TestTheWarningOnOil`; `domain/world`: `TestADay` |
| FR-075 | `application`: `TestTheLaws`, `TestWhatNoPageSays` |
| FR-076 | `application`: `TestTheKitchen` |
| FR-078 | `application`: `TestThroughTime` |
| FR-079 | `application`: `TestThroughTime` |
| FR-080 | `application`: `TestContestedMoments` |
| FR-081 | `application`: `TestWarAndSlavery` |
| FR-082 | `application`: `TestPeopleAndCustoms` |
| FR-083 | `application`: `TestTheLaws` |
| FR-085 | `application`: `TestTheTools` |
| FR-086 | `application`: `TestLimits`, `TestEveryPageIsThere` |
| FR-087 | `application`: `TestByWeight`; `domain/workings`: `TestTheReferenceCases` |
| FR-088 | `application`: `TestNoWhole`; `domain/workings`: `TestSharesThatMakeNoWhole`, `TestStretched` |
| FR-089 | `application`: `TestFreshForDried`; `domain/workings`: `TestFresh` |
| FR-090 | `application`: `TestFreshForDried` |
| FR-092 | `application`: `TestSpoons`; `domain/workings`: `TestASpoon` |
| FR-093 | `application`: `TestGrinding`; `domain/workings`: `TestNoWidth` |
| FR-094 | `application`: `TestHeatUnits`; `domain/heat`: `TestUnits`, `TestDry` |
| FR-095 | `application`: `TestHotWithMild`; `domain/heat`: `TestMixed` |
| FR-096 | `application`: `TestHotWithMild`; `domain/heat`: `TestTakes` |
| FR-097 | `application`: `TestOilAndWater`; `domain/workings`: `TestInOil` |
| FR-100 | `application`: `TestABlendIsWrittenDown`, `TestATrialKeepsItsBlend`, `TestATapKeepsWhatThePenWrote`, `TestALongBlend`, `TestABlendIsCopied`; `domain/own`: `TestTheSharesOfABlend`, `TestWhatChangedSince`, `TestAnotherForm`; `tests/fit`: `TestEveryCopyOfAHeldBlendFits` |
| FR-101 | `application`: `TestAJarIsPutOnTheShelf`, `TestTheShelfIsSorted`, `TestWhatTheShelfCanMake`, `TestPartsAndJarsKnowOfEachOther`; `domain/blends`: `TestBlendsBesideAShelf`; `TestEntriesAfterARestart` in the shared `infrastructure/records` |
| FR-102 | `application`: `TestADayInTheGarden`; `domain/own`: `TestADayThroughItsYear`; `tests/fit`: `TestEveryPageOfMineFits` |
| FR-103 | `application`: `TestATasting`, `TestTheTastingsAreSorted`, `TestSideBySide`; `domain/own`: `TestBlendsTogether` |
| FR-104 | `application`: `TestWhatABlendCosts` |
| FR-105 | `application`: `TestACopyOutAndIn`; `TestCopies` in the shared `infrastructure/records` |
| FR-106 | `application`: `TestACopyOutAndIn`; `TestCopiesThatAreBroken` in the shared `infrastructure/records` |
| FR-107 | `application`: `TestDeletingAJar`; `TestDeleting` in the shared `application/diary` |
| FR-108 | `application`: `TestWhatCouldNotBeRead`; `TestASaveThatFails` in the shared `application/diary` |
| NFR-SPEED-001 | `tests/speed`, run on the tablet |
| NFR-START-001 | by hand on the tablet |
| NFR-ACCURATE-001 | `cmd/packinfusica` against the sources themselves |
| NFR-ACCURATE-002 | `domain/workings`: `TestTheReferenceCases`; `domain/heat`: `TestUnits`, `TestMixed` |
| NFR-DIGITS-001 | `application`: `TestWhatNoPageSays`, `TestDigitsOfResults` |
| NFR-EQUAL-001 | `application`: `TestTheFrontPage`, `TestHerbsAndSpicesAsEquals` |
| NFR-COLOUR-001 | `application`: `TestEveryPageIsThere` |
| NFR-COLOUR-002 | the `ui/theme` tests, in reMarkablePro-common |
| NFR-COLOUR-003 | the `qtfb` tests, in reMarkablePro-common |
| NFR-COLOUR-004 | the golden images of `cmd/screenshot`, each looked at beside its drawing |
| NFR-LEGIBLE-001 | `tests/fit`: `TestEveryPageFits`, `TestEveryPageOfMineFits` |
| NFR-NET-001 | the `ui/atlas/loop` tests, in reMarkablePro-common |
| NFR-AWAKE-001 | the `awake` tests, in reMarkablePro-common |
| NFR-DATA-001 | the `statefile`, `notebooks` and `records` tests, in reMarkablePro-common |
| NFR-PRIV-001 | `.`: `TestTheAppNamesItselfAndItsPage` |
| NFR-LOG-001 | the `runtime` tests, in reMarkablePro-common |

### Page by requirement

Every page drawn, in reading order; those from `MINE` on came with 1.1.0. FR-002, FR-003, FR-008 and the quality requirements hold for all of them.

| Page | Shows | Requirements |
|---|---|---|
| `FRONT` | Front page with a herb and a spice of the day | FR-001, FR-009, FR-019 |
| `HERBS`, `SPICES` | The two shelves | FR-022 |
| `HERB`, `SPICE` | Basil; nutmeg | FR-012, FR-016, FR-023, FR-024 |
| `SHORT` | Lavender, a short page | FR-020, FR-024 |
| `RULE` | Herb or spice? | FR-025 |
| `FAMILIES` | Sorted by family | FR-027 |
| `TWONAMES`, `PAIR` | One plant, two names; coriander | FR-030, FR-031 |
| `KEWNAME` | Names Kew has changed | FR-026 |
| `COMPARE` | Rosemary beside thyme | FR-032 |
| `BLENDS`, `BLEND`, `OPENED` | The blends; garam masala; what goes into them | FR-034, FR-035, FR-036 |
| `CURRY` | Five curry powders | FR-037 |
| `CHILLIES`, `HEATS`, `CHILLI` | The names; one name, many heats; jalapeño | FR-040, FR-041, FR-042 |
| `HEATHOW`, `COOLHOT` | How heat is measured; heat, cold, sting and tingle | FR-043, FR-044 |
| `SCIENCE`, `SMELL`, `INSIDE` | The ways in; where the smell is kept; inside a spice | FR-046, FR-047, FR-048 |
| `MOLECULES`, `MOLECULE`, `MIRROR` | The molecules; eugenol; two smells in a mirror | FR-049, FR-050, FR-051 |
| `GREEN`, `OILWEEK`, `FAKE` | The green that goes; oil by the week; what was in the jar | FR-052, FR-053, FR-054, FR-055 |
| `GARDEN`, `GROW`, `SEEDS` | Heights side by side; basil in the ground; seeds in an ounce | FR-057, FR-058, FR-059, FR-060 |
| `WORLD`, `ISLANDS`, `PLACE` | The places; the clove and nutmeg islands; the Banda Islands | FR-062, FR-063, FR-064 |
| `HARVEST` | Who grows how much | FR-065, FR-066 |
| `KITCHEN`, `METHOD`, `TOOLS` | The kitchen; tempering in hot fat; tools | FR-068, FR-069, FR-070 |
| `RECIPES`, `RECIPE`, `RECIPE-OIL` | The list; rosemary bread; pesto with the warning | FR-071, FR-072, FR-073 |
| `SAFETY`, `LAW` | Keeping and safety; what the law calls a spice | FR-074, FR-075, FR-083 |
| `HISTORY`, `HERB-HISTORY` | The line of time; herbs alone | FR-078, FR-079 |
| `MOMENT`, `MOMENT-BANDA` | The last silphium; the conquest of Banda | FR-080, FR-081 |
| `PEOPLE`, `CUSTOMS` | The people; the customs | FR-082 |
| `LABORATORY` | The seven tools | FR-085 |
| `SHARES`, `SHARES-NOT` | A blend by weight; shares that make no whole | FR-086, FR-087, FR-088 |
| `FRESHDRY`, `SPOON` | Fresh for dried; spoons and grams | FR-089, FR-090, FR-092 |
| `GRIND` | Grind and surface | FR-093 |
| `HEATUNITS`, `HOTMIX` | Heat units; hot with mild | FR-094, FR-095, FR-096 |
| `OILWATER` | Oil and water | FR-097 |
| `FIND`, `FIND-NONE` | What "cur" finds; nothing found | FR-014, FR-015 |
| `ABOUT` | About these figures | FR-004 |
| `MINE` | The shelf, the garden, the blends and the tastings at a glance; what it says while nothing is written | FR-100 to FR-103 |
| `SHELF`, `JAR` | The jars by name or by what is left; one of them | FR-101 |
| `PANTRY` | Which blends the shelf has the parts for | FR-101 |
| `MYBLENDS`, `MYBLEND`, `PART`, `TOCOPY` | The list; one with its jar; one part; the recipes to copy | FR-100 |
| `TRIALS`, `TRIAL` | All trials; one beside the blend of today | FR-100 |
| `YEAR`, `INGARDEN` | The garden's year; one day of it | FR-102 |
| `TASTINGS`, `TASTING`, `WORDS` | The list; one with its sprig; the words to choose from | FR-103 |
| `PICK`, `BESIDE` | What to set side by side; blends or tastings beside one another | FR-103 |
| `COST` | What a blend or a trial cost | FR-104 |
| `COPY`, `COMING` | A copy out; a copy in | FR-105, FR-106 |
| `DELETE`, `UNSAVED` | Asking before an entry goes; what could not be saved | FR-107, FR-108 |

No drawing of their own, since the shared code of the sister apps shows them as it does there: FR-005 to FR-007, FR-010, FR-013, FR-017. FR-011, FR-018 and FR-021 are held by tests over all pages.
FR-028 (the map of one plant), FR-076 (one fault), a person's page and a custom's page follow pages drawn here: `PLACE`, `METHOD` and `MOMENT`.
