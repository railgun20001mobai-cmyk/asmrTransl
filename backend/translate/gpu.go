package translate

import (
	"context"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// GPUDetails is what nvidia-smi reports for the first GPU.
type GPUDetails struct {
	Name    string `json:"name"`
	TotalMB int    `json:"totalMB"`
	FreeMB  int    `json:"freeMB"`
	OK      bool   `json:"ok"`
}

// Recommendation is one model the VRAM-based suggestion list proposes.
// The app never downloads models itself; the links open the model's
// ModelScope or hf-mirror page in the browser for a manual download.
type Recommendation struct {
	Role      string `json:"role"`
	File      string `json:"file"`
	Folder    string `json:"folder"`
	Size      string `json:"size"`
	URL       string `json:"url"`
	BackupURL string `json:"backupUrl,omitempty"`
	Present   bool   `json:"present"`
}

// queryGPUDetails can be replaced in tests.
var queryGPUDetails = queryNvidiaDetails

// QueryGPU returns the first NVIDIA GPU's name and memory, or OK=false
// when nvidia-smi is missing or fails (no NVIDIA driver, non-Windows
// build, container, ...).
func QueryGPU() GPUDetails { return queryGPUDetails() }

func queryNvidiaDetails() GPUDetails {
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "nvidia-smi", "--query-gpu=name,memory.total,memory.free", "--format=csv,noheader,nounits")
	hideWindow(cmd)
	out, err := cmd.Output()
	if err != nil {
		return GPUDetails{}
	}
	info, _ := parseGPUInfo(string(out))
	return info
}

func parseGPUInfo(out string) (GPUDetails, bool) {
	for _, raw := range strings.Split(strings.ReplaceAll(out, "\r\n", "\n"), "\n") {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		parts := strings.Split(line, ",")
		if len(parts) < 3 {
			continue
		}
		total, err1 := strconv.Atoi(strings.TrimSpace(parts[1]))
		free, err2 := strconv.Atoi(strings.TrimSpace(parts[2]))
		if err1 != nil || err2 != nil || total <= 0 {
			continue
		}
		return GPUDetails{
			Name:    strings.TrimSpace(parts[0]),
			TotalMB: total,
			FreeMB:  free,
			OK:      true,
		}, true
	}
	return GPUDetails{}, false
}

