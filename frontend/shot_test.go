package frontend

import (
	"image/png"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// TestScreenshots is a development aid: it renders every page to a PNG
// under the folder ASMR_SHOTS points at. It is skipped without that
// variable.
func TestScreenshots(t *testing.T) {
	dir := os.Getenv("ASMR_SHOTS")
	if dir == "" {
		t.Skip("set ASMR_SHOTS to a folder to render the pages")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	st := newState(t)
	tt := ui.NewTester(func() { Root(st) }, 1280, 860)
	defer tt.Close()

	for i, page := range pages {
		if err := tt.Click(page); err != nil {
			t.Fatalf("opening %s: %v", page, err)
		}
		tt.Advance(time.Second)
		img := tt.Image()
		if img == nil {
			t.Fatalf("no image for %s", page)
		}
		path := filepath.Join(dir, "page-"+strconv.Itoa(i)+".png")
		f, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(f, img); err != nil {
			t.Fatal(err)
		}
		f.Close()
		t.Logf("wrote %s (%dx%d)", path, img.Bounds().Dx(), img.Bounds().Dy())
	}
}
