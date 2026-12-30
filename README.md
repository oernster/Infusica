# Infusica

A companion to herbs and spices, for the eInk reMarkable Paper Pro device

![The front page in landscape: a herb and a spice of the day beside the thirteen subjects](docs/infusica-front-landscape.png)

*The app's own screens, drawn by `cmd/screenshot`. Held the other way round, the
tablet shows the [portrait page](docs/screens/infusica-front-portrait.png).*

It goes from a leaf or a seed to its plant, to the place it comes from, to the blends it goes into and to the molecule that
makes its smell. It shows why one plant stands on the shelf under two names, how far a measured chilli can lie from the heat
quoted for it and what five curry powders of the nineteenth century held. My herbs and spices is for your own jars, blends, garden and tastings. What is built in needs no network; the full
articles are fetched when you ask for one.

> **Commercial licences available.** Infusica is free and open source under
> GPL-3.0. If those terms do not suit what you are building, such as a
> closed-source product, a commercial licence can be bought from me separately.
> It covers my own code; third-party libraries, the words and
> figures of the sources and the photographs keep their own licences. See
> [commercial licensing](https://ernster.dev/commercial-licensing.html).

## Who it is for

Anyone with a reMarkable Paper Pro in developer mode, with xovi and AppLoad, who
cooks with herbs and spices, grows them or wonders where they come from. A jar from the corner shop is as welcome as a bunch
from the garden.

![One name, many heats in landscape: measured samples as marks beside the hatched bars of what is quoted](docs/infusica-heats-landscape.png)

*Each measured sample is a mark of its own; the range usually quoted for the name is a hatched bar. The two are never made into one.*

![A blend of one's own in landscape: a jar filled in seven layers with the weight and the share of each part, how it is made by hand and two trials](docs/screens/infusica-mine-blend-landscape.png)

*My herbs and spices, with entries made up for the picture.*

## Who it is not for

- An unmodified tablet.
- Anyone who wants remedies, doses or advice on health: the app gives none.
- Anyone who wants to pick plants in the wild: no page helps to know one.
- Anyone who needs to know that a food is safe to keep or without an allergen: the app shows the words of the authorities and
  says no more.
- Anyone who wants to choose what to buy: it has no shops, no brands and no order of quality. The only prices are those you write down yourself.

## What it does

- **Herbs and Spices:** 84 herbs and 89 spices, each on a shelf of its own, by name, by the part eaten, by family or by place.
  116 have a full page and 57 a short one. A map shows where Kew says that the plant is wild.
- **Two names:** 10 plants that stand on the shelf twice, such as coriander leaf and coriander seed; 8 whose Latin name Kew has changed.
- **Blends:** 54 of them, opened into what their sources name; what goes into which; five old curry powders by weight.
- **Chillies:** 37 names. 16 were measured, in 35 samples of five papers; 15 have a quoted range only and 6 have neither.
- **Smell and science:** glands and spices under the microscope, 64 molecules, two smells in a mirror, what drying does to basil and
  rosemary, what one study found in jars of oregano.
- **The herb garden:** 25 plants in the words and the figures of two American books, of 1912 and 1946.
- **The world:** 56 places on a map, the clove and nutmeg islands, 9 rows of FAO's harvests from 1961 to 2024 and 44 names
  that the United Kingdom protects.
- **The kitchen:** 11 ways of using them, 6 tools, 103 recipes, each whole, 11 things that go wrong, keeping and safety, what
  the law calls a spice.
- **History:** 110 dated moments, 25 people and 34 customs. War, slavery and killing are told plainly.
- **Compare:** any two herbs or spices side by side.
- **Laboratory:** 7 tools: a blend by weight, fresh for dried, spoons and grams, grind and surface, heat units, hot with mild, oil and water.
- **My herbs and spices:** your own, by hand or by keys. Jars with what is in them, where it came from and how much is left; which of the blends held here
  they have the parts for; blends by weight, your own or copied from a recipe held here, with trials that keep the blend as it was on the day; what you sowed,
  planted and picked along the year; tastings in 24 words of the app's own list. Set two or three blends or tastings side by side and see what a blend costs by your own prices.
  One button writes a copy of it all on the tablet; it can be brought in again.
- **A herb and a spice of the day** on the front page.
- **Find** any of them by name, by Latin name or by what another language calls it, accents or not. What is not here can be looked
  for on Wikipedia, which needs Wi-Fi.
- **Notes by hand** about any one of them.
- **Read about it** opens the Wikipedia article with its pictures. It needs Wi-Fi
  the first time; after that it is kept on the tablet.
- **Bookmarks** keep a page to come back to.
- **Turns with the tablet** between a landscape and a portrait layout.

Every page says what stands behind it: Sources, Measured, Worked out or Schematic. What no source gives is
written "not known". A study's figures are those of its own plants or jars, not of yours.

Infusica does not hold every herb, spice, blend, chilli or recipe. That green parts are herbs and everything else is a spice is a
rule of its own, told on a page: garlic, onion and shallot stand with the spices by it. The names in other languages come
from Wikidata; no speaker has checked them. None of the recipes was cooked for the app. FAO has no row for saffron, for turmeric or for any leafy herb but mint.

What you write in My herbs and spices is kept until you delete it. Infusica does not check it and says of no jar that it is still good.
It does not run while it is closed, so it reminds you of nothing. Its 24 words for taste are no standard. A copy holds no page of Notes.

It asks for no account and has no active AI in the software. Nothing leaves the tablet but the
requests for an article you ask to read. Each names the app, its version and
this page, as Wikipedia asks.

## Built with

| Part | With |
|---|---|
| Language | Go 1.26, one binary with no C code |
| Screen | AppLoad's qtfb, through [reMarkablePro-common](https://github.com/oernster/reMarkablePro-common) |
| Words of every subject | sentences of [Wikipedia](https://en.wikipedia.org), each at a recorded revision; open papers; old books |
| Names and home lands | [World Checklist of Vascular Plants](https://powo.science.kew.org/) of the Royal Botanic Gardens, Kew |
| Names in other languages | [Wikidata](https://www.wikidata.org) |
| Recipes | [Wikibooks](https://en.wikibooks.org); old cookery books |
| Growing | Culinary Herbs by M. G. Kains; Savory Herbs of the United States Department of Agriculture |
| Harvests | [FAOSTAT](https://www.fao.org/faostat/) of the FAO |
| Heat, smell, drying, jars | open papers under CC BY |
| Weight of a spoon, water | [FoodData Central](https://fdc.nal.usda.gov/) of the United States Department of Agriculture |
| Laws and protected names | the Code of Federal Regulations of the United States; [legislation.gov.uk](https://www.legislation.gov.uk); the United Kingdom's register of protected food names |
| Keeping and safety | the Food Standards Agency; the U.S. Centers for Disease Control and Prevention; the U.S. Food and Drug Administration |
| Molecules | [PubChem](https://pubchem.ncbi.nlm.nih.gov) |
| Maps | [Natural Earth](https://www.naturalearthdata.com/) |
| Photographs | [Wikimedia Commons](https://commons.wikimedia.org) and open papers. [SOURCES.md](SOURCES.md) names each maker |
| Articles | Wikipedia's MediaWiki API and Wikimedia Commons |
| Fonts | DejaVu Sans and DejaVu Serif, embedded |

## Install

On Windows, a Mac with Apple Silicon or 64-bit Linux, [InkFoundry](https://ernster.dev/InkFoundry/) does it:

1. Keep your documents first: the apps need developer mode and turning it on
   erases the tablet.
2. [Download InkFoundry](https://ernster.dev/InkFoundry/download.html),
   run it and connect the tablet with its cable. It prepares the tablet.
3. Tick Infusica and press Install.
4. Open AppLoad on the tablet and start Infusica.

### From source

Prepare the tablet once with the
[setup guide](https://github.com/oernster/reMarkablePro-common/blob/main/SETUP.md).
Then, with Go 1.26 installed and the computer online:

```powershell
git clone https://github.com/oernster/Infusica.git
Set-Location Infusica
.\build.ps1
.\deploy.ps1 -Tablet <tablet address>
```

```sh
git clone https://github.com/oernster/Infusica.git
cd Infusica
./build.sh
./deploy.sh <tablet address>
```

After a reMarkable software update, AppLoad has to be
[set up again](https://github.com/oernster/reMarkablePro-common/blob/main/SETUP.md#after-a-remarkable-software-update).

## Test

```powershell
.\test.ps1
```

```sh
./test.sh
```

## More screens

- [Your shelf](docs/screens/infusica-mine-shelf-landscape.png)
- [Your garden's year](docs/screens/infusica-mine-year-landscape.png)
- [A tasting](docs/screens/infusica-mine-tasting-portrait.png)

## Documents

- [REQUIREMENTS.md](REQUIREMENTS.md): what it does and the test behind each rule
- [ARCHITECTURE.md](ARCHITECTURE.md): the layers and the decisions
- [DECISIONS-TRADEOFFS.md](DECISIONS-TRADEOFFS.md): what was chosen, what it costs and why
- [TESTING.md](TESTING.md): the gate and what each suite proves
- [DEVELOPMENT.md](DEVELOPMENT.md): working on it from source

## Room on the tablet

Infusica takes about 91 MB, most of it photographs. InkFoundry keeps the old copy until an update is in place, so an update needs about twice that for a moment.

Each Wikipedia article you open is kept with its pictures and is not in that figure. The few measured across these apps took 0.5 to 4 MB each. Nothing kept is removed by itself, so it grows as you read. The app does not watch the room left. On a full tablet a new article does not open; nor can what you write be saved. If you mean to read a lot, about 500 MB free is a sensible amount: room for more than a hundred at the larger size.

To clear only the saved articles, open InkFoundry 1.13.0 or later, press More beside the app, then Clear what it saved; the button shows once there is enough to be worth it. Your handwritten notes, My herbs and spices, bookmarks and settings stay. Reading an article again then needs Wi-Fi, since it is fetched afresh.

## Supporting the project

Infusica is free and stays free. There is no paid tier, no licence key and no
feature held back behind a donation.

<a href="https://www.paypal.com/ncp/payment/M7XJUDDW6MMA8"><img src="assets/donate.png" alt="Donate to Infusica" width="120"></a>

## Licence

© Oliver Ernster. Infusica's own code is free software under the GNU General
Public License, version 3 (GPL-3.0); see [LICENSE](LICENSE). A commercial licence
for my own code is also available, separately from the open-source licence: see
[commercial licensing](https://ernster.dev/commercial-licensing.html).

The words, the figures and the photographs built in are other people's work and keep their own terms.
So do the `golang.org/x` libraries (BSD 3-Clause) and the DejaVu fonts.
[NOTICE.md](NOTICE.md) says what each licence covers.
