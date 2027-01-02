// Package tools finds the external programs the pipeline runs and runs
// them, streaming what they print.
package tools

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	subtitlepkg "github.com/railgun20001mobai-cmyk/asmrTransl/backend/subtitle"
)

// Kind is an external program the app uses.
type Kind string

// The programs the app looks for.
const (
	FFmpeg   Kind = "ffmpeg"
	FFprobe  Kind = "ffprobe"
	YTDLP    Kind = "yt-dlp"
	ASR      Kind = "crispasr"
	Llama    Kind = "llama-server"
	Separate Kind = "separate"
)

// Label names a kind for the user.
func (k Kind) Label() string {
	switch k {
	case FFmpeg:
		return "ffmpeg"
	case FFprobe:
		return "ffprobe"
	case YTDLP:
		return "yt-dlp"
	case ASR:
		return "CrispASR"
	case Llama:
		return "llama-server"
	case Separate:
		return "人声分离程序"
	default:
		return string(k)
	}
}

// exeName is the program's file name on this system.
func (k Kind) exeName() string {
	name := string(k)
	if runtime.GOOS == "windows" {
		return name + ".exe"
	}
	return name
}

// Subdir is the folder of the app's directory the program is kept in.
func (k Kind) Subdir() string { return k.appSubdir() }

// appSubdir is the folder of the app's directory the program is looked
// for in, as the original layout keeps them.
func (k Kind) appSubdir() string {
	switch k {
	case ASR:
		return "crispasr"
	case Llama:
		return "llama"
	case Separate:
		return "separate"
	case FFmpeg, FFprobe:
		return "ffmpeg"
	default:
		return "bin"
	}
}

// Resolver finds programs: the path the user set first, then the model
// folder the program belongs to, then the app's own folder, then PATH.
type Resolver struct {
	appDir     string
	configured map[Kind]string
	modelDirs  map[Kind]string
}

// NewResolver returns a resolver that looks in appDir for the programs
// and takes the paths the user set from configured.
func NewResolver(appDir string, configured map[Kind]string) *Resolver {
	c := make(map[Kind]string, len(configured))
	for k, v := range configured {
		c[k] = strings.TrimSpace(v)
	}
	return &Resolver{appDir: appDir, configured: c, modelDirs: map[Kind]string{}}
}

// WithConfigured returns a resolver with other user-set paths.
func (r *Resolver) WithConfigured(configured map[Kind]string) *Resolver {
	next := NewResolver(r.appDir, configured)
	next.modelDirs = r.modelDirs
	return next
}

// WithModelDirs returns a resolver that reads a kind's program and models
// from another folder, as the installed VoiceTransl build's, before its
// own.
func (r *Resolver) WithModelDirs(dirs map[Kind]string) *Resolver {
	next := NewResolver(r.appDir, r.configured)
	next.modelDirs = make(map[Kind]string, len(dirs))
	for k, v := range dirs {
		if d := strings.TrimSpace(v); d != "" {
			next.modelDirs[k] = d
		}
	}
	return next
}

// AppDir is the directory the app looks in for its own programs.
func (r *Resolver) AppDir() string { return r.appDir }

// Dir is the folder a kind's program and models are read from: the model
// folder when one is set, the app's own subfolder otherwise. FFprobe
// shares ffmpeg's folder.
func (r *Resolver) Dir(kind Kind) string {
	key := kind
	if kind == FFprobe {
		key = FFmpeg
	}
	if d := r.modelDirs[key]; d != "" {
		return d
	}
	return filepath.Join(r.appDir, kind.appSubdir())
}

// Find returns the path of a program, or an error naming where it looked.
func (r *Resolver) Find(kind Kind) (string, error) {
	if p := r.configured[kind]; p != "" {
		if info, err := os.Stat(p); err == nil && !info.IsDir() {
			return p, nil
		}
		return "", fmt.Errorf("tools: %s 不存在：%s", kind.Label(), p)
	}
	var candidates []string
	if d := r.modelDirs[kind]; d != "" {
		candidates = append(candidates, filepath.Join(d, kind.exeName()))
	}
	if r.appDir != "" {
		candidates = append(candidates,
			filepath.Join(r.appDir, kind.appSubdir(), kind.exeName()),
			filepath.Join(r.appDir, kind.exeName()),
		)
	}
	for _, c := range candidates {
		if info, err := os.Stat(c); err == nil && !info.IsDir() {
			return c, nil
		}
	}
	if p, err := exec.LookPath(kind.exeName()); err == nil {
		return p, nil
	}
	return "", fmt.Errorf("tools: 未找到 %s（可在设置里填写路径，或放到模型目录 %s）", kind.Label(), r.Dir(kind))
}

