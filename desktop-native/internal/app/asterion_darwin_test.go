//go:build asterion

package app

import (
	"github.com/egoist/mygo/ui"
	"github.com/yetone/alma/desktop-native/internal/i18n"
	"strings"
	"testing"
)

func TestAsterionNewChat(t *testing.T) {
	defer i18n.SetLanguage(i18n.Language())
	for _, lang := range []string{"en", "zh", "zh-TW"} {
		i18n.SetLanguage(lang)
		if s := i18n.T("main.heroSubtitle", ""); !strings.Contains(s, "Asterion") {
			t.Errorf("stale new chat subtitle in %s: %s", lang, s)
		}
	}
	a, _ := liveApp()
	a.sb.pers = sbPersonal{none: true, asked: true}
	tt := ui.NewTester(func(c *ui.Context) { a.sbPersonalCard(c, a.palette(c)) }, 230, 78)
	tt.Frame()
	if _, ok := tt.Find("Asterion"); !ok || a.sb.pers.mascot != nil {
		t.Fatal("new chat should use B2 instead of initializing the animated Alma portrait")
	}
	im := tt.Image()
	blue, apricot := 0, 0
	for y := 0; y < im.Bounds().Dy(); y++ {
		for x := 0; x < im.Bounds().Dx(); x++ {
			c := im.RGBAAt(x, y)
			if c.B > 140 && c.R < 110 && c.G < 120 {
				blue++
			}
			if c.R > 235 && c.G > 175 && c.G < 230 && c.B < 185 {
				apricot++
			}
		}
	}
	if blue < 40 || apricot < 40 {
		t.Errorf("missing B2 colors: blue %d, apricot %d", blue, apricot)
	}
}

func TestAsterionNoOfficialImport(t *testing.T) {
	t.Setenv("ALMA_NO_ELECTRON_IMPORT", "1")
	t.Setenv("ALMA_DATA_DIR", t.TempDir())
	if x3ElectronUserData() != "" || z1ElectronUserData() != "" || c3MineLSDir() != "" {
		t.Fatal("isolated LAN startup must not import official Alma data")
	}
}
