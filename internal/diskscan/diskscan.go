package diskscan

import (
	"bytes"
	"compress/gzip"
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"

	"LManger/internal/docker"
	"LManger/internal/sshpool"

	"github.com/pkg/sftp"
)

//go:embed bins/lmanger-du-linux-amd64.gz
var binAmd64Gz []byte

//go:embed bins/lmanger-du-linux-arm64.gz
var binArm64Gz []byte

// PartitionInfo summarizes one real mounted disk partition from `df -PT -B1`.
type PartitionInfo struct {
	Filesystem string  `json:"filesystem"`
	FSType     string  `json:"fsType"`
	TotalBytes int64   `json:"totalBytes"`
	UsedBytes  int64   `json:"usedBytes"`
	AvailBytes int64   `json:"availBytes"`
	UsePercent float64 `json:"usePercent"`
	MountPoint string  `json:"mountPoint"`
}

// DiskOverview returns zero-upload fast disk partitions + docker df summary.
type DiskOverview struct {
	Arch           string          `json:"arch"`
	Partitions     []PartitionInfo `json:"partitions"`
	DockerDFOutput string          `json:"dockerDfOutput"`
}

// ScanPlan describes the exact transparent actions that will happen when scanning.
type ScanPlan struct {
	ServerID        int64  `json:"serverId"`
	Arch            string `json:"arch"` // amd64 | arm64
	BinaryName      string `json:"binaryName"`
	BinarySizeBytes int64  `json:"binarySizeBytes"`
	RemoteBinPath   string `json:"remoteBinPath"`
	AlreadyUploaded bool   `json:"alreadyUploaded"`
	TargetPath      string `json:"targetPath"`
	ExecCommand     string `json:"execCommand"`
	CleanupCommand  string `json:"cleanupCommand"`
	AutoCleanup     bool   `json:"autoCleanup"`
}

// ScanRequest is sent after the user reviews and confirms ScanPlan.
type ScanRequest struct {
	ServerID      int64  `json:"serverId"`
	TargetPath    string `json:"targetPath"`
	RemoteBinPath string `json:"remoteBinPath"`
	TopN          int    `json:"topN"`
	OneFS         bool   `json:"oneFs"`
	AutoCleanup   bool   `json:"autoCleanup"`
	ForceUpload   bool   `json:"forceUpload"`
}

type FileEntry struct {
	Path    string `json:"path"`
	Size    int64  `json:"size"`
	ModTime string `json:"modTime"`
}

type DirNode struct {
	Name      string     `json:"name"`
	Path      string     `json:"path"`
	Bytes     int64      `json:"bytes"`
	FileCount int64      `json:"fileCount"`
	IsDir     bool       `json:"isDir"`
	Children  []*DirNode `json:"children,omitempty"`
}

type ScanReport struct {
	RootPath      string      `json:"rootPath"`
	TotalBytes    int64       `json:"totalBytes"`
	TotalFiles    int64       `json:"totalFiles"`
	TotalDirs     int64       `json:"totalDirs"`
	SkippedCount  int64       `json:"skippedCount"`
	DurationMs    int64       `json:"durationMs"`
	UploadedNow   bool        `json:"uploadedNow"`
	CleanedUp     bool        `json:"cleanedUp"`
	RemoteBinPath string      `json:"remoteBinPath"`
	Children      []*DirNode  `json:"children"`
	TopFiles      []FileEntry `json:"topFiles"`
}

type Service struct {
	pool *sshpool.Pool
}

func NewService(pool *sshpool.Pool) *Service {
	return &Service{pool: pool}
}

func normalizeArch(raw string) string {
	u := strings.ToLower(strings.TrimSpace(raw))
	switch {
	case strings.Contains(u, "aarch64"), strings.Contains(u, "arm64"):
		return "arm64"
	default:
		return "amd64"
	}
}

func decompressBinary(arch string) ([]byte, string, error) {
	var gz []byte
	var name string
	if arch == "arm64" {
		gz = binArm64Gz
		name = "lmanger-du-linux-arm64"
	} else {
		gz = binAmd64Gz
		name = "lmanger-du-linux-amd64"
	}
	r, err := gzip.NewReader(bytes.NewReader(gz))
	if err != nil {
		return nil, name, err
	}
	defer r.Close()
	data, err := io.ReadAll(r)
	return data, name, err
}

