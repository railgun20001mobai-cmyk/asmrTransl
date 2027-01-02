package translate

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/tools"
)

// ServerOptions describes the local model server to start.
type ServerOptions struct {
	// Executable is the llama-server program.
	Executable string
	// ModelPath is the model file, already resolved to a full path.
	ModelPath string
	// Template is the command template, as the original param.txt holds it.
	Template string
	// GPULayers is how many layers go to the GPU.
	GPULayers int
	// Dir is the working directory of the server.
	Dir string
	// Log receives the server's output lines.
	Log func(string)
}

// Server is a running local model server.
type Server struct {
	cmd     *exec.Cmd
	baseURL string
	port    int
	log     func(string)
	once    sync.Once
}

// FreePort returns a port nothing listens on.
func FreePort() (int, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, fmt.Errorf("translate: 找不到可用端口：%w", err)
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port, nil
}

var placeholder = regexp.MustCompile(`\$[A-Za-z_]+`)

// BuildServerCommand turns a template into the command that starts the
// server, the way the original does: it fills the model, the port and the
// GPU layers in, and leaves no placeholder behind.
func BuildServerCommand(o ServerOptions, port int) ([]string, error) {
	command := tools.SplitTemplate(o.Template)
	if len(command) == 0 {
		return nil, fmt.Errorf("translate: llama 参数模板为空")
	}
	model := o.ModelPath
	layers := fmt.Sprintf("%d", o.GPULayers)
	for i, token := range command {
		token = strings.ReplaceAll(token, `llama/$model_file`, model)
		token = strings.ReplaceAll(token, `llama\$model_file`, model)
		token = strings.ReplaceAll(token, "$model_file", model)
		token = strings.ReplaceAll(token, "$num_layers", layers)
		token = strings.ReplaceAll(token, "$port", fmt.Sprintf("%d", port))
		command[i] = token
	}
	for _, token := range command {
		if placeholder.MatchString(token) {
			return nil, fmt.Errorf("translate: llama 参数模板里有未替换的占位符：%s", token)
		}
	}
	command[0] = o.Executable
	command = tools.SetOption(command, []string{"--model", "-m"}, "--model", model)
	command = tools.SetOption(command, []string{"--port"}, "--port", fmt.Sprintf("%d", port))
	if o.GPULayers > 0 {
		command = tools.SetOption(command, []string{"--n-gpu-layers", "-ngl"}, "--n-gpu-layers", layers)
	}
	command = applyModelRuntimeDefaults(command, model)
	return command, nil
}

// applyModelRuntimeDefaults adds the llama-server flags a model family
// needs, unless the user's template already set them:
//
//   - TranslateGemma's GGUF chat template wants structured content, so
//     llama-server has to use its built-in gemma template; --no-jinja
//     must come with it or the template is parsed as invalid jinja;
//   - Hy-MT3 / TranslateGemma / PLaMo declare very large native contexts;
//     capping at 8192 keeps the KV cache from eating the whole GPU;
//   - PLaMo's GGUF jinja template needs extra parameters, while actual
//     translation goes through /v1/completions. --no-jinja with the
//     built-in chatml template keeps health checks and /v1/chat working.
func applyModelRuntimeDefaults(command []string, modelPath string) []string {
	name := strings.ToLower(baseName(modelPath))
	hasTemplate := tools.HasOption(command, "--chat-template", "--chat-template-file")
	if strings.Contains(name, "translategemma") && !hasTemplate {
		command = append(command, "--no-jinja", "--chat-template", "gemma")
		hasTemplate = true
	}
	if (strings.Contains(name, "hy-mt3") || strings.Contains(name, "translategemma") || strings.Contains(name, "plamo")) &&
		!tools.HasOption(command, "-c", "--ctx-size") {
		command = append(command, "-c", "8192")
	}
	if strings.Contains(name, "plamo") && !hasTemplate {
		command = append(command, "--no-jinja", "--chat-template", "chatml")
	}
	return command
}

// StartServer starts the local model server on a free port.
func StartServer(ctx context.Context, o ServerOptions) (*Server, error) {
	if o.Executable == "" {
		return nil, fmt.Errorf("translate: 未找到 llama-server")
	}
	if o.ModelPath == "" {
		return nil, fmt.Errorf("translate: 未选择本地模型")
	}
	if info, err := os.Stat(o.ModelPath); err != nil || info.IsDir() {
		return nil, fmt.Errorf("translate: 本地模型不存在：%s", o.ModelPath)
	}
	port, err := FreePort()
	if err != nil {
		return nil, err
	}
	command, err := BuildServerCommand(o, port)
	if err != nil {
		return nil, err
	}
	cmd := exec.CommandContext(ctx, command[0], command[1:]...)
	if o.Dir != "" {
		cmd.Dir = o.Dir
	}
	hideWindow(cmd)
	log := o.Log
	if log == nil {
		log = func(string) {}
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("translate: llama-server：%w", err)
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return nil, fmt.Errorf("translate: llama-server：%w", err)
	}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("translate: 启动 llama-server 失败：%w", err)
	}
	s := &Server{cmd: cmd, port: port, baseURL: fmt.Sprintf("http://127.0.0.1:%d/v1", port), log: log}
	go func() {
		buf := make([]byte, 4096)
		for {
			n, err := stdout.Read(buf)
			if n > 0 {
				for _, line := range strings.Split(strings.TrimRight(string(buf[:n]), "\r\n"), "\n") {
					if strings.TrimSpace(line) != "" {
						log(line)
					}
				}
			}
			if err != nil {
				return
			}
		}
	}()
	go func() {
		buf := make([]byte, 4096)
		for {
			n, err := stderr.Read(buf)
			if n > 0 {
				for _, line := range strings.Split(strings.TrimRight(string(buf[:n]), "\r\n"), "\n") {
					if strings.TrimSpace(line) != "" {
						log(line)
					}
				}
			}
			if err != nil {
				return
			}
		}
	}()
	return s, nil
}

// BaseURL is the API address of the running server.
func (s *Server) BaseURL() string { return s.baseURL }

// WaitReady waits until the server answers, or the timeout passes.
func (s *Server) WaitReady(ctx context.Context, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	client := &http.Client{Timeout: 2 * time.Second}
	for {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		for _, path := range []string{"/health", "/v1/models"} {
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("http://127.0.0.1:%d%s", s.port, path), nil)
			if err != nil {
				return err
			}
			if resp, err := client.Do(req); err == nil {
				resp.Body.Close()
				if resp.StatusCode < 500 {
					return nil
				}
			}
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("translate: 本地模型在 %s 内没有启动", timeout)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(500 * time.Millisecond):
		}
	}
}

// Stop ends the server.
func (s *Server) Stop() error {
	var err error
	s.once.Do(func() {
		if s.cmd == nil || s.cmd.Process == nil {
			return
		}
		if s.cmd.ProcessState != nil && s.cmd.ProcessState.Exited() {
			return
		}
		err = s.cmd.Process.Kill()
		_ = s.cmd.Wait()
	})
	return err
}

// ModelDir returns the folder the local models are kept in, under the
// app's directory.
func ModelDir(appDir string) string { return filepath.Join(appDir, "llama") }
