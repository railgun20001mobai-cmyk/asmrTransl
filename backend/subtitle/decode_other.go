//go:build !windows

package subtitle

// decodeLegacy is only available on Windows, where the system provides
// the GB18030/GBK/Shift-JIS/Big5 code pages. Other platforms fall back to
// UTF-8 with replacement characters.
func decodeLegacy([]byte) (string, string, bool) { return "", "", false }
