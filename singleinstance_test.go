package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestSingleInstanceMutexNamePerDirectory(t *testing.T) {
	a := singleInstanceMutexName(`C:/vt/a`)
	b := singleInstanceMutexName(`C:/vt/b`)
	if a != singleInstanceMutexName(`C:/vt/a`) {
		t.Fatal("the mutex name must be stable")
	}
	if a == b {
		t.Fatal("different folders must not share a lock")
	}
	if !strings.HasPrefix(a, `Local\asmrTransl_SingleInstance_`) {
		t.Fatalf("name %q", a)
	}
}

func TestAllowMultiInstanceOnlyAcceptsTrue(t *testing.T) {
	dir := t.TempDir()
	write := func(body string) {
		if err := os.WriteFile(filepath.Join(dir, "webui.json"), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if allowMultiInstance(dir) {
		t.Fatal("a missing file must keep single instance")
	}
	write(`{"settings":{"allowMultiInstance":false}}`)
	if allowMultiInstance(dir) {
		t.Fatal("false must keep single instance")
	}
	write(`{"settings":{"allowMultiInstance":"true"}}`)
	if allowMultiInstance(dir) {
		t.Fatal("a string must not enable multi-instance")
	}
	write(`{"settings":{"allowMultiInstance":true}}`)
	if !allowMultiInstance(dir) {
		t.Fatal("true must enable multi-instance")
	}
}

func TestSecondInstanceIsBlockedUntilReleased(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows named mutex")
	}
	root := t.TempDir()
	release, ok := acquireSingleInstance(root)
	if !ok {
		t.Fatal("first instance must acquire the lock")
	}
	if _, ok2 := acquireSingleInstance(root); ok2 {
		t.Fatal("second instance must be blocked")
	}
	release()
	release2, ok3 := acquireSingleInstance(root)
	if !ok3 {
		t.Fatal("lock must be acquirable again after release")
	}
	release2()
}
