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

	dataDir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		log.Fatalf("asmrTransl: 找不到数据目录：%v", err)
	}
	svc, err := app.New(dataDir, programDir(), app.NewMyGoDesktop())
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
			" --disable-background-networking --disable-component-update --no-first-run"+
			" --js-flags=--max-old-space-size=64 --renderer-process-limit=1")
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
