package app

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/config"
	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/history"
	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/media"
	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/subtitle"
	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/task"
	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/tools"
	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/translate"
)

// ToolKind is one of the tools on the tools page.
type ToolKind string

// The tools a user can run on their own.
const (
	ToolSeparate  ToolKind = "separate"
	ToolClip      ToolKind = "clip"
	ToolSynth     ToolKind = "synth"
	ToolAudio     ToolKind = "audio"
	ToolSummarize ToolKind = "summarize"
)

// Label names a tool for the user.
func (k ToolKind) Label() string {
	switch k {
	case ToolSeparate:
		return "人声分离"
	case ToolClip:
		return "视频切片"
	case ToolSynth:
		return "字幕合成"
	case ToolAudio:
		return "音频合成"
	case ToolSummarize:
		return "字幕总结"
	default:
		return string(k)
	}
}

// ToolRequest is what a tool run needs.
type ToolRequest struct {
	// Inputs are the media or subtitle files the tool works on.
	Inputs []string
	// Subtitles are the subtitle files of a subtitle synthesis.
	Subtitles []string
	// Start and End are the times of a cut.
	Start, End string
	// SubtitleType is "hard" or "soft".
	SubtitleType string
	// Font is a font file or family name for burned-in subtitles.
	Font string
	// Prompt overrides the summary prompt.
	Prompt string
}

// ToolJob is one tool run.
type ToolJob struct {
	ID       string
	Kind     ToolKind
	Title    string
	State    task.State
	Message  string
	Progress float64
	Outputs  []string
	Error    string
}

