package frontend

import (
	"context"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/app"
	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/history"
	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/tools"
)

var mediaFilters = []app.FileFilter{
	{Name: "音频、视频与字幕", Extensions: []string{
		"mp4", "mkv", "mov", "avi", "flv", "webm", "ts", "m4v",
		"wav", "mp3", "flac", "m4a", "aac", "ogg", "opus",
		"srt", "vtt", "lrc", "txt",
	}},
	{Name: "所有文件", Extensions: []string{"*"}},
}

var subtitleFilters = []app.FileFilter{
	{Name: "字幕与文本", Extensions: []string{"srt", "vtt", "lrc", "ass", "txt"}},
	{Name: "所有文件", Extensions: []string{"*"}},
}

var videoFilters = []app.FileFilter{
	{Name: "视频", Extensions: []string{"mp4", "mkv", "mov", "avi", "flv", "webm", "ts", "m4v"}},
	{Name: "所有文件", Extensions: []string{"*"}},
}

var audioImageFilters = []app.FileFilter{
	{Name: "音频与图片", Extensions: []string{"wav", "mp3", "flac", "m4a", "png", "jpg", "jpeg"}},
	{Name: "所有文件", Extensions: []string{"*"}},
}

// appendPaths adds the paths the user picked to a list, on the window's
// thread.
func (st *State) appendPaths(target func() []string, set func([]string), title string, filters []app.FileFilter) {
	go func() {
		paths, err := st.svc.PickFiles(title, filters, true)
		st.OnMain(func() {
			if err != nil {
				st.Status.Set("选择文件失败：" + err.Error())
				return
			}
			if len(paths) == 0 {
				return
			}
			seen := map[string]bool{}
			out := make([]string, 0, len(target())+len(paths))
			for _, p := range append(append([]string(nil), target()...), paths...) {
				if p == "" || seen[p] {
					continue
				}
				seen[p] = true
				out = append(out, p)
			}
			set(out)
			st.Status.Set("已选择 " + strconv.Itoa(len(paths)) + " 个文件")
		})
	}()
}

// PickInputs asks for the files a run works on.
func (st *State) PickInputs() {
	st.appendPaths(st.Inputs.Peek, st.Inputs.Set, "选择要处理的文件", mediaFilters)
}

// PickToolInputs asks for the files a tool works on.
func (st *State) PickToolInputs() {
	st.appendPaths(st.ToolInputs.Peek, st.ToolInputs.Set, "选择文件", mediaFilters)
}

// PickToolSubtitles asks for the subtitle files of a subtitle synthesis.
func (st *State) PickToolSubtitles() {
	st.appendPaths(st.ToolSubtitles.Peek, st.ToolSubtitles.Set, "选择字幕文件", subtitleFilters)
}

// PickOutputDir asks for the folder runs write to.
func (st *State) PickOutputDir() {
	go func() {
		dir, err := st.svc.PickDir("选择输出文件夹")
		st.OnMain(func() {
			if err != nil {
				st.Status.Set("选择文件夹失败：" + err.Error())
				return
			}
			if dir == "" {
				return
			}
			st.OutputDir.Set(dir)
			st.Status.Set("输出文件夹已更改")
		})
	}()
}

// AddLink puts the link the user typed into the inputs.
func (st *State) AddLink() {
	link := strings.TrimSpace(st.LinkDraft.Peek())
	if link == "" {
		return
	}
	st.Inputs.Update(func(paths []string) []string {
		for _, p := range paths {
			if p == link {
				return paths
			}
		}
		return append(append([]string(nil), paths...), link)
	})
	st.LinkDraft.Set("")
	st.Status.Set("已添加链接")
}

// StartRun saves the settings and puts the inputs in the queue.
func (st *State) StartRun() {
	if err := st.Save(); err != nil {
		return
	}
	inputs := st.Inputs.Peek()
	if len(inputs) == 0 {
		st.Status.Set("请先添加要处理的文件或链接")
		return
	}
	st.svc.Enqueue(inputs)
	st.Inputs.Set(nil)
	st.Page.Set("任务队列")
	st.Status.Set("已加入队列：" + strconv.Itoa(len(inputs)) + " 个任务")
}

// CancelAll stops every task that waits or runs.
func (st *State) CancelAll() {
	st.svc.Queue().CancelAll()
	st.svc.CancelTools()
	st.Status.Set("已取消全部任务")
}

