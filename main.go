// asmrTransl is an offline subtitle generator and translator. Its backend
// is Go; its window shows the web interface embedded in the executable.
package main

import (
	"embed"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"time"

	"github.com/egoist/mygo"

	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/app"
	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/bridge"
)

//go:embed all:web
var webFS embed.FS

func main() {
	// Keep the idle heap small: the backend is mostly event driven.
	debug.SetMemoryLimit(32 << 20)
	debug.SetGCPercent(50)
	tuneWebView()
	sub, err := fs.Sub(webFS, "web")
	if err != nil {
		log.Fatalf("asmrTransl: 找不到界面资源：%v", err)
	}
	mygo.SetFrontend(sub)

	// Everything the app writes stays beside the program, so a copy is
	// portable and the system drive is left alone: data/ holds settings,
	// dictionaries, logs, caches and the browser profile, output/ the
	// results.
	progDir := programDir()
	root := portableRoot(progDir)
	dataDir := filepath.Join(root, "data")
	outputDir := filepath.Join(root, "output")
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		// A read-only program folder (Program Files): fall back to the
		// user's data folder rather than failing to start.
		if dir, derr := mygo.App.Path(mygo.PathUserData); derr == nil {
			dataDir = dir
			outputDir = filepath.Join(dir, "output")
		}
	}
	// A build runs the program once from a temporary folder; that run must
	// not move the user's data anywhere.
	if !inTempDir(progDir) {
		migrateLegacyData(dataDir, outputDir)
	}
	_ = os.MkdirAll(outputDir, 0o755)
	// The browser and the runtime also keep caches under the local app
	// folder; point that at the portable folder as well, so the system
	// drive gets nothing.
	_ = os.Setenv("LOCALAPPDATA", filepath.Join(dataDir, "local"))
	if os.Getenv("WEBVIEW2_USER_DATA_FOLDER") == "" {
		_ = os.Setenv("WEBVIEW2_USER_DATA_FOLDER", filepath.Join(dataDir, "webview2"))
	}
	mygo.App.SetPath(mygo.PathUserData, dataDir)
	mygo.App.SetPath(mygo.PathLogs, filepath.Join(dataDir, "logs"))
	mygo.App.SetPath(mygo.PathCache, filepath.Join(dataDir, "cache2"))

	svc, err := app.New(dataDir, outputDir, progDir, app.NewMyGoDesktop())
	if err != nil {
		log.Fatalf("asmrTransl: 启动失败：%v", err)
	}
	br := bridge.New(svc)
	mygo.Bind(br)

	mygo.App.WhenReady(func() {
		go func() {
			// Return startup allocations to the system once the window is up.
			time.Sleep(2 * time.Second)
			debug.FreeOSMemory()
		}()
		win := mygo.NewWindow(mygo.WindowOptions{
			Title:           "asmrTransl",
			URL:             "/",
			Width:           1280,
			Height:          840,
			MinWidth:        960,
			MinHeight:       600,
			StateKey:        "main",
			BackgroundColor: "light-dark(#f5f5f7, #16171a)",
		})
		br.AttachWindow(win)
	})
	mygo.App.OnBeforeQuit(func(e *mygo.QuitEvent) {
		if err := svc.Close(); err != nil {
			log.Printf("asmrTransl: 退出时清理失败：%v", err)
		}
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatalf("asmrTransl: %v", err)
	}
}

// tuneWebView asks WebView2 to keep its memory footprint modest: a single
// renderer process, a small JavaScript heap, and no background features
// the page never uses.
func tuneWebView() {
	if os.Getenv("WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS") != "" {
		return
	}
	_ = os.Setenv("WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS",
		"--disable-features=msWebOOUI,msPdfOOUI,msSmartScreenProtection,msEdgeTranslate"+
			"--disable-background-networking --disable-component-update --no-first-run"+
			" --js-flags=--max-old-space-size=64 --renderer-process-limit=1")
}

// inTempDir reports whether dir sits in the system temporary folder, as it
// does when a build runs the program to check it.
func inTempDir(dir string) bool {
	temp := filepath.Clean(os.TempDir())
	d := filepath.Clean(dir)
	return strings.EqualFold(d, temp) || strings.HasPrefix(strings.ToLower(d)+string(filepath.Separator), strings.ToLower(temp)+string(filepath.Separator))
}

// programDir is the folder the app's programs and models are looked for
// in: the folder of the executable, or the working directory while it is
// being developed.
func programDir() string {
	if exe, err := os.Executable(); err == nil {
		if dir := filepath.Dir(exe); dir != "" {
			return dir
		}
	}
	if wd, err := os.Getwd(); err == nil {
		return wd
	}
	return "."
}
