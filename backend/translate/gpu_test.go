package translate

import (
	"strings"
	"testing"
)

func TestParseGPUInfo(t *testing.T) {
	info, ok := parseGPUInfo("NVIDIA GeForce RTX 4080 SUPER, 16376, 12000\r\n")
	if !ok || !info.OK || info.Name != "NVIDIA GeForce RTX 4080 SUPER" || info.TotalMB != 16376 || info.FreeMB != 12000 {
		t.Fatalf("parsed %+v ok=%v", info, ok)
	}
	if _, ok := parseGPUInfo("not a gpu line"); ok {
		t.Fatal("garbage must not parse")
	}
	if info, ok := parseGPUInfo(""); ok || info.OK {
		t.Fatalf("empty output must fail: %+v", info)
	}
}

func TestQueryGPUCanBeOverriddenForTests(t *testing.T) {
	orig := queryGPUDetails
	defer func() { queryGPUDetails = orig }()
	queryGPUDetails = func() GPUDetails { return GPUDetails{Name: "test", TotalMB: 8192, OK: true} }
	if got := QueryGPU(); !got.OK || got.TotalMB != 8192 {
		t.Fatalf("got %+v", got)
	}
}

func TestRecommendModelsByVRAM(t *testing.T) {
	if recs := RecommendModels(0); len(recs) != 0 {
		t.Fatalf("no GPU must give no suggestions: %v", recs)
	}
	if recs := RecommendModels(6000); len(recs) != 0 {
		t.Fatalf("under 7 GB must give no suggestions: %v", recs)
	}
	small := RecommendModels(8000)
	if len(small) != 4 || small[0].File != "sakura-7b-qwen2.5-v1.0-iq4xs.gguf" || small[1].File != "qwen3-asr-1.7b-q4_k.gguf" {
		t.Fatalf("8 GB tier: %+v", small)
	}
	recs := RecommendModels(16000)
	if len(recs) != 4 {
		t.Fatalf("16 GB suggestions: %+v", recs)
	}
	byRole := map[string]Recommendation{}
	for _, r := range recs {
		byRole[r.Role] = r
		if r.File == "" || r.Folder == "" || r.URL == "" {
			t.Errorf("incomplete suggestion: %+v", r)
		}
		if !strings.HasPrefix(r.URL, "https://") {
			t.Errorf("bad url %q", r.URL)
		}
	}
	if byRole["本地翻译"].File != "sakura-14b-qwen3-v1.5-iq4xs.gguf" {
		t.Errorf("translation pick %+v", byRole["本地翻译"])
	}
	if byRole["听写模型"].File != "qwen3-asr-1.7b-q8_0.gguf" {
		t.Errorf("16 GB ASR pick %+v", byRole["听写模型"])
	}
	if byRole["强制对齐"].File != "qwen3-forced-aligner-0.6b-f16.gguf" {
		t.Errorf("16 GB aligner pick %+v", byRole["强制对齐"])
	}
	low := RecommendModels(12000)
	for _, r := range low {
		if r.Role == "听写模型" && r.File != "qwen3-asr-1.7b-q4_k.gguf" {
			t.Errorf("12 GB ASR pick %+v", r)
		}
		if r.Role == "强制对齐" && r.File != "qwen3-forced-aligner-0.6b-q4_k.gguf" {
			t.Errorf("12 GB aligner pick %+v", r)
		}
	}
}
