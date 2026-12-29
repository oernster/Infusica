# What each licence covers

Infusica's own code is © Oliver Ernster, under the GNU General Public License,
version 3: see [LICENSE](LICENSE). The data, words and photographs built into it are
separate works by other people. They keep their own terms; the GPL does not replace them.
None of their authors endorses Infusica.

The files are in `internal/infrastructure/packed/data`.

## Words

`things.json`, `moments.json`, `people.json` and `outside.json` hold whole sentences of Wikipedia's articles, under
[CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/).

- **By:** Wikipedia's contributors. The files name each article with the number of the
  revision used; the article's history names who wrote it.
- **Changed here:** marks of reference are left out and loose spaces closed. Nothing else within a sentence is changed.

You may use these files under CC BY-SA 4.0 alone, without the GPL, except for the parts named
below, which keep their own terms.

- **Open papers:** under CC BY [4.0](https://creativecommons.org/licenses/by/4.0/) or
  [3.0](https://creativecommons.org/licenses/by/3.0/), paper by paper.
- **Old books:** out of copyright in the United States. [SOURCES.md](SOURCES.md) names each.

The app names the source beside what it gave.

## Plants

`plants.json` holds names, families and areas from the World Checklist of Vascular Plants of the Royal Botanic Gardens, Kew,
under [CC BY 3.0](https://creativecommons.org/licenses/by/3.0/). The areas are written in full here and laid on the
countries of today. The names in other languages are Wikidata's, under [CC0 1.0](https://creativecommons.org/publicdomain/zero/1.0/).

## Recipes

`recipes.json` holds recipes of the Wikibooks Cookbook (CC BY-SA 4.0) and of books out of copyright in the United
States. Each names its source. The amounts and the steps are as printed. `amounts.json` holds the weights of blends worked
out from their amounts as printed; a spoon is weighed by the American table named below.

## Growing

`garden.json` holds figures of M. G. Kains, Culinary Herbs (1912) and of M. S. Lowman and Miriam Birdseye, Savory Herbs (1946), a bulletin
of the United States Department of Agriculture. Both are in the public domain in the United States.

## Warnings

`warnings.json` holds words of the Food Standards Agency on chilling and freezing, under the
[Open Government Licence v3.0](https://www.nationalarchives.gov.uk/doc/open-government-licence/version/3/). The words on garlic and herbs in oil are
those of the U.S. Centers for Disease Control and Prevention; those on germs and on lead are of the U.S. Food and Drug Administration. Both are works
of the government of the United States.

## Laws and protected names

`laws.json` holds what 21 CFR 101.22 and 169.175 say, works of the government of the United States, what Regulation (EU) No 1169/2011 says as legislation.gov.uk
gives it and the 14 allergens as the Food Standards Agency words them. `protected.json` holds entries of the United Kingdom's register of protected food names.
Contains public sector information licensed under the Open Government Licence v3.0. The law shown is that of the day it was read.

## Harvests

`harvests.json` holds figures taken from FAO. FAOSTAT: Production, Crops and livestock products. Licence:
[CC BY 4.0](https://creativecommons.org/licenses/by/4.0/) with
[FAO's terms for its statistical databases](https://www.fao.org/contact-us/terms/db-terms-of-use/en).

- **Changed here:** the rows of nine crops are kept, those of the largest growers and of the world, each with its flag. No figure is changed. FAO does not
  endorse Infusica, its views or its use of the figures.

## Measured figures

`heat.json`, `oils.json` and `tables.json` hold figures of open papers as they were printed, under CC BY.
[SOURCES.md](SOURCES.md) names each with its address. The quoted ranges in `heat.json` are Wikipedia's, under CC BY-SA 4.0. A heat that was worked out here from
a paper's contents says so beside it.

## Weights and water

`spoons.json` and `waters.json` hold figures of the U.S. Department of Agriculture, Agricultural Research Service, FoodData Central, SR Legacy:
[CC0 1.0](https://creativecommons.org/publicdomain/zero/1.0/).

## Molecules

The atoms of `molecules.json` stand where PubChem has them.

## Maps

The outlines of the countries are Natural Earth's, in the public domain, as reMarkablePro-common has them: Crimea is drawn as part of Ukraine.

## Photographs

The folder `photographs` holds pictures from Wikimedia Commons and from open papers, each under its own licence: CC0,
CC BY, CC BY-SA or the public domain. None forbids commercial use or changes.

- **By:** [SOURCES.md](SOURCES.md) names each picture's maker, page and licence; the app
  shows the maker and the licence with the picture.
- **Changed here:** each is made to fit the page; one marked "cropped" there shows a part of the picture.

You may use each under its own licence alone, without the GPL.

Infusica is not connected with any of these bodies, nor with any grower, shop or brand; it uses no emblem
of theirs.

## Articles

Those a reader opens are Wikipedia's, under CC BY-SA 4.0; each picture has its own
licence, shown with the article. They are fetched, not built in.

## Libraries and fonts

`golang.org/x` libraries are under the BSD 3-Clause licence. The DejaVu fonts are
under [their own](https://github.com/oernster/reMarkablePro-common/blob/main/ui/canvas/fonts/LICENSE-DejaVu.txt),
kept beside them in reMarkablePro-common. A built copy given to anybody else must
have both licences with it.

## Additional permission

Under section 7 of the GNU General Public License, version 3, I give this
additional permission for my own code here and in reMarkablePro-common:

> You may combine this program with the material listed above and convey the
> result, with that material under its own licence rather than under the GPL.
> The GPL still governs the program's own code.

You may leave this permission out of your own copy, as that section says.
