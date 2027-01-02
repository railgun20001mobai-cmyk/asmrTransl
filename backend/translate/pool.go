package translate

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Pool keeps one local llama-server alive across the files of a batch.
// Starting a 12 GB model per file dominates serial runs; the shared
// server is started on first use and stopped when the batch ends, or
// earlier when transcription needs the GPU memory.
type Pool struct {
	mu     sync.Mutex
	opts   ServerOptions
	server *Server
}

// NewPool returns a pool that starts servers with opts.
func NewPool(opts ServerOptions) *Pool { return &Pool{opts: opts} }

// Ensure returns the running server, starting it when there is none.
func (p *Pool) Ensure(ctx context.Context) (*Server, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.server != nil {
		return p.server, nil
	}
	s, err := StartServer(ctx, p.opts)
	if err != nil {
		return nil, err
	}
	p.server = s
	return s, nil
}

// Stop stops the shared server if one is running.
func (p *Pool) Stop() {
	p.mu.Lock()
	s := p.server
	p.server = nil
	p.mu.Unlock()
	if s != nil {
		_ = s.Stop()
	}
}

// Running reports whether the pool currently holds a server.
func (p *Pool) Running() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.server != nil
}

// queryGPUVRAM can be replaced in tests. It returns (total, free) MiB.
var queryGPUVRAM = queryNvidiaVRAM

func queryNvidiaVRAM() (totalMB, freeMB int, ok bool) {
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "nvidia-smi", "--query-gpu=memory.total,memory.free", "--format=csv,noheader,nounits")
	hideWindow(cmd)
	out, err := cmd.Output()
	if err != nil {
		return 0, 0, false
	}
	line := strings.TrimSpace(strings.Split(strings.ReplaceAll(string(out), "\r\n", "\n"), "\n")[0])
	parts := strings.Split(line, ",")
	if len(parts) < 2 {
		return 0, 0, false
	}
	total, err1 := strconv.Atoi(strings.TrimSpace(parts[0]))
	free, err2 := strconv.Atoi(strings.TrimSpace(parts[1]))
	if err1 != nil || err2 != nil {
		return 0, 0, false
	}
	return total, free, true
}

func modelSizeMB(path string) int {
	info, err := os.Stat(strings.TrimSpace(path))
	if err != nil || info.IsDir() {
		return 0
	}
	return int(info.Size() / (1024 * 1024))
}

// coexistNeedMB is the measured CrispASR peak while aligning (weights plus
// the alignment buffer, which grows with word count); 20/24 GB cards
// cannot safely keep a translation model resident either.
const coexistNeedMB = 14000

// ReleaseForASR stops the shared translation server before CrispASR runs
// when the GPU cannot hold both. Cards under 24 GB always take turns;
// larger cards keep the model only when at least coexistNeedMB is free.
func (p *Pool) ReleaseForASR(asrModel, alignerModel string) (released bool, reason string) {
	if !p.Running() {
		return false, ""
	}
	total, free, ok := queryGPUVRAM()
	if !ok {
		return false, ""
	}
	need := coexistNeedMB
	if size := modelSizeMB(asrModel) + modelSizeMB(alignerModel) + 1300; size > need {
		need = size
	}
	if total < 24000 || free < need {
		p.Stop()
		if total < 24000 {
			return true, fmt.Sprintf("显存 %d MB 小于 24 GB，听写前已释放常驻翻译模型", total)
		}
		return true, fmt.Sprintf("空闲显存 %d MB 不足以同时容纳听写（约需 %d MB），听写前已释放常驻翻译模型", free, need)
	}
	return false, ""
}
