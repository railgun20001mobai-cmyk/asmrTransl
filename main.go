// asmrTransl is an offline AI subtitle generator and translator. Its
// backend is Go and its interface is drawn by MyGo's native UI: no
// WebView, no HTML and no JavaScript are loaded at run time.
package main

import (
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/app"
	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/bridge"
	"github.com/railgun20001mobai-cmyk/asmrTransl/frontend"
)

func main() {
	// Everything the app writes stays beside the program, so a copy is
	// portable and the system drive is left alone: data/ holds settings,
	// dictionaries, logs, caches; output/ the results.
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
	// Single instance by default: a second launch of the same install
	// shows a notice and exits. Set allowMultiInstance in webui.json (or
	// the workbench advanced options) to permit several windows.
	if !allowMultiInstance(dataDir) {
		release, ok := acquireSingleInstance(root)
		if !ok {
			showAlreadyRunning()
			return
		}
		defer release()
	}
	mygo.App.SetPath(mygo.PathUserData, dataDir)
	mygo.App.SetPath(mygo.PathLogs, filepath.Join(dataDir, "logs"))
	mygo.App.SetPath(mygo.PathCache, filepath.Join(dataDir, "cache2"))

	svc, err := app.New(dataDir, outputDir, progDir, app.NewMyGoDesktop())
	if err != nil {
		log.Fatalf("asmrTransl: 启动失败：%v", err)
	}
	br := bridge.New(svc)
	state := frontend.NewApp(br, dataDir)

	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:     "asmrTransl",
			Width:     1280,
			Height:    840,
			MinWidth:  1000,
			MinHeight: 640,
			StateKey:  "main",
			Content:   ui.View(func() { frontend.Root(state) }),
		})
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
	if wd, err := os.Getwd(); err == nil && wd != "" {
		return wd
	}
	return "."
}
