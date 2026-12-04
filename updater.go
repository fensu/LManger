package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	wailsrt "github.com/wailsapp/wails/v2/pkg/runtime"
)

// AppVersion can be overridden at build time via: -ldflags "-X main.AppVersion=v1.2.0"
var AppVersion = "v1.2.0"

const githubLatestReleaseAPI = "https://api.github.com/repos/fensu/LManger/releases/latest"

// UpdateInfo describes the latest release available on GitHub.
type UpdateInfo struct {
	CurrentVersion string `json:"currentVersion"`
	LatestVersion  string `json:"latestVersion"`
	HasUpdate      bool   `json:"hasUpdate"`
	ReleaseName    string `json:"releaseName"`
	ReleaseNotes   string `json:"releaseNotes"`
	ReleaseURL     string `json:"releaseUrl"`
	PublishedAt    string `json:"publishedAt"`
	AssetName      string `json:"assetName"`
	AssetURL       string `json:"assetUrl"`
	AssetSize      int64  `json:"assetSize"`
}

// UpdateProgress is emitted via Wails events while downloading a new release.
type UpdateProgress struct {
	Percent    float64 `json:"percent"`
	Downloaded int64   `json:"downloaded"`
	Total      int64   `json:"total"`
	Status     string  `json:"status"` // downloading, applying, done, error
	Error      string  `json:"error"`
}

// GetAppVersion returns the compiled application version.
func (a *App) GetAppVersion() string {
	return AppVersion
}

