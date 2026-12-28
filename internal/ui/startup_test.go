package workspace

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"nelan/internal/app"
	"nelan/internal/store"
)

func TestStartupPreferences(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	s, err := app.Open(path, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	registered, fail := false, true
	tt := ui.NewTester(View(s, "", NetworkOptions{
		OpenAtLogin: func() bool { return registered },
		SetOpenAtLogin: func(on bool) error {
			if fail {
				return errors.New("denied")
			}
			registered = on
			return nil
		},
	}), 1080, 1200)
	defer tt.Close()
	defer assertCleanUI(t, tt)
	tt.Key(ui.Cmd, ui.Key5)
	tt.Advance(300 * time.Millisecond)
	check := func(label string, checked, disabled, click bool) {
		t.Helper()
		sw, ok := tt.AccessByRole(ui.RoleSwitch, label)
		if !ok || sw.Checked != checked || sw.Disabled != disabled {
			t.Fatalf("%s: %+v", label, sw)
		}
		if click {
			tt.ClickAt(sw.Bounds.Center())
			tt.Advance(250 * time.Millisecond)
		}
	}
	check("静默启动", false, true, true)
	check("开机自启", false, false, true)
	fail = false
	check("开机自启", false, false, true)
	check("开机自启", true, false, false)
	check("静默启动", false, false, true)
	check("静默启动", true, false, false)
	check("开机自启", true, false, true)
	check("静默启动", false, true, false)
	check("开机自启", false, false, true)
	check("静默启动", true, false, false)
	cfg, err := store.Load(path)
	if err != nil || !cfg.SilentStartup {
		t.Fatalf("silent startup=%v, err=%v", cfg.SilentStartup, err)
	}
	if err := os.Rename(path, path+".saved"); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(path, 0700); err != nil {
		t.Fatal(err)
	}
	check("静默启动", true, false, true)
	check("静默启动", true, false, false)
}