// Available reports whether a program can be found.
func (r *Resolver) Available(kind Kind) bool {
	_, err := r.Find(kind)
	return err == nil
}

// Runner runs a program and hands its output line by line to onLine.
type Runner interface {
	Run(ctx context.Context, name string, args []string, dir string, onLine func(string)) error
}

// ExecRunner runs programs as child processes of the app.
type ExecRunner struct{}

// Run starts name with args in dir, calls onLine with each line it
// prints, and waits for it. A cancelled context stops the program.
func (ExecRunner) Run(ctx context.Context, name string, args []string, dir string, onLine func(string)) error {
	if name == "" {
		return errors.New("tools: 未指定要运行的程序")
	}
	cmd := exec.CommandContext(ctx, name, args...)
	if dir != "" {
		cmd.Dir = dir
	}
	hideWindow(cmd)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("tools: %s: %w", name, err)
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return fmt.Errorf("tools: %s: %w", name, err)
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("tools: 启动 %s 失败：%w", name, err)
	}
	var wg sync.WaitGroup
	read := func(r io.Reader) {
		defer wg.Done()
		sc := bufio.NewScanner(r)
		sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
		for sc.Scan() {
			line := strings.TrimRight(subtitlepkg.DecodeStreamLine(sc.Bytes()), "\r")
			if onLine != nil && strings.TrimSpace(line) != "" {
				onLine(line)
			}
		}
	}
	wg.Add(2)
	go read(stdout)
	go read(stderr)
	wg.Wait()
	if err := cmd.Wait(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("tools: %s 退出异常：%w", name, err)
	}
	return nil
}

// SplitTemplate splits a command template into arguments, keeping quoted
// parts together. A backslash is a path separator, not an escape.
func SplitTemplate(value string) []string {
	var out []string
	var cur strings.Builder
	quote := rune(0)
	started := false
	for _, r := range value {
		switch {
		case quote != 0:
			if r == quote {
				quote = 0
				continue
			}
			cur.WriteRune(r)
		case r == '"' || r == '\'':
			quote = r
			started = true
		case r == ' ' || r == '\t' || r == '\n' || r == '\r':
			if started || cur.Len() > 0 {
				out = append(out, cur.String())
				cur.Reset()
				started = false
			}
		default:
			cur.WriteRune(r)
		}
	}
	if started || cur.Len() > 0 {
		out = append(out, cur.String())
	}
	return out
}

// SetOption sets an option in a split command, replacing the value of the
// first of optionNames it finds, or appending preferred with value.
func SetOption(command []string, optionNames []string, preferred, value string) []string {
	for i, token := range command {
		for _, name := range optionNames {
			if token == name {
				if i+1 < len(command) {
					command[i+1] = value
				} else {
					command = append(command, value)
				}
				return command
			}
			if strings.HasPrefix(token, name+"=") {
				command[i] = preferred + "=" + value
				return command
			}
		}
	}
	return append(command, preferred, value)
}

// HasOption reports whether a split command holds one of the options.
func HasOption(command []string, optionNames ...string) bool {
	for _, token := range command {
		for _, name := range optionNames {
			if token == name || strings.HasPrefix(token, name+"=") {
				return true
			}
		}
	}
	return false
}

// FormatCommand writes a command the way a shell would take it.
func FormatCommand(name string, args []string) string {
	parts := make([]string, 0, len(args)+1)
	parts = append(parts, name)
	parts = append(parts, args...)
	for i, p := range parts {
		if strings.ContainsAny(p, " \t\"") {
			parts[i] = `"` + strings.ReplaceAll(p, `"`, `\"`) + `"`
		}
	}
	return strings.Join(parts, " ")
}