// StartTool runs a tool in the background and returns its job.
func (s *Service) StartTool(kind ToolKind, req ToolRequest) (ToolJob, error) {
	if err := validateToolRequest(kind, req); err != nil {
		return ToolJob{}, err
	}
	s.toolMu.Lock()
	s.toolSeq++
	job := &ToolJob{
		ID:      fmt.Sprintf("tool%d", s.toolSeq),
		Kind:    kind,
		Title:   toolTitle(kind, req),
		State:   task.Running,
		Message: "准备",
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.toolCancels[job.ID] = cancel
	s.toolJobs = append(s.toolJobs, job)
	snapshot := s.toolSnapshotLocked()
	s.toolMu.Unlock()
	s.notifyTools(snapshot)
	go s.runTool(ctx, job.ID, kind, req)
	return *job, nil
}

func toolTitle(kind ToolKind, req ToolRequest) string {
	if len(req.Inputs) == 0 {
		return kind.Label()
	}
	return fmt.Sprintf("%s：%s", kind.Label(), filepath.Base(req.Inputs[0]))
}

func validateToolRequest(kind ToolKind, req ToolRequest) error {
	if len(req.Inputs) == 0 {
		return fmt.Errorf("app: 没有选择文件")
	}
	switch kind {
	case ToolSynth:
		if len(req.Subtitles) != len(req.Inputs) {
			return fmt.Errorf("app: 视频与字幕文件数量需要一致")
		}
	case ToolAudio:
		var audio, images int
		for _, in := range req.Inputs {
			switch {
			case media.IsAudio(in):
				audio++
			case media.IsImage(in):
				images++
			}
		}
		if audio == 0 || audio != images {
			return fmt.Errorf("app: 音频与图片数量需要一致")
		}
	case ToolClip:
		if strings.TrimSpace(req.Start) == "" || strings.TrimSpace(req.End) == "" {
			return fmt.Errorf("app: 请填写开始与结束时间")
		}
	}
	return nil
}

func (s *Service) toolSnapshotLocked() []ToolJob {
	out := make([]ToolJob, 0, len(s.toolJobs))
	for _, j := range s.toolJobs {
		out = append(out, *j)
	}
	return out
}

// ToolJobs returns the tool runs, oldest first.
func (s *Service) ToolJobs() []ToolJob {
	s.toolMu.Lock()
	defer s.toolMu.Unlock()
	return s.toolSnapshotLocked()
}

// SubscribeTools calls fn with the tool runs whenever they change, and
// returns the function that stops it.
func (s *Service) SubscribeTools(fn func([]ToolJob)) func() {
	s.toolMu.Lock()
	id := s.toolNextSub
	s.toolNextSub++
	s.toolSubs[id] = fn
	snapshot := s.toolSnapshotLocked()
	s.toolMu.Unlock()
	fn(snapshot)
	return func() {
		s.toolMu.Lock()
		delete(s.toolSubs, id)
		s.toolMu.Unlock()
	}
}

func (s *Service) notifyTools(snapshot []ToolJob) {
	s.toolMu.Lock()
	subs := make([]func([]ToolJob), 0, len(s.toolSubs))
	for _, fn := range s.toolSubs {
		subs = append(subs, fn)
	}
	s.toolMu.Unlock()
	for _, fn := range subs {
		fn(snapshot)
	}
}

func (s *Service) updateTool(id string, fn func(j *ToolJob)) {
	s.toolMu.Lock()
	for _, j := range s.toolJobs {
		if j.ID == id {
			fn(j)
		}
	}
	snapshot := s.toolSnapshotLocked()
	s.toolMu.Unlock()
	s.notifyTools(snapshot)
}

// CancelTool stops a tool run.
func (s *Service) CancelTool(id string) {
	s.toolMu.Lock()
	if cancel, ok := s.toolCancels[id]; ok {
		cancel()
	}
	s.toolMu.Unlock()
}

// CancelTools stops every tool run.
func (s *Service) CancelTools() {
	s.toolMu.Lock()
	for _, cancel := range s.toolCancels {
		cancel()
	}
	s.toolMu.Unlock()
}

// ClearTools drops the tool runs that ended.
func (s *Service) ClearTools() {
	s.toolMu.Lock()
	kept := s.toolJobs[:0]
	for _, j := range s.toolJobs {
		if j.State == task.Running {
			kept = append(kept, j)
		}
	}
	s.toolJobs = kept
	snapshot := s.toolSnapshotLocked()
	s.toolMu.Unlock()
	s.notifyTools(snapshot)
}

func (s *Service) runTool(ctx context.Context, id string, kind ToolKind, req ToolRequest) {
	cfg := s.Config()
	start := time.Now()
	outputs, err := s.runToolOnce(ctx, kind, req, cfg, func(message string, fraction float64) {
		s.updateTool(id, func(j *ToolJob) {
			j.Message = message
			j.Progress = fraction
		})
	})
	s.toolMu.Lock()
	delete(s.toolCancels, id)
	s.toolMu.Unlock()
	s.updateTool(id, func(j *ToolJob) {
		j.Progress = 1
		switch {
		case err == nil:
			j.State = task.Done
			j.Message = "完成"
			j.Outputs = outputs
		case ctx.Err() != nil:
			j.State = task.Canceled
			j.Message = "已取消"
		default:
			j.State = task.Failed
			j.Message = "失败"
			j.Error = err.Error()
		}
	})
	entry := history.Entry{
		Kind: string(kind), Title: toolTitle(kind, req),
		StartedAt: start, FinishedAt: time.Now(), State: stateOf(ctx, err),
	}
	if len(req.Inputs) > 0 {
		entry.Input = req.Inputs[0]
	}
	if err == nil {
		entry.Outputs = outputs
	} else {
		entry.Error = err.Error()
	}
	s.recordRun(entry)
	if err == nil {
		s.log.Infof("tools", "%s 完成，输出 %d 个文件", kind.Label(), len(outputs))
	} else if ctx.Err() == nil {
		s.log.Errorf("tools", "%s 失败：%v", kind.Label(), err)
	}
}

func (s *Service) runToolOnce(ctx context.Context, kind ToolKind, req ToolRequest, cfg config.Config, report func(string, float64)) ([]string, error) {
	logLine := func(source string) func(string) {
		return func(line string) {
			s.log.Debugf(source, "%s", line)
		}
	}
	switch kind {
	case ToolSeparate:
		executable, err := s.resolver.Find(tools.Separate)
		if err != nil {
			return nil, err
		}
		model := cfg.SeparateModel
		if model == "" {
			return nil, fmt.Errorf("app: 未选择分离模型")
		}
		if !filepath.IsAbs(model) {
			model = filepath.Join(s.resolver.Dir(tools.Separate), model)
		}
		var outputs []string
		for i, in := range req.Inputs {
			report(fmt.Sprintf("分离 %d/%d", i+1, len(req.Inputs)), float64(i)/float64(len(req.Inputs)))
			if err := media.Separate(ctx, s.runner, media.SeparateOptions{
				Executable: executable,
				Model:      model,
				Template:   cfg.SeparateArgs,
				Input:      in,
				Dir:        s.appDir,
			}, logLine("separate")); err != nil {
				return nil, err
			}
			outputs = append(outputs, in)
		}
		return outputs, nil

	case ToolClip:
		ffmpeg, err := s.resolver.Find(tools.FFmpeg)
		if err != nil {
			return nil, err
		}
		var outputs []string
		for i, in := range req.Inputs {
			report(fmt.Sprintf("切片 %d/%d", i+1, len(req.Inputs)), float64(i)/float64(len(req.Inputs)))
			out := media.ClipOutputPath(in)
			if err := media.Clip(ctx, s.runner, ffmpeg, in, req.Start, req.End, out, logLine("ffmpeg")); err != nil {
				return nil, err
			}
			outputs = append(outputs, out)
		}
		return outputs, nil

	case ToolSynth:
		ffmpeg, err := s.resolver.Find(tools.FFmpeg)
		if err != nil {
			return nil, err
		}
		var outputs []string
		for i, video := range req.Inputs {
			report(fmt.Sprintf("合成 %d/%d", i+1, len(req.Inputs)), float64(i)/float64(len(req.Inputs)))
			out := media.SynthOutputPath(video)
			if req.SubtitleType == "soft" {
				err = media.SynthSoft(ctx, s.runner, ffmpeg, video, req.Subtitles[i], out, logLine("ffmpeg"))
			} else {
				err = media.SynthHard(ctx, s.runner, ffmpeg, video, req.Subtitles[i], req.Font, out, logLine("ffmpeg"))
			}
			if err != nil {
				return nil, err
			}
			outputs = append(outputs, out)
		}
		return outputs, nil

	case ToolAudio:
		ffmpeg, err := s.resolver.Find(tools.FFmpeg)
		if err != nil {
			return nil, err
		}
		var audios, images []string
		for _, in := range req.Inputs {
			switch {
			case media.IsAudio(in):
				audios = append(audios, in)
			case media.IsImage(in):
				images = append(images, in)
			}
		}
		sort.Strings(audios)
		sort.Strings(images)
		var outputs []string
		for i, audio := range audios {
			report(fmt.Sprintf("合成 %d/%d", i+1, len(audios)), float64(i)/float64(len(audios)))
			out := media.AudioSynthOutputPath(audio)
			if err := media.AudioImage(ctx, s.runner, ffmpeg, audio, images[i], out, logLine("ffmpeg")); err != nil {
				return nil, err
			}
			outputs = append(outputs, out)
		}
		return outputs, nil

	case ToolSummarize:
		var outputs []string
		prompt := strings.TrimSpace(req.Prompt)
		if prompt == "" {
			prompt = cfg.SummarizePrompt
		}
		for i, in := range req.Inputs {
			report(fmt.Sprintf("总结 %d/%d", i+1, len(req.Inputs)), float64(i)/float64(len(req.Inputs)))
			cues, err := subtitle.ReadFile(in)
			if err != nil {
				return nil, err
			}
			var b strings.Builder
			for _, c := range cues {
				fmt.Fprintf(&b, "[%s] %s\n", subtitle.FormatLRCTimestamp(c.Start), c.Text)
			}
			client := translate.NewClient(cfg.APIBaseURL, cfg.APIKey, cfg.APIModel, cfg.Proxy)
			summary, err := client.Chat(ctx, []translate.Message{
				{Role: "user", Content: prompt + "\n\n" + b.String()},
			}, 0.7)
			if err != nil {
				return nil, err
			}
			out := in + ".summary.txt"
			if err := os.WriteFile(out, []byte(summary), 0o644); err != nil {
				return nil, fmt.Errorf("app: 写入总结失败：%w", err)
			}
			outputs = append(outputs, out)
		}
		return outputs, nil
	}
	return nil, fmt.Errorf("app: 未知工具 %s", kind)
}
