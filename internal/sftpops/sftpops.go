package sftpops

import (
	"context"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"LManger/internal/sshpool"

	"github.com/google/uuid"
	"github.com/pkg/sftp"
)

const maxConfigFileSize = 10 * 1024 * 1024 // 10 MB

// TransferProgress is emitted to the frontend during SFTP uploads.
type TransferProgress struct {
	TransferID string  `json:"transferId"`
	ServerID   int64   `json:"serverId"`
	TargetDir  string  `json:"targetDir"`
	Label      string  `json:"label"`
	Current    string  `json:"current"`
	TotalFiles int     `json:"totalFiles"`
	DoneFiles  int     `json:"doneFiles"`
	TotalBytes int64   `json:"totalBytes"`
	DoneBytes  int64   `json:"doneBytes"`
	Percent    float64 `json:"percent"`
	Status     string  `json:"status"` // uploading, done, error
	Error      string  `json:"error"`
	BackedUp   bool    `json:"backedUp"`
}

// RemoteEntry represents a file or directory on a remote server via SFTP.
type RemoteEntry struct {
	Name    string `json:"name"`
	Path    string `json:"path"`
	IsDir   bool   `json:"isDir"`
	Size    int64  `json:"size"`
	Mode    string `json:"mode"`
	ModTime string `json:"modTime"`
}

// RemoteDirListing contains the resolved directory path and its sorted entries.
type RemoteDirListing struct {
	DirPath string        `json:"dirPath"`
	Entries []RemoteEntry `json:"entries"`
}

// Service provides SFTP file read, write, browse, and concurrent directory/file upload.
type Service struct {
	pool *sshpool.Pool
}

// NewService creates an SFTP operations service.
func NewService(pool *sshpool.Pool) *Service {
	return &Service{pool: pool}
}

// ListRemoteDir lists files in remotePath (if remotePath is a file, lists its parent directory).
func (s *Service) ListRemoteDir(serverID int64, remotePath string) (*RemoteDirListing, error) {
	sc, err := s.pool.NewSFTP(serverID)
	if err != nil {
		return nil, err
	}
	defer sc.Close()

	target := strings.TrimSpace(remotePath)
	if target == "" {
		target = "/"
	}
	info, err := sc.Stat(target)
	if err != nil {
		return nil, fmt.Errorf("访问远程路径失败 (%s): %w", target, err)
	}
	if !info.IsDir() {
		target = path.Dir(target)
	}

	fis, err := sc.ReadDir(target)
	if err != nil {
		return nil, fmt.Errorf("读取目录失败 (%s): %w", target, err)
	}

	entries := make([]RemoteEntry, 0, len(fis))
	for _, fi := range fis {
		entries = append(entries, RemoteEntry{
			Name:    fi.Name(),
			Path:    path.Join(target, fi.Name()),
			IsDir:   fi.IsDir(),
			Size:    fi.Size(),
			Mode:    fi.Mode().String(),
			ModTime: fi.ModTime().Format("2006-01-02 15:04:05"),
		})
	}
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].IsDir != entries[j].IsDir {
			return entries[i].IsDir
		}
		return strings.ToLower(entries[i].Name) < strings.ToLower(entries[j].Name)
	})

	return &RemoteDirListing{
		DirPath: target,
		Entries: entries,
	}, nil
}

// MakeRemoteDir creates a directory on the remote server.
func (s *Service) MakeRemoteDir(serverID int64, remotePath string) error {
	sc, err := s.pool.NewSFTP(serverID)
	if err != nil {
		return err
	}
	defer sc.Close()
	return sc.MkdirAll(remotePath)
}

// RenameRemotePath renames or moves a remote file or directory via SFTP.
func (s *Service) RenameRemotePath(serverID int64, oldPath string, newPath string) error {
	oldClean := path.Clean(strings.TrimSpace(oldPath))
	newClean := path.Clean(strings.TrimSpace(newPath))
	if oldClean == "" || oldClean == "/" || newClean == "" || newClean == "/" {
		return fmt.Errorf("无效的重命名路径")
	}
	if oldClean == newClean {
		return nil
	}
	sc, err := s.pool.NewSFTP(serverID)
	if err != nil {
		return err
	}
	defer sc.Close()
	return sc.Rename(oldClean, newClean)
}