// ClearFinished drops the tasks that ended.
func (st *State) ClearFinished() {
	st.svc.Queue().ClearFinished()
	st.Status.Set("已清理完成的任务")
}

// TestTranslate sends one line to the translation model.
func (st *State) TestTranslate() {
	if st.Testing.Peek() {
		return
	}
	st.Testing.Set(true)
	st.TestResult.Set("正在测试…")
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
		defer cancel()
		text, err := st.svc.TestTranslate(ctx)
		st.OnMain(func() {
			st.Testing.Set(false)
			if err != nil {
				st.TestResult.Set("测试失败：" + err.Error())
				st.Status.Set("翻译测试失败")
				return
			}
			st.TestResult.Set("测试成功：" + text)
			st.Status.Set("翻译测试成功")
		})
	}()
}

// StartTool runs one of the tools.
func (st *State) StartTool(kind app.ToolKind) {
	req := app.ToolRequest{
		Inputs:       st.ToolInputs.Peek(),
		Subtitles:    st.ToolSubtitles.Peek(),
		Start:        st.ClipStart.Peek(),
		End:          st.ClipEnd.Peek(),
		SubtitleType: valueOf(subtitleTypes, st.SubtitleType.Peek()),
		Font:         st.Font.Peek(),
		Prompt:       st.ToolPrompt.Peek(),
	}
	if err := st.Save(); err != nil {
		return
	}
	job, err := st.svc.StartTool(kind, req)
	if err != nil {
		st.Status.Set(kind.Label() + "无法开始：" + err.Error())
		return
	}
	st.Status.Set(job.Title + " 已开始")
}

// CancelTool stops a tool run.
func (st *State) CancelTool(id string) {
	st.svc.CancelTool(id)
	st.Status.Set("已取消")
}

// ClearTools drops the tool runs that ended.
func (st *State) ClearTools() {
	st.svc.ClearTools()
	st.Status.Set("已清理工具任务")
}

// SaveDictNow writes the dictionary.
func (st *State) SaveDictNow() {
	if err := st.SaveDict(); err != nil {
		return
	}
	st.Status.Set("词典已保存")
}

// ClearLogs empties the log the page shows.
func (st *State) ClearLogs() {
	st.svc.Log().Clear()
	st.RefreshLogs()
	st.Status.Set("日志已清空")
}

// OpenPath opens a file or folder with its default program.
func (st *State) OpenPath(path string) {
	if strings.TrimSpace(path) == "" {
		st.Status.Set("没有可打开的路径")
		return
	}
	go func() {
		err := st.svc.OpenPath(path)
		st.OnMain(func() {
			if err != nil {
				st.Status.Set("打开失败：" + err.Error())
			}
		})
	}()
}

// OpenOutputDir opens the folder runs write to.
func (st *State) OpenOutputDir() { st.OpenPath(st.svc.OutputDir()) }

// OpenDictDir opens the folder the dictionary files are in.
func (st *State) OpenDictDir() { st.OpenPath(st.svc.DictDir()) }

// OpenLogFile opens the log file.
func (st *State) OpenLogFile() { st.OpenPath(st.svc.Log().Path()) }

// OpenModelDir opens the folder a kind of model is kept in.
func (st *State) OpenModelDir(kind tools.Kind) {
	st.OpenPath(st.svc.ModelDir(kind))
}

// ReRun puts a recorded run's input back in the queue.
func (st *State) ReRun(e history.Entry) {
	input := strings.TrimSpace(e.Input)
	if input == "" {
		st.Status.Set("这条记录没有可重新运行的输入")
		return
	}
	st.svc.Enqueue([]string{input})
	st.Page.Set("任务队列")
	st.Status.Set("已重新加入队列：" + e.Title)
}

// ClearHistory empties the history board.
func (st *State) ClearHistory() {
	st.svc.ClearHistory()
	st.Status.Set("历史记录已清空")
}

// OpenTaskOutput opens the folder of a finished task's first output.
func (st *State) OpenTaskOutput(path string) {
	if path == "" {
		return
	}
	st.OpenPath(filepath.Dir(path))
}

// RevealInFolder shows a file in the file manager.
func (st *State) RevealInFolder(path string) {
	if strings.TrimSpace(path) == "" {
		return
	}
	go func() {
		err := st.svc.RevealPath(path)
		st.OnMain(func() {
			if err != nil {
				st.Status.Set("定位失败：" + err.Error())
			}
		})
	}()
}