// GetOverview runs a fast zero-upload `df -PT -B1` and `docker system df`.
func (s *Service) GetOverview(ctx context.Context, serverID int64) (*DiskOverview, error) {
	cmd := `uname -m; echo "===DF==="; df -PT -B1 2>/dev/null; echo "===DOCKER_DF==="; docker system df 2>/dev/null || true`
	out, _, err := s.pool.RunCommand(ctx, serverID, cmd)
	if err != nil && strings.TrimSpace(out) == "" {
		return nil, err
	}
	return parseDiskOverview(out), nil
}

func parseDiskOverview(out string) *DiskOverview {
	ov := &DiskOverview{
		Arch:       "amd64",
		Partitions: make([]PartitionInfo, 0),
	}
	parts := strings.Split(out, "===DF===")
	if len(parts) > 0 {
		ov.Arch = normalizeArch(parts[0])
	}
	if len(parts) < 2 {
		return ov
	}
	dfAndDocker := strings.Split(parts[1], "===DOCKER_DF===")
	dfLines := strings.Split(strings.TrimSpace(dfAndDocker[0]), "\n")
	skipTypes := map[string]bool{
		"tmpfs": true, "devtmpfs": true, "overlay": true, "squashfs": true,
		"proc": true, "sysfs": true, "cgroup": true, "cgroup2": true,
		"devpts": true, "mqueue": true, "hugetlbfs": true, "autofs": true,
		"nsfs": true, "shm": true,
	}
	seenMounts := make(map[string]bool)
	for i, line := range dfLines {
		if i == 0 {
			continue // header
		}
		fields := strings.Fields(line)
		if len(fields) < 7 {
			continue
		}
		fsType := strings.ToLower(fields[1])
		if skipTypes[fsType] {
			continue
		}
		mount := strings.Join(fields[6:], " ")
		if seenMounts[mount] {
			continue
		}
		seenMounts[mount] = true

		total, _ := strconv.ParseInt(fields[2], 10, 64)
		used, _ := strconv.ParseInt(fields[3], 10, 64)
		avail, _ := strconv.ParseInt(fields[4], 10, 64)
		pctStr := strings.TrimSuffix(fields[5], "%")
		pct, _ := strconv.ParseFloat(pctStr, 64)
		if total <= 0 {
			continue
		}
		ov.Partitions = append(ov.Partitions, PartitionInfo{
			Filesystem: fields[0],
			FSType:     fields[1],
			TotalBytes: total,
			UsedBytes:  used,
			AvailBytes: avail,
			UsePercent: pct,
			MountPoint: mount,
		})
	}
	if len(dfAndDocker) > 1 {
		ov.DockerDFOutput = strings.TrimSpace(dfAndDocker[1])
	}
	return ov
}