// DeleteRemotePath removes a remote file or recursively removes a remote directory.
func (s *Service) DeleteRemotePath(serverID int64, remotePath string) error {
	p := path.Clean(strings.TrimSpace(remotePath))
	if p == "" || p == "/" || p == "." {
		return fmt.Errorf("禁止删除根目录")
	}
	sc, err := s.pool.NewSFTP(serverID)
	if err != nil {
		return err
	}
	defer sc.Close()
	return removeRemoteRecursive(sc, p)
}

func removeRemoteRecursive(sc *sftp.Client, target string) error {
	info, err := sc.Lstat(target)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return sc.Remove(target)
	}
	entries, err := sc.ReadDir(target)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if err := removeRemoteRecursive(sc, path.Join(target, e.Name())); err != nil {
			return err
		}
	}
	return sc.RemoveDirectory(target)
}

// DownloadRemoteFile downloads a single remote file to localPath.
func (s *Service) DownloadRemoteFile(serverID int64, remotePath string, localPath string) error {
	sc, err := s.pool.NewSFTP(serverID)
	if err != nil {
		return err
	}
	defer sc.Close()

	src, err := sc.Open(remotePath)
	if err != nil {
		return err
	}
	defer src.Close()

	dst, err := os.Create(localPath)
	if err != nil {
		return err
	}
	defer dst.Close()

	_, err = io.Copy(dst, src)
	return err
}

