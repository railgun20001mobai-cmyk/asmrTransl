package app

import (
	"fmt"

	"github.com/egoist/mygo"
)

// MyGoDesktop is the Desktop the app uses when it runs as a MyGo
// application: it asks MyGo for the dialogs, the shell and the
// notifications.
type MyGoDesktop struct{}

// NewMyGoDesktop returns the desktop of a MyGo app.
func NewMyGoDesktop() MyGoDesktop { return MyGoDesktop{} }

func toFilters(filters []FileFilter) []mygo.FileFilter {
	out := make([]mygo.FileFilter, 0, len(filters))
	for _, f := range filters {
		out = append(out, mygo.FileFilter{Name: f.Name, Extensions: f.Extensions})
	}
	return out
}

// OpenFiles shows the system's file dialog.
func (MyGoDesktop) OpenFiles(title string, filters []FileFilter, multiple bool) ([]string, error) {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Title:    title,
		Filters:  toFilters(filters),
		Multiple: multiple,
	})
	if err != nil {
		return nil, fmt.Errorf("app: 打开文件对话框失败：%w", err)
	}
	return paths, nil
}

// OpenDir shows the system's folder dialog.
func (MyGoDesktop) OpenDir(title string) (string, error) {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Title:     title,
		Directory: true,
	})
	if err != nil {
		return "", fmt.Errorf("app: 打开文件夹对话框失败：%w", err)
	}
	if len(paths) == 0 {
		return "", nil
	}
	return paths[0], nil
}

// Open opens a file or folder with its default program.
func (MyGoDesktop) Open(path string) error {
	if err := mygo.Shell.OpenPath(path); err != nil {
		return fmt.Errorf("app: 打开 %s 失败：%w", path, err)
	}
	return nil
}

// Reveal shows a file or folder in the file manager.
func (MyGoDesktop) Reveal(path string) error {
	if err := mygo.Shell.RevealItem(path); err != nil {
		return fmt.Errorf("app: 定位 %s 失败：%w", path, err)
	}
	return nil
}

// Notify shows a desktop notification.
func (MyGoDesktop) Notify(title, body string) {
	note := mygo.NewNotification(mygo.NotificationOptions{Title: title, Body: body})
	_ = note.Show()
}