// PreparePlan probes remote arch & binary presence and returns the exact transparent commands to show the user.
func (s *Service) PreparePlan(ctx context.Context, serverID int64, targetPath, remoteBinPath string, topN int, oneFS, autoCleanup bool) (*ScanPlan, error) {
	if strings.TrimSpace(targetPath) == "" {
		targetPath = "/"
	}
	if strings.TrimSpace(remoteBinPath) == "" {
		remoteBinPath = "/tmp/lmanger-du"
	}
	if topN <= 0 || topN > 200 {
		topN = 50
	}

	probeCmd := fmt.Sprintf(`uname -m; test -x %s && echo EXISTS || echo MISSING`, docker.ShellQuote(remoteBinPath))
	out, _, err := s.pool.RunCommand(ctx, serverID, probeCmd)
	if err != nil && strings.TrimSpace(out) == "" {
		return nil, fmt.Errorf("探测服务器架构失败: %w", err)
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	arch := "amd64"
	if len(lines) > 0 {
		arch = normalizeArch(lines[0])
	}
	exists := len(lines) > 1 && strings.TrimSpace(lines[1]) == "EXISTS"

	binData, binName, err := decompressBinary(arch)
	if err != nil {
		return nil, err
	}

	execCmd := fmt.Sprintf(
		"%s --path %s --top %d --depth 2 --workers 8 --one-fs=%t",
		docker.ShellQuote(remoteBinPath),
		docker.ShellQuote(targetPath),
		topN,
		oneFS,
	)
	if !exists {
		execCmd = fmt.Sprintf("chmod +x %s && %s", docker.ShellQuote(remoteBinPath), execCmd)
	}

	return &ScanPlan{
		ServerID:        serverID,
		Arch:            arch,
		BinaryName:      binName,
		BinarySizeBytes: int64(len(binData)),
		RemoteBinPath:   remoteBinPath,
		AlreadyUploaded: exists,
		TargetPath:      targetPath,
		ExecCommand:     execCmd,
		CleanupCommand:  fmt.Sprintf("rm -f %s", docker.ShellQuote(remoteBinPath)),
		AutoCleanup:     autoCleanup,
	}, nil
}

// ExecuteScan transparently uploads lmanger-du (if needed), executes it, parses JSON, and optionally removes it.
func (s *Service) ExecuteScan(ctx context.Context, req ScanRequest) (*ScanReport, error) {
	if strings.TrimSpace(req.TargetPath) == "" {
		req.TargetPath = "/"
	}
	if strings.TrimSpace(req.RemoteBinPath) == "" {
		req.RemoteBinPath = "/tmp/lmanger-du"
	}
	if req.TopN <= 0 || req.TopN > 200 {
		req.TopN = 50
	}

	plan, err := s.PreparePlan(ctx, req.ServerID, req.TargetPath, req.RemoteBinPath, req.TopN, req.OneFS, req.AutoCleanup)
	if err != nil {
		return nil, err
	}

	uploadedNow := false
	if !plan.AlreadyUploaded || req.ForceUpload {
		binData, _, err := decompressBinary(plan.Arch)
		if err != nil {
			return nil, fmt.Errorf("解压扫描工具失败: %w", err)
		}
		if err := s.uploadBinary(req.ServerID, req.RemoteBinPath, binData); err != nil {
			return nil, fmt.Errorf("上传扫描工具到 %s 失败: %w", req.RemoteBinPath, err)
		}
		uploadedNow = true
	}

	cleanedUp := false
	if req.AutoCleanup {
		defer func() {
			_, _, _ = s.pool.RunCommand(context.Background(), req.ServerID, fmt.Sprintf("rm -f %s", docker.ShellQuote(req.RemoteBinPath)))
		}()
		cleanedUp = true
	}

	runCmd := fmt.Sprintf(
		"chmod +x %s && %s --path %s --top %d --depth 2 --workers 8 --one-fs=%t",
		docker.ShellQuote(req.RemoteBinPath),
		docker.ShellQuote(req.RemoteBinPath),
		docker.ShellQuote(req.TargetPath),
		req.TopN,
		req.OneFS,
	)

	stdout, stderr, err := s.pool.RunCommand(ctx, req.ServerID, runCmd)
	if err != nil {
		msg := strings.TrimSpace(stderr)
		if msg == "" {
			msg = err.Error()
		}
		return nil, fmt.Errorf("执行磁盘扫描失败: %s", msg)
	}

	var report ScanReport
	if err := json.Unmarshal([]byte(strings.TrimSpace(stdout)), &report); err != nil {
		return nil, fmt.Errorf("解析扫描结果失败: %w", err)
	}
	if report.Children == nil {
		report.Children = make([]*DirNode, 0)
	}
	if report.TopFiles == nil {
		report.TopFiles = make([]FileEntry, 0)
	}
	report.UploadedNow = uploadedNow
	report.CleanedUp = cleanedUp
	report.RemoteBinPath = req.RemoteBinPath
	return &report, nil
}

func (s *Service) uploadBinary(serverID int64, remotePath string, data []byte) error {
	cli, err := s.pool.GetClient(serverID)
	if err != nil {
		return err
	}
	sc, err := sftp.NewClient(cli)
	if err != nil {
		return err
	}
	defer sc.Close()

	f, err := sc.Create(remotePath)
	if err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	_ = sc.Chmod(remotePath, 0o755)
	return nil
}
