// asmrTransl is an offline AI subtitle generator and translator: a MyGo
// desktop app whose backend is Go and whose pages are CrychicUI
// components.
package main

import (
	"log"
	"os"
	"path/filepath"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/app"
	"github.com/railgun20001mobai-cmyk/asmrTransl/frontend"
)

func main() {
	dataDir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		log.Fatalf("asmrTransl: 找不到数据目录：%v", err)
	}
	appDir := programDir()
	svc, err := app.New(dataDir, appDir, app.NewMyGoDesktop())
	if err != nil {
		log.Fatalf("asmrTransl: 启动失败：%v", err)
	}
	state := frontend.NewState(svc)

	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:     "asmrTransl 聆译",
			Width:     1280,
			Height:    860,
			MinWidth:  960,
			MinHeight: 640,
			Content:   ui.View(func() { frontend.Root(state) }),
		})
	})
	mygo.App.OnBeforeQuit(func(e *mygo.QuitEvent) {
		if err := svc.Close(); err != nil {
			svc.Log().Warnf("app", "退出时清理失败：%v", err)
		}
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatalf("asmrTransl: %v", err)
	}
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