// CheckForUpdate queries GitHub Releases API to check if a newer version is available.
func (a *App) CheckForUpdate() (*UpdateInfo, error) {
	req, err := http.NewRequest(http.MethodGet, githubLatestReleaseAPI, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "LManger-Updater/"+AppVersion)
	req.Header.Set("Accept", "application/vnd.github+json")

	client := &http.Client{Timeout: 12 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("检查更新失败 (请检查网络): %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub API 返回状态码 %d", resp.StatusCode)
	}

	var rel struct {
		TagName     string `json:"tag_name"`
		Name        string `json:"name"`
		Body        string `json:"body"`
		HTMLURL     string `json:"html_url"`
		PublishedAt string `json:"published_at"`
		Assets      []struct {
			Name               string `json:"name"`
			Size               int64  `json:"size"`
			BrowserDownloadURL string `json:"browser_download_url"`
		} `json:"assets"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&rel); err != nil {
		return nil, fmt.Errorf("解析版本信息失败: %w", err)
	}

	info := &UpdateInfo{
		CurrentVersion: AppVersion,
		LatestVersion:  rel.TagName,
		HasUpdate:      compareSemver(rel.TagName, AppVersion) > 0,
		ReleaseName:    rel.Name,
		ReleaseNotes:   rel.Body,
		ReleaseURL:     rel.HTMLURL,
		PublishedAt:    rel.PublishedAt,
	}

	// Pick best matching asset for current OS
	for _, asset := range rel.Assets {
		lower := strings.ToLower(asset.Name)
		switch runtime.GOOS {
		case "windows":
			if strings.HasSuffix(lower, ".exe") {
				info.AssetName = asset.Name
				info.AssetURL = asset.BrowserDownloadURL
				info.AssetSize = asset.Size
			} else if info.AssetURL == "" && strings.Contains(lower, "windows") && strings.HasSuffix(lower, ".zip") {
				info.AssetName = asset.Name
				info.AssetURL = asset.BrowserDownloadURL
				info.AssetSize = asset.Size
			}
		case "darwin":
			if strings.Contains(lower, "macos") || strings.Contains(lower, "darwin") {
				info.AssetName = asset.Name
				info.AssetURL = asset.BrowserDownloadURL
				info.AssetSize = asset.Size
			}
		case "linux":
			if strings.Contains(lower, "linux") {
				info.AssetName = asset.Name
				info.AssetURL = asset.BrowserDownloadURL
				info.AssetSize = asset.Size
			}
		}
	}

	return info, nil
}

// DownloadAndApplyUpdate downloads the latest Windows .exe and swaps it via a detached updater script,
// or opens the download URL in browser on macOS/Linux.
func (a *App) DownloadAndApplyUpdate(assetURL string, assetName string) error {
	if assetURL == "" {
		return fmt.Errorf("未找到当前平台的更新安装包")
	}

	// On non-Windows or non-.exe assets, open in system browser for clean manual install
	if runtime.GOOS != "windows" || !strings.HasSuffix(strings.ToLower(assetName), ".exe") {
		wailsrt.BrowserOpenURL(a.ctx, assetURL)
		return nil
	}

	exePath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("获取当前程序路径失败: %w", err)
	}
	exePath, _ = filepath.EvalSymlinks(exePath)
	newExePath := filepath.Join(filepath.Dir(exePath), "LManger.new.exe")

	emitProg := func(p UpdateProgress) {
		if a.ctx != nil {
			wailsrt.EventsEmit(a.ctx, "update:progress", p)
		}
	}
	emitProg(UpdateProgress{Status: "downloading", Percent: 0})

	req, err := http.NewRequest(http.MethodGet, assetURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "LManger-Updater/"+AppVersion)

	client := &http.Client{Timeout: 10 * time.Minute}
	resp, err := client.Do(req)
	if err != nil {
		emitProg(UpdateProgress{Status: "error", Error: err.Error()})
		return fmt.Errorf("下载更新失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		err := fmt.Errorf("下载失败，HTTP 状态码 %d", resp.StatusCode)
		emitProg(UpdateProgress{Status: "error", Error: err.Error()})
		return err
	}

	outFile, err := os.Create(newExePath)
	if err != nil {
		emitProg(UpdateProgress{Status: "error", Error: err.Error()})
		return fmt.Errorf("创建临时文件失败: %w", err)
	}

	total := resp.ContentLength
	var downloaded int64
	buf := make([]byte, 64*1024)
	lastEmit := time.Now()

	for {
		n, rErr := resp.Body.Read(buf)
		if n > 0 {
			if _, wErr := outFile.Write(buf[:n]); wErr != nil {
				_ = outFile.Close()
				_ = os.Remove(newExePath)
				emitProg(UpdateProgress{Status: "error", Error: wErr.Error()})
				return wErr
			}
			downloaded += int64(n)
			if time.Since(lastEmit) >= 120*time.Millisecond {
				lastEmit = time.Now()
				pct := 0.0
				if total > 0 {
					pct = float64(downloaded) * 100.0 / float64(total)
				}
				emitProg(UpdateProgress{
					Status:     "downloading",
					Percent:    pct,
					Downloaded: downloaded,
					Total:      total,
				})
			}
		}
		if rErr == io.EOF {
			break
		}
		if rErr != nil {
			_ = outFile.Close()
			_ = os.Remove(newExePath)
			emitProg(UpdateProgress{Status: "error", Error: rErr.Error()})
			return rErr
		}
	}
	_ = outFile.Close()

	emitProg(UpdateProgress{
		Status:     "applying",
		Percent:    100,
		Downloaded: downloaded,
		Total:      total,
	})

	// Create detached Windows batch script to swap exe and restart after this process exits
	batPath := filepath.Join(os.TempDir(), fmt.Sprintf("lmanger_update_%d.bat", time.Now().Unix()))
	batContent := fmt.Sprintf(`@echo off
ping 127.0.0.1 -n 3 > nul
move /y "%s" "%s" > nul
start "" "%s"
del "%%~f0"
`, newExePath, exePath, exePath)

	if err := os.WriteFile(batPath, []byte(batContent), 0600); err != nil {
		return fmt.Errorf("写入更新脚本失败: %w", err)
	}

	cmd := exec.Command("cmd.exe", "/C", "start", "/min", "", batPath)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("启动更新脚本失败: %w", err)
	}

	go func() {
		time.Sleep(400 * time.Millisecond)
		wailsrt.Quit(a.ctx)
	}()

	return nil
}

// compareSemver returns 1 if a > b, -1 if a < b, 0 if equal.
func compareSemver(a, b string) int {
	pa := parseSemver(a)
	pb := parseSemver(b)
	for i := 0; i < 3; i++ {
		if pa[i] > pb[i] {
			return 1
		}
		if pa[i] < pb[i] {
			return -1
		}
	}
	return 0
}

func parseSemver(v string) [3]int {
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	if idx := strings.IndexAny(v, "-+"); idx >= 0 {
		v = v[:idx]
	}
	parts := strings.Split(v, ".")
	var out [3]int
	for i := 0; i < 3 && i < len(parts); i++ {
		out[i], _ = strconv.Atoi(parts[i])
	}
	return out
}