// ReadRemoteFile reads a UTF-8 text file from the remote server.
func (s *Service) ReadRemoteFile(serverID int64, remotePath string) (string, error) {
	sc, err := s.pool.NewSFTP(serverID)
	if err != nil {
		return "", err
	}
	defer sc.Close()

	info, err := sc.Stat(remotePath)
	if err != nil {
		return "", fmt.Errorf("stat %s: %w", remotePath, err)
	}
	if info.IsDir() {
		return "", fmt.Errorf("%s is a directory", remotePath)
	}
	if info.Size() > maxConfigFileSize {
		return "", fmt.Errorf("file too large (%d bytes, max 10MB)", info.Size())
	}

	f, err := sc.Open(remotePath)
	if err != nil {
		return "", err
	}
	defer f.Close()

	data, err := io.ReadAll(f)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// WriteRemoteFile writes text content to a remote file via SFTP.
func (s *Service) WriteRemoteFile(serverID int64, remotePath string, content string) error {
	sc, err := s.pool.NewSFTP(serverID)
	if err != nil {
		return err
	}
	defer sc.Close()

	dir := path.Dir(remotePath)
	if dir != "" && dir != "." && dir != "/" {
		_ = sc.MkdirAll(dir)
	}

	f, err := sc.OpenFile(remotePath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC)
	if err != nil {
		return fmt.Errorf("open %s for write: %w", remotePath, err)
	}
	defer f.Close()

	_, err = f.Write([]byte(content))
	return err
}

type uploadItem struct {
	localPath  string
	remotePath string
	size       int64
}

// UploadPaths concurrently uploads one or more local files/directories to remoteTarget.
// Automatically detects whether remoteTarget is a single mounted file (e.g., core.jar) or a directory (e.g., libs/dist).
func (s *Service) UploadPaths(
	ctx context.Context,
	serverID int64,
	localPaths []string,
	remoteTarget string,
	backup bool,
	onProgress func(p TransferProgress),
) (string, error) {
	if len(localPaths) == 0 {
		return "", fmt.Errorf("no files selected")
	}

	transferID := uuid.NewString()
	label := filepath.Base(localPaths[0])
	if len(localPaths) > 1 {
		label = fmt.Sprintf("%s (+%d)", label, len(localPaths)-1)
	}

	progress := TransferProgress{
		TransferID: transferID,
		ServerID:   serverID,
		TargetDir:  remoteTarget,
		Label:      label,
		Status:     "uploading",
		BackedUp:   backup,
	}

	sc, err := s.pool.NewSFTP(serverID)
	if err != nil {
		progress.Status = "error"
		progress.Error = err.Error()
		onProgress(progress)
		return transferID, err
	}
	defer sc.Close()

	// Check if remoteTarget is an existing single file (common for single-file bind mounts like core.jar / application.yaml).
	remoteIsFile := false
	if rInfo, statErr := sc.Stat(remoteTarget); statErr == nil && !rInfo.IsDir() {
		remoteIsFile = true
	}

	var items []uploadItem
	var totalBytes int64
	var topLevelNames []string
	syncDirDirectly := false

	if remoteIsFile {
		if len(localPaths) != 1 {
			err := fmt.Errorf("远端目标 %s 是单文件，请选择单个本地文件进行覆盖", remoteTarget)
			progress.Status = "error"
			progress.Error = err.Error()
			onProgress(progress)
			return transferID, err
		}
		lInfo, statErr := os.Stat(localPaths[0])
		if statErr != nil {
			progress.Status = "error"
			progress.Error = statErr.Error()
			onProgress(progress)
			return transferID, statErr
		}
		if lInfo.IsDir() {
			err := fmt.Errorf("远端目标 %s 是单文件，不能用文件夹直接覆盖", remoteTarget)
			progress.Status = "error"
			progress.Error = err.Error()
			onProgress(progress)
			return transferID, err
		}
		items = append(items, uploadItem{
			localPath:  localPaths[0],
			remotePath: remoteTarget,
			size:       lInfo.Size(),
		})
		totalBytes = lInfo.Size()
	} else {
		// Check if uploading a single local directory whose name matches the remote directory (or syncing directly into remoteTarget).
		if len(localPaths) == 1 {
			if lInfo, statErr := os.Stat(localPaths[0]); statErr == nil && lInfo.IsDir() {
				if filepath.Base(localPaths[0]) == path.Base(remoteTarget) {
					syncDirDirectly = true
				}
			}
		}

		for _, lp := range localPaths {
			info, err := os.Stat(lp)
			if err != nil {
				progress.Status = "error"
				progress.Error = fmt.Sprintf("stat local %s: %v", lp, err)
				onProgress(progress)
				return transferID, err
			}
			baseName := filepath.Base(lp)
			topLevelNames = append(topLevelNames, baseName)

			if !info.IsDir() {
				items = append(items, uploadItem{
					localPath:  lp,
					remotePath: path.Join(remoteTarget, baseName),
					size:       info.Size(),
				})
				totalBytes += info.Size()
				continue
			}

			err = filepath.WalkDir(lp, func(p string, d os.DirEntry, walkErr error) error {
				if walkErr != nil {
					return walkErr
				}
				if d.IsDir() {
					return nil
				}
				fi, err := d.Info()
				if err != nil {
					return err
				}
				rel, err := filepath.Rel(lp, p)
				if err != nil {
					return err
				}
				var rPath string
				if syncDirDirectly {
					rPath = path.Join(remoteTarget, filepath.ToSlash(rel))
				} else {
					rPath = path.Join(remoteTarget, baseName, filepath.ToSlash(rel))
				}
				items = append(items, uploadItem{
					localPath:  p,
					remotePath: rPath,
					size:       fi.Size(),
				})
				totalBytes += fi.Size()
				return nil
			})
			if err != nil {
				progress.Status = "error"
				progress.Error = err.Error()
				onProgress(progress)
				return transferID, err
			}
		}
	}

	progress.TotalFiles = len(items)
	progress.TotalBytes = totalBytes
	onProgress(progress)

	// Optional auto-backup before overwriting.
	ts := time.Now().Format("20060102-150405")
	if backup {
		if remoteIsFile {
			// Copy remote file to .bak.YYYYMMDD-HHMMSS (keeps original inode intact on overwrite!)
			bakPath := fmt.Sprintf("%s.bak.%s", remoteTarget, ts)
			_ = copyRemoteFile(sc, remoteTarget, bakPath)
		} else if syncDirDirectly {
			if _, statErr := sc.Stat(remoteTarget); statErr == nil {
				bakPath := fmt.Sprintf("%s.bak.%s", remoteTarget, ts)
				_ = sc.Rename(remoteTarget, bakPath)
			}
		} else {
			for _, name := range topLevelNames {
				target := path.Join(remoteTarget, name)
				if _, statErr := sc.Stat(target); statErr == nil {
					bakPath := fmt.Sprintf("%s.bak.%s", target, ts)
					_ = sc.Rename(target, bakPath)
				}
			}
		}
	}

	if !remoteIsFile {
		if err := sc.MkdirAll(remoteTarget); err != nil {
			progress.Status = "error"
			progress.Error = fmt.Sprintf("mkdir %s: %v", remoteTarget, err)
			onProgress(progress)
			return transferID, err
		}
	}

	// Pre-create all unique remote subdirectories.
	dirSet := make(map[string]struct{})
	for _, it := range items {
		d := path.Dir(it.remotePath)
		if _, exists := dirSet[d]; !exists {
			dirSet[d] = struct{}{}
			if err := sc.MkdirAll(d); err != nil {
				progress.Status = "error"
				progress.Error = err.Error()
				onProgress(progress)
				return transferID, err
			}
		}
	}

	// Concurrent upload workers (4 workers sharing the SFTP client, which is goroutine-safe).
	const workers = 4
	jobs := make(chan uploadItem, len(items))
	for _, it := range items {
		jobs <- it
	}
	close(jobs)

	var doneFiles int64
	var doneBytes int64
	var firstErr error
	var errOnce sync.Once
	var emitMu sync.Mutex
	lastEmit := time.Now()

	emitUpdate := func(curFile string, force bool) {
		emitMu.Lock()
		defer emitMu.Unlock()
		if !force && time.Since(lastEmit) < 120*time.Millisecond {
			return
		}
		lastEmit = time.Now()
		db := atomic.LoadInt64(&doneBytes)
		df := int(atomic.LoadInt64(&doneFiles))
		pct := 100.0
		if totalBytes > 0 {
			pct = float64(db) * 100.0 / float64(totalBytes)
			if pct > 100 {
				pct = 100
			}
		}
		p := progress
		p.Current = curFile
		p.DoneFiles = df
		p.DoneBytes = db
		p.Percent = pct
		onProgress(p)
	}

	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			buf := make([]byte, 64*1024)
			for it := range jobs {
				if ctx.Err() != nil {
					errOnce.Do(func() { firstErr = ctx.Err() })
					return
				}
				if err := uploadSingleFile(sc, it, buf, func(n int64) {
					atomic.AddInt64(&doneBytes, n)
					emitUpdate(filepath.Base(it.localPath), false)
				}); err != nil {
					errOnce.Do(func() { firstErr = err })
					return
				}
				atomic.AddInt64(&doneFiles, 1)
				emitUpdate(filepath.Base(it.localPath), false)
			}
		}()
	}
	wg.Wait()

	if firstErr != nil {
		progress.Status = "error"
		progress.Error = firstErr.Error()
		progress.DoneFiles = int(atomic.LoadInt64(&doneFiles))
		progress.DoneBytes = atomic.LoadInt64(&doneBytes)
		onProgress(progress)
		return transferID, firstErr
	}

	progress.Status = "done"
	progress.DoneFiles = len(items)
	progress.DoneBytes = totalBytes
	progress.Percent = 100
	progress.Current = ""
	onProgress(progress)
	return transferID, nil
}

func uploadSingleFile(sc *sftp.Client, it uploadItem, buf []byte, onChunk func(int64)) error {
	src, err := os.Open(it.localPath)
	if err != nil {
		return err
	}
	defer src.Close()

	dst, err := sc.OpenFile(it.remotePath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC)
	if err != nil {
		return err
	}
	defer dst.Close()

	for {
		n, rErr := src.Read(buf)
		if n > 0 {
			wn, wErr := dst.Write(buf[:n])
			if wErr != nil {
				return wErr
			}
			onChunk(int64(wn))
		}
		if rErr == io.EOF {
			break
		}
		if rErr != nil {
			return rErr
		}
	}
	return nil
}

func copyRemoteFile(sc *sftp.Client, srcPath string, dstPath string) error {
	src, err := sc.Open(srcPath)
	if err != nil {
		return err
	}
	defer src.Close()

	dst, err := sc.OpenFile(dstPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC)
	if err != nil {
		return err
	}
	defer dst.Close()

	_, err = io.Copy(dst, src)
	return err
}
