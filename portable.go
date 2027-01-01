package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// portableRoot is the folder the app keeps its data in: the project
// folder when the executable sits in the build output
// (build/windows-amd64), and the executable's own folder otherwise, so
// an installed copy stays portable as well.
func portableRoot(exeDir string) string {
	clean := filepath.Clean(exeDir)
	parent := filepath.Dir(clean)
	if strings.HasPrefix(strings.ToLower(filepath.Base(clean)), "windows-") &&
		strings.EqualFold(filepath.Base(parent), "build") {
		return filepath.Dir(parent)
	}
	return clean
}

// migrateLegacyData moves what an older build kept in the user's AppData
// folder into the portable layout: settings, dictionaries, logs and
// caches to dataDir, results to outputDir, and the browser profile is
// dropped so it is rebuilt under data/. It only runs while the portable
// folders are empty; if moving anything fails the old files stay where
// they were.
func migrateLegacyData(dataDir, outputDir string) {
	configRoot, err := os.UserConfigDir()
	if err != nil {
		return
	}
	old := filepath.Join(configRoot, "asmrTransl")
	if info, err := os.Stat(old); err != nil || !info.IsDir() {
		return
	}
	for _, probe := range []string{"config.json", "webui.json"} {
		if _, err := os.Stat(filepath.Join(dataDir, probe)); err == nil {
			return // the portable folder already has data of its own
		}
	}
	entries, err := os.ReadDir(old)
	if err != nil {
		return
	}
	moved := true
	for _, e := range entries {
		src := filepath.Join(old, e.Name())
		var err error
		if e.Name() == "output" {
			err = moveInto(src, outputDir)
		} else {
			err = movePath(src, filepath.Join(dataDir, e.Name()))
		}
		if err != nil {
			moved = false
		}
	}
	remapSettings(filepath.Join(dataDir, "config.json"), old, dataDir, outputDir)
	remapSettings(filepath.Join(dataDir, "webui.json"), old, dataDir, outputDir)
	if moved {
		_ = os.RemoveAll(old)
	}
	// Older builds put the browser profile and window state in the local
	// cache folder; the app rebuilds them inside data/ from now on.
	if cacheRoot, err := os.UserCacheDir(); err == nil {
		_ = os.RemoveAll(filepath.Join(cacheRoot, "asmrTransl"))
	}
}

// remapSettings rewrites every string in a JSON settings file that points
// into the old data folder so it points into the portable one instead.
func remapSettings(path, old, dataDir, outputDir string) {
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	var v any
	if json.Unmarshal(data, &v) != nil {
		return
	}
	v = remapValue(v, old, dataDir, outputDir)
	out, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return
	}
	_ = os.WriteFile(path, append(out, '\n'), 0o644)
}

func remapValue(v any, old, dataDir, outputDir string) any {
	switch t := v.(type) {
	case string:
		return remapPath(t, old, dataDir, outputDir)
	case []any:
		for i := range t {
			t[i] = remapValue(t[i], old, dataDir, outputDir)
		}
		return t
	case map[string]any:
		for k := range t {
			t[k] = remapValue(t[k], old, dataDir, outputDir)
		}
		return t
	default:
		return v
	}
}

func remapPath(v, old, dataDir, outputDir string) string {
	if v != old && !strings.HasPrefix(v, old+`\`) && !strings.HasPrefix(v, old+"/") {
		return v
	}
	rel := strings.TrimLeft(strings.TrimPrefix(v, old), `\/`)
	if rel == "" {
		return dataDir
	}
	first := rel
	if i := strings.IndexAny(rel, `\/`); i >= 0 {
		first = rel[:i]
	}
	rest := strings.TrimLeft(strings.TrimPrefix(rel, first), `\/`)
	if strings.EqualFold(first, "output") {
		if rest == "" {
			return outputDir
		}
		return filepath.Join(outputDir, rest)
	}
	return filepath.Join(dataDir, rel)
}

// movePath moves a file or folder, copying it when it has to cross drives.
func movePath(src, dst string) error {
	if _, err := os.Lstat(dst); err == nil {
		return fmt.Errorf("move: %s already exists", dst)
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	if err := os.Rename(src, dst); err == nil {
		return nil
	}
	if err := copyTree(src, dst); err != nil {
		return err
	}
	return os.RemoveAll(src)
}

// moveInto moves the children of the folder src into dir, keeping what
// dir already holds when a name is taken on both sides.
func moveInto(src, dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}
	for _, e := range entries {
		from := filepath.Join(src, e.Name())
		dst := filepath.Join(dir, e.Name())
		if _, err := os.Lstat(dst); err == nil {
			if err := os.RemoveAll(from); err != nil {
				return err
			}
			continue
		}
		if err := movePath(from, dst); err != nil {
			return err
		}
	}
	return os.RemoveAll(src)
}

func copyTree(src, dst string) error {
	info, err := os.Stat(src)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		in, err := os.Open(src)
		if err != nil {
			return err
		}
		defer in.Close()
		out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, info.Mode().Perm())
		if err != nil {
			return err
		}
		if _, err := io.Copy(out, in); err != nil {
			out.Close()
			return err
		}
		return out.Close()
	}
	if err := os.MkdirAll(dst, 0o755); err != nil {
		return err
	}
	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if err := copyTree(filepath.Join(src, e.Name()), filepath.Join(dst, e.Name())); err != nil {
			return err
		}
	}
	return nil
}
