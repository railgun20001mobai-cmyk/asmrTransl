package main

import (
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

// singleInstanceMutexName scopes the single-instance lock to the program
// folder: two copies in different folders may run side by side, while a
// second launch of the same install is blocked unless multi-instance is
// explicitly allowed.
func singleInstanceMutexName(root string) string {
	abs, err := filepath.Abs(root)
	if err != nil {
		abs = root
	}
	abs = strings.ToLower(filepath.Clean(abs))
	sum := sha1.Sum([]byte(abs))
	return `Local\asmrTransl_SingleInstance_` + hex.EncodeToString(sum[:])[:16]
}

// allowMultiInstance reads the persisted webui.json setting. Only a real
// boolean true enables it; an unreadable or old file keeps single
// instance behaviour.
func allowMultiInstance(dataDir string) bool {
	data, err := os.ReadFile(filepath.Join(dataDir, "webui.json"))
	if err != nil {
		return false
	}
	var raw struct {
		Settings map[string]json.RawMessage `json:"settings"`
	}
	if json.Unmarshal(data, &raw) != nil {
		return false
	}
	val, ok := raw.Settings["allowMultiInstance"]
	if !ok {
		return false
	}
	var allow bool
	if json.Unmarshal(val, &allow) != nil {
		return false
	}
	return allow
}
