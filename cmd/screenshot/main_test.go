package main

import (
	"strings"
	"testing"

	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/screens"

	"infusica"
	"infusica/internal/application"
	"infusica/internal/ui/look"
	"infusica/internal/ui/shot"
	"infusica/testkit"
)

// Every screen in both layouts over what is built in, each inspected against
// its drawing before it was kept (FR-001 to FR-003).
func TestTheScreensMatchTheirGoldens(t *testing.T) {
	about, err := screens.NewAbout(infusica.Manifest, infusica.Logo)
	if err != nil {
		t.Fatal(err)
	}
	about.Subtitle, about.Version, about.Credits = application.Motto, "1.0.0", look.Credits // a version that stays
	shots, err := shot.Draw(testkit.Held(), testkit.Now, about, atlas.Pictures{Read: commonkit.Picture, Log: &commonkit.Log{}}, &commonkit.Log{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range shots {
		t.Run(s.Name, func(t *testing.T) {
			t.Parallel()
			commonkit.Golden(t, strings.TrimSuffix(s.Name, ".png"), s.Image)
		})
	}
}
