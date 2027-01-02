package translate

import "testing"

func TestPoolReleaseForASRByVRAM(t *testing.T) {
	orig := queryGPUVRAM
	defer func() { queryGPUVRAM = orig }()

	cases := []struct {
		total, free int
		wantRelease bool
	}{
		{16376, 15000, true}, // 16 GB always takes turns
		{20480, 19000, true}, // 20 GB too
		{24576, 20000, false},
		{49152, 12000, true}, // large card but not enough free
	}
	for _, c := range cases {
		queryGPUVRAM = func() (int, int, bool) { return c.total, c.free, true }
		p := &Pool{server: &Server{}}
		released, _ := p.ReleaseForASR("asr.gguf", "aligner.gguf")
		if released != c.wantRelease {
			t.Errorf("total=%d free=%d: released=%v want %v", c.total, c.free, released, c.wantRelease)
		}
		if c.wantRelease && p.Running() {
			t.Errorf("total=%d free=%d: server should have been stopped", c.total, c.free)
		}
		if !c.wantRelease && !p.Running() {
			t.Errorf("total=%d free=%d: server should stay resident", c.total, c.free)
		}
	}
	queryGPUVRAM = func() (int, int, bool) { return 0, 0, false }
	p := &Pool{server: &Server{}}
	if released, _ := p.ReleaseForASR("a", "b"); released || !p.Running() {
		t.Fatal("without VRAM info the model must stay")
	}
}