// RecommendModels gives the model combination that fits the card:
//
//   - 11 GB and up: the fork's recommendation from its 16 GB tests. Sakura
//     14B IQ4_XS needs about 10.3 GB in use; alignment peaks around 12.4 GB,
//     so aligner f16 and ASR q8_0 are suggested from 13 GB up, q4_k below.
//   - 7–11 GB (8 GB cards such as the RTX 4060 Laptop): 14B does not fit,
//     so the 7B Qwen2.5 Sakura model, Qwen3-ASR q4_k and q4_k aligner are
//     suggested; the pool releases the translation model before ASR.
//   - below 7 GB: nothing local is suggested.
//
// The ASR pick is Qwen3-ASR rather than the fork's Haas models because Haas
// needs CrispASR 0.8.60 while this app targets the 0.8.28 runtime. The app
// ships no weights and never starts a download.
func RecommendModels(totalMB int) []Recommendation {
	if totalMB < 7000 {
		return nil
	}
	if totalMB < 11000 {
		return []Recommendation{
			{
				Role:      "本地翻译",
				File:      "sakura-7b-qwen2.5-v1.0-iq4xs.gguf",
				Folder:    "llama/",
				Size:      "4.2 GB",
				URL:       "https://hf-mirror.com/SakuraLLM/Sakura-7B-Qwen2.5-v1.0-GGUF/resolve/main/sakura-7b-qwen2.5-v1.0-iq4xs.gguf",
				BackupURL: "https://huggingface.co/SakuraLLM/Sakura-7B-Qwen2.5-v1.0-GGUF/resolve/main/sakura-7b-qwen2.5-v1.0-iq4xs.gguf",
			},
			{
				Role:      "听写模型",
				File:      "qwen3-asr-1.7b-q4_k.gguf",
				Folder:    "crispasr/",
				Size:      "1.4 GB",
				URL:       "https://www.modelscope.cn/models/mysteriov/qwen3-asr-1.7b-GGUF/resolve/master/qwen3-asr-1.7b-q4_k.gguf",
				BackupURL: "https://hf-mirror.com/cstr/qwen3-asr-1.7b-GGUF/resolve/main/qwen3-asr-1.7b-q4_k.gguf",
			},
			{
				Role:      "强制对齐",
				File:      "qwen3-forced-aligner-0.6b-q4_k.gguf",
				Folder:    "crispasr/",
				Size:      "0.5 GB",
				URL:       "https://www.modelscope.cn/models/cloudlnk/qwen3-forced-aligner-0.6b-GGUF/resolve/master/qwen3-forced-aligner-0.6b-q4_k.gguf",
				BackupURL: "https://hf-mirror.com/cstr/qwen3-forced-aligner-0.6b-GGUF/resolve/main/qwen3-forced-aligner-0.6b-q4_k.gguf",
			},
			{
				Role:      "VAD 权重",
				File:      "firered-vad.gguf",
				Folder:    "crispasr/cache/",
				Size:      "2.3 MB",
				URL:       "https://hf-mirror.com/cstr/firered-vad-GGUF/resolve/main/firered-vad.gguf",
				BackupURL: "https://huggingface.co/cstr/firered-vad-GGUF/resolve/main/firered-vad.gguf",
			},
		}
	}
	aligner := Recommendation{
		Role:      "强制对齐",
		File:      "qwen3-forced-aligner-0.6b-q4_k.gguf",
		Folder:    "crispasr/",
		Size:      "0.5 GB",
		URL:       "https://www.modelscope.cn/models/cloudlnk/qwen3-forced-aligner-0.6b-GGUF/resolve/master/qwen3-forced-aligner-0.6b-q4_k.gguf",
		BackupURL: "https://hf-mirror.com/cstr/qwen3-forced-aligner-0.6b-GGUF/resolve/main/qwen3-forced-aligner-0.6b-q4_k.gguf",
	}
	asr := Recommendation{
		Role:      "听写模型",
		File:      "qwen3-asr-1.7b-q4_k.gguf",
		Folder:    "crispasr/",
		Size:      "1.4 GB",
		URL:       "https://www.modelscope.cn/models/mysteriov/qwen3-asr-1.7b-GGUF/resolve/master/qwen3-asr-1.7b-q4_k.gguf",
		BackupURL: "https://hf-mirror.com/cstr/qwen3-asr-1.7b-GGUF/resolve/main/qwen3-asr-1.7b-q4_k.gguf",
	}
	if totalMB >= 13000 {
		aligner = Recommendation{
			Role:      "强制对齐",
			File:      "qwen3-forced-aligner-0.6b-f16.gguf",
			Folder:    "crispasr/",
			Size:      "1.8 GB",
			URL:       "https://www.modelscope.cn/models/cloudlnk/qwen3-forced-aligner-0.6b-GGUF/resolve/master/qwen3-forced-aligner-0.6b-f16.gguf",
			BackupURL: "https://hf-mirror.com/cstr/qwen3-forced-aligner-0.6b-GGUF/resolve/main/qwen3-forced-aligner-0.6b-f16.gguf",
		}
		asr = Recommendation{
			Role:      "听写模型",
			File:      "qwen3-asr-1.7b-q8_0.gguf",
			Folder:    "crispasr/",
			Size:      "2.5 GB",
			URL:       "https://www.modelscope.cn/models/mysteriov/qwen3-asr-1.7b-GGUF/resolve/master/qwen3-asr-1.7b-q8_0.gguf",
			BackupURL: "https://hf-mirror.com/cstr/qwen3-asr-1.7b-GGUF/resolve/main/qwen3-asr-1.7b-q8_0.gguf",
		}
	}
	return []Recommendation{
		{
			Role:      "本地翻译",
			File:      "sakura-14b-qwen3-v1.5-iq4xs.gguf",
			Folder:    "llama/",
			Size:      "8.2 GB",
			URL:       "https://www.modelscope.cn/models/sakuraumi/Sakura-14B-Qwen3-v1.5-GGUF/resolve/master/sakura-14b-qwen3-v1.5-iq4xs.gguf",
			BackupURL: "https://hf-mirror.com/SakuraLLM/Sakura-14B-Qwen3-v1.5-GGUF/resolve/main/sakura-14b-qwen3-v1.5-iq4xs.gguf",
		},
		asr,
		aligner,
		{
			Role:      "VAD 权重",
			File:      "firered-vad.gguf",
			Folder:    "crispasr/cache/",
			Size:      "2.3 MB",
			URL:       "https://hf-mirror.com/cstr/firered-vad-GGUF/resolve/main/firered-vad.gguf",
			BackupURL: "https://huggingface.co/cstr/firered-vad-GGUF/resolve/main/firered-vad.gguf",
		},
	}
}
