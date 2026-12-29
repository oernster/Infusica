# Testing

## Before the first run

On Windows, allow Go's build folder in the anti-virus: a quarantined test
binary reports "ok" having run nothing. `go env GOCACHE` and
`go env GOTMPDIR` name the folders (an empty `GOTMPDIR` means the system
temporary folder).

The code shared with the other apps is tested in its own repository,
`reMarkablePro-common`, with its own gate. Run every app's gate after changing
it.

## The gate

```powershell
.\test.ps1
```

On macOS and Linux, `./test.sh` runs the same gate through `gate.sh`.

`test.ps1` runs the shared module's `gate.ps1` over this tree. The formatting is checked
first and stops it; the rest run at the same time, each told in this order. Any
failure fails the gate:

1. `gofmt -l` over `cmd`, `internal`, `testkit` and `tests`: nothing may be
   listed.
2. `go vet ./...` on this machine.
3. `go vet ./...` for `linux/arm64`, the tablet.
4. `staticcheck` (fetched through `go run` on first use).
5. `go test ./...`: every suite.
6. Coverage of the domain and application layers, failing below the floor and naming every
   function short of it.

Read the exit code, never the text: `$LASTEXITCODE` is 0 when every step
passed.

### The coverage floors

| Layer | Floor | Why |
|---|---|---|
| `internal/domain`, `internal/application` | 100% | reachable with no network, no device and no clock |
| `internal/infrastructure` | none | its tests read all that is built in; the disk's own faults are the shared module's |
| `internal/ui` | none | the drawing is proved by the golden images and `tests/fit`, which other packages hold |

## What each suite proves

`internal/domain/workings` and `heat`: every tool against cases worked out in two ways apart from the app; each refuses what it has no
answer for, in words of its own. `plants`: two names, families, pairs. `blends`: what goes into which and what a shelf lacks for each. `own`: the shares of a blend of the reader's, what changed since a trial and where in its year a day stands. `growing`: a bed for each book. `measured`: a figure that is
not there is not known, which is not the same as nothing. `world`: the last year of a harvest.

`internal/application`: every page that a tap leads to is there; the counts on the front page are those of the data; every sentence has its
source; the warning on oil stands on every recipe that needs it; each other with oil and a herb has its reason; what was measured of a chilli stands apart from what is quoted; the tools with their limits
and refusals; herbs and spices stand as equals; no page speaks of remedies, of picking in the wild or of a food as free of an allergen; the herb and the spice of the day,
each of them once before any comes again. For My herbs and spices it taps, writes and types as a reader would: a blend with its trials, a copy of one held here, jars and what they can make, a year in the garden,
tastings in words, blends side by side, what one costs, a deletion and a copy out and in.

`internal/infrastructure/packed`: what is built in reads back whole and as many of each as there should be; every
photograph is there in both sizes; damaged data is refused, each kind of damage by a planted fault.

`tests/fit` starts at the front page of every day and goes everywhere a tap leads, in both layouts: nothing may be cut or
lie on anything else, the fonts must hold every letter, every button must be large enough for a finger and must lead
somewhere, no two ways on a page may go by one name and Back must be there. Find is tried with every letter. The pages of My herbs and spices are walked with nothing written, with one of each, with a made-up year, with very long names, with
one unbroken word and with handwriting alone; every recipe for a blend is copied and tried; all pages are drawn at the same time as well. What the loop does for every such app is
tested in reMarkablePro-common.

`cmd/screenshot` compares the screens in both layouts with their golden images. Plain
shapes stand in for the photographs.

`cmd/packinfusica` plants a fault in each part of a small list and looks for the command to name
it; it holds the fonts to every letter of the words built in.

`tests/structural` runs the shared guards over this tree. The guards' own tests
plant a violation for each.

## What the tests never do

They never reach the network, the tablet or the clock. Articles and pictures in them
are made up.

How the colours and the text read on the panel is checked by hand on a real tablet.

## Golden images

A deliberate change to a screen is drawn again with `-update`, then each image
in `cmd/screenshot/testdata` is looked at before it is kept.

```powershell
go test ./cmd/screenshot/ -update
```

## Timing the pages on the tablet

`tests/speed` times each kind of page. It holds no checks, so read the times against the 2 seconds of NFR-SPEED-001. Close every other app first.
The tablet slows its processor to save power, so one page can take nearly three times as
long from one draw to the next: run it several times and read the slowest.

```powershell
$env:GOOS = 'linux'; $env:GOARCH = 'arm64'; $env:CGO_ENABLED = '0'; go test -c -o build/speed.test ./tests/speed; Remove-Item Env:GOOS, Env:GOARCH, Env:CGO_ENABLED
```

```powershell
scp build/speed.test root@<tablet address>:/home/root/speed.test
```

```powershell
ssh root@<tablet address> "chmod +x /home/root/speed.test; /home/root/speed.test -test.run=NONE -test.bench=. -test.benchtime=2x; rm /home/root/speed.test"
```

## Running part of the suite

```powershell
go test ./internal/application/...
```

```powershell
go test -run TestWhatIsBuiltIn ./internal/infrastructure/packed/
```

See [ARCHITECTURE.md](ARCHITECTURE.md) for the layers and
[DEVELOPMENT.md](DEVELOPMENT.md) for building it.
