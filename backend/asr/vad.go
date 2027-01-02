package asr

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	// VADModelName is the FireRed VAD weight CrispASR downloads when it is
	// missing. Shipping or fetching it first keeps CrispASR from exiting
	// with code 1 on networks that cannot reach HuggingFace.
	VADModelName = "firered-vad.gguf"
	// vadMinBytes treats a smaller file as an incomplete download.
	vadMinBytes = 128 * 1024
)

var vadSources = []string{
	"https://hf-mirror.com/cstr/firered-vad-GGUF/resolve/main/firered-vad.gguf?download=true",
	"https://huggingface.co/cstr/firered-vad-GGUF/resolve/main/firered-vad.gguf?download=true",
}

// VADOptions controls where the VAD weights live and how they are fetched.
type VADOptions struct {
	// CacheDir is the crispasr cache folder (models are kept in it).
	CacheDir string
	// Proxy is the user's configured proxy; empty means direct/system.
	Proxy string
	// Status receives progress lines for the log.
	Status func(string)
}

// VADModelPath is where CrispASR looks for the FireRed VAD weights.
func VADModelPath(cacheDir string) string {
	return filepath.Join(cacheDir, VADModelName)
}

// EnsureVADModel makes sure the FireRed VAD weights exist, downloading
// them through hf-mirror first and HuggingFace second, trying both a
// direct connection and the configured proxy for each source. It writes
// to a .part file and renames it on success so a broken download never
// looks like a ready model.
func EnsureVADModel(ctx context.Context, o VADOptions) (string, error) {
	path := VADModelPath(o.CacheDir)
	if info, err := os.Stat(path); err == nil && !info.IsDir() && info.Size() >= vadMinBytes {
		return path, nil
	}
	if o.CacheDir == "" {
		return "", fmt.Errorf("asr: 未指定 VAD 缓存目录")
	}
	if err := os.MkdirAll(o.CacheDir, 0o755); err != nil {
		return "", fmt.Errorf("asr: 创建 VAD 缓存目录失败：%w", err)
	}
	status := o.Status
	if status == nil {
		status = func(string) {}
	}
	override := strings.TrimSpace(os.Getenv("VOICETRANSL_VAD_URL"))
	if override == "" {
		override = strings.TrimSpace(os.Getenv("ASMRTRANSL_VAD_URL"))
	}
	var urls []string
	if override != "" {
		urls = append(urls, override)
	}
	urls = append(urls, vadSources...)

	type attempt struct {
		url   string
		proxy bool
	}
	var attempts []attempt
	for _, u := range urls {
		mirror := strings.Contains(u, "hf-mirror")
		if mirror {
			attempts = append(attempts, attempt{u, false}, attempt{u, true})
		} else {
			attempts = append(attempts, attempt{u, true}, attempt{u, false})
		}
	}

	var errs []string
	part := path + ".part"
	for i, a := range attempts {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		host := a.url
		if u, err := url.Parse(a.url); err == nil && u.Host != "" {
			host = u.Host
		}
		mode := "直连"
		if a.proxy {
			mode = "代理"
		}
		status(fmt.Sprintf("正在下载 VAD 权重（%s，%s，第 %d/%d 个源）…", host, mode, i+1, len(attempts)))
		if err := fetchToFile(ctx, a.url, part, o.Proxy, a.proxy); err != nil {
			errs = append(errs, fmt.Sprintf("%s（%s）: %v", host, mode, err))
			_ = os.Remove(part)
			continue
		}
		info, err := os.Stat(part)
		if err != nil || info.Size() < vadMinBytes {
			errs = append(errs, fmt.Sprintf("%s（%s）: 下载文件不完整", host, mode))
			_ = os.Remove(part)
			continue
		}
		if err := os.Rename(part, path); err != nil {
			_ = os.Remove(part)
			errs = append(errs, fmt.Sprintf("%s（%s）: 保存失败 %v", host, mode, err))
			continue
		}
		status("VAD 权重已就绪：" + path)
		return path, nil
	}
	return "", fmt.Errorf("asr: 缺少 VAD 权重且自动下载失败。请手动下载 firered-vad.gguf 放到 %s\n下载地址：%s\n失败详情：%s",
		path, strings.Join(vadSources, " "), strings.Join(errs, "; "))
}

func fetchToFile(ctx context.Context, rawURL, dest, proxy string, useProxy bool) error {
	transport := &http.Transport{}
	if useProxy {
		if strings.TrimSpace(proxy) != "" {
			u, err := url.Parse(strings.TrimSpace(proxy))
			if err != nil {
				return fmt.Errorf("代理地址不对：%w", err)
			}
			transport.Proxy = http.ProxyURL(u)
		} else {
			transport.Proxy = http.ProxyFromEnvironment
		}
	}
	client := &http.Client{Transport: transport, Timeout: 10 * time.Minute}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	f, err := os.OpenFile(dest, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	if _, err := io.Copy(f, resp.Body); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
