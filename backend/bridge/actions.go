package bridge

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"

	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/app"
	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/dict"
)

// ApplySettings saves what the page sends as the user edits the form.
func (b *Bridge) ApplySettings(payload string) string {
	b.mu.Lock()
	defer b.mu.Unlock()
	old := b.st
	s := old
	if err := json.Unmarshal([]byte(payload), &s); err != nil {
		return jsonError(fmt.Errorf("设置格式不对：%w", err))
	}
	// Picking another ASR model follows it with a compatible backend;
	// leaving a mismatched backend makes CrispASR exit abruptly.
	if s.ASRModel != old.ASRModel {
		available := b.svc.ASRBackends()
		for _, want := range recommendedASRBackends(s.ASRModel) {
			if contains(available, want) {
				s.Backend = want
				break
			}
		}
	}
	// Switching the local translator picks a matching model, and picking
	// a local model switches the translator to the one that drives it.
	models := b.svc.LlamaModels()
	if s.LocalTranslator != old.LocalTranslator && s.SakuraFile == old.SakuraFile {
		s.SakuraFile = pickLocalModel(s.LocalTranslator, "", models)
	} else if s.SakuraFile != old.SakuraFile && s.LocalTranslator == old.LocalTranslator {
		s.LocalTranslator = translatorForLocalModel(s.SakuraFile)
	}
	s.SakuraFile = pickLocalModel(s.LocalTranslator, s.SakuraFile, models)
	b.st = s
	b.normalizeLocked()
	if err := b.saveLocked(); err != nil {
		return jsonError(err)
	}
	return okJSON()
}

// SetQueue keeps the list of inputs the page holds.
func (b *Bridge) SetQueue(payload string) string {
	var paths []string
	if err := json.Unmarshal([]byte(payload), &paths); err != nil {
		return jsonError(fmt.Errorf("队列格式不对：%w", err))
	}
	b.mu.Lock()
	b.queue = append([]string(nil), paths...)
	err := b.saveLocked()
	b.mu.Unlock()
	if err != nil {
		return jsonError(err)
	}
	return jsonString(map[string]any{"ok": true, "queue": nonNil(paths)})
}

// SaveDictionaries writes the dictionary textareas to disk.
func (b *Bridge) SaveDictionaries(payload string) string {
	b.mu.Lock()
	s := b.st
	if err := json.Unmarshal([]byte(payload), &s); err == nil {
		b.st = s
		b.normalizeLocked()
	}
	if err := b.saveLocked(); err != nil {
		b.mu.Unlock()
		return jsonError(err)
	}
	set := b.dictSetLocked()
	b.mu.Unlock()
	if err := dict.NewStore(b.svc.DictDir()).Save(set); err != nil {
		return jsonError(err)
	}
	return okJSON()
}

// PickFiles shows the dialog for one kind of input.
func (b *Bridge) PickFiles(kind string) string {
	filters := pickFilters[kind]
	if filters == nil {
		filters = pickFilters["core"]
	}
	paths, err := b.svc.PickFiles("选择文件", filters, true)
	if err != nil {
		return jsonError(err)
	}
	if paths == nil {
		paths = []string{}
	}
	return jsonString(map[string]any{"files": paths})
}

var pickFilters = map[string][]app.FileFilter{
	"core": {{
		Name: "媒体与字幕",
		Extensions: []string{
			"mp4", "mkv", "mov", "avi", "flv", "webm", "wav", "mp3", "m4a", "flac", "aac",
			"srt", "ass", "vtt", "txt",
		},
	}, {Name: "所有文件", Extensions: []string{"*"}}},
	"video": {{
		Name:       "视频",
		Extensions: []string{"mp4", "mkv", "mov", "avi", "flv", "webm"},
	}, {Name: "所有文件", Extensions: []string{"*"}}},
	"audio": {{
		Name:       "音频",
		Extensions: []string{"wav", "mp3", "m4a", "flac", "aac"},
	}, {Name: "所有文件", Extensions: []string{"*"}}},
	"subtitle": {{
		Name:       "字幕",
		Extensions: []string{"srt", "ass", "vtt", "txt"},
	}, {Name: "所有文件", Extensions: []string{"*"}}},
	"media": {{
		Name:       "音频与视频",
		Extensions: []string{"mp4", "mkv", "mov", "wav", "mp3", "m4a", "flac"},
	}, {Name: "所有文件", Extensions: []string{"*"}}},
	"audioimage": {{
		Name:       "音频与图片",
		Extensions: []string{"wav", "mp3", "flac", "png", "jpg", "jpeg"},
	}, {Name: "所有文件", Extensions: []string{"*"}}},
}

// PickDir shows the folder dialog for the output folder.
func (b *Bridge) PickDir(current string) string {
	start := strings.TrimSpace(current)
	if start == "" {
		start = b.outputDir()
	}
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Title:       "选择输出文件夹",
		DefaultPath: start,
		Directory:   true,
	})
	if err != nil {
		return jsonError(err)
	}
	if len(paths) == 0 {
		return jsonString(map[string]any{"path": ""})
	}
	return jsonString(map[string]any{"path": paths[0]})
}

// OpenPath opens one of the app's folders or its log with the system.
func (b *Bridge) OpenPath(kind string) string {
	targets := b.paths()
	target, ok := targets[kind]
	if !ok {
		return jsonError(fmt.Errorf("未知路径：%s", kind))
	}
	if kind == "output" {
		_ = os.MkdirAll(target, 0o755)
	}
	if kind == "log" {
		if _, err := os.Stat(target); err != nil {
			_ = os.MkdirAll(filepath.Dir(target), 0o755)
			_, _ = os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
		}
	}
	if err := b.svc.OpenPath(target); err != nil {
		return jsonError(err)
	}
	return okJSON()
}

// OpenExternal opens an http or https link in the browser.
func (b *Bridge) OpenExternal(url string) string {
	u := strings.TrimSpace(url)
	if !strings.HasPrefix(u, "https://") && !strings.HasPrefix(u, "http://") {
		return jsonError(fmt.Errorf("只能打开网页链接"))
	}
	if err := mygo.Shell.OpenExternal(u); err != nil {
		return jsonError(err)
	}
	return okJSON()
}

// RefreshModels rereads the model folders and answers with fresh state.
func (b *Bridge) RefreshModels() string {
	b.mu.Lock()
	b.st = b.effectiveLocked()
	_ = b.saveLocked()
	b.mu.Unlock()
	return b.State()
}

// ClearCache removes the intermediate files under the data directory.
func (b *Bridge) ClearCache() string {
	b.mu.Lock()
	running := b.running
	b.mu.Unlock()
	if running {
		return jsonError(fmt.Errorf("任务运行中，暂时不能清理中间文件。"))
	}
	res, err := mygo.Dialog.Message(mygo.MessageOptions{
		Type:               mygo.MessageQuestion,
		Title:              "清理中间文件",
		Message:            "将删除缓存和中间字幕，不会删除输出文件。继续吗？",
		Buttons:            []string{"取消", "清理"},
		DefaultButton:      0,
		CancelButton:       0,
		DestructiveButtons: []int{1},
	})
	if err != nil {
		return jsonError(err)
	}
	if res.Button != 1 {
		return jsonString(map[string]any{"ok": false, "cancelled": true})
	}
	cache := filepath.Join(b.svc.DataDir(), "cache")
	if err := os.RemoveAll(cache); err != nil {
		return jsonError(fmt.Errorf("清理失败：%w", err))
	}
	if err := os.MkdirAll(cache, 0o755); err != nil {
		return jsonError(err)
	}
	return okJSON()
}
