// Command screenshot draws the app's screens on a computer, for the pictures
// in the README and on the project site:
//
//	go run ./cmd/screenshot -out docs
//
// The folder must exist. -only draws some of them by their names: -only mine,shelf.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"remarkablepro-common/infrastructure/clock"
	"remarkablepro-common/infrastructure/pngfile"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/screens"

	"infusica"
	"infusica/internal/application"
	"infusica/internal/infrastructure/packed"
	"infusica/internal/ui/look"
	"infusica/internal/ui/shot"
)

func main() {
	out := flag.String("out", ".", "the folder the pictures are written to")
	day := flag.String("day", "", "the day they are drawn as on, such as 2026-12-28; today without one")
	only := flag.String("only", "", "the names of the screens to draw, with commas between them; all without one")
	flag.Parse()
	if err := run(*out, *day, *only); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(out, day, only string) error {
	today, err := clock.On(day)
	if err != nil {
		return err
	}
	info, err := screens.NewInfo(screens.Files{
		Manifest: infusica.Manifest, Logo: infusica.Logo, Subtitle: application.Motto, Version: infusica.Version,
		Licence: infusica.Licence, Address: infusica.LicenceAddress, Credits: look.Credits,
	})
	if err != nil {
		return fmt.Errorf("about: %w", err)
	}
	held, err := packed.Load()
	if err != nil {
		return err
	}
	names := strings.Split(only, ",")
	wanted := func(name string) bool { return only == "" || slices.Contains(names, name) }
	shots, err := shot.Draw(held, today, info.About, atlas.Pictures{Read: packed.Picture, Log: log.Default()}, log.Default(), wanted)
	if err != nil {
		return err
	}
	for _, sh := range shots {
		path := filepath.Join(out, sh.Name)
		if err := pngfile.Save(path, sh.Image); err != nil {
			return err
		}
		fmt.Println("wrote", path)
	}
	return nil
}
