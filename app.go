package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"LManger/internal/crypto"
	"LManger/internal/db"
	"LManger/internal/diskscan"
	"LManger/internal/docker"
	"LManger/internal/esops"
	"LManger/internal/lansync"
	"LManger/internal/monitor"
	"LManger/internal/redisops"
	"LManger/internal/sftpops"
	"LManger/internal/sshpool"
	"LManger/internal/terminal"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// BatchActionResult reports per-container result for batch lifecycle operations.
type BatchActionResult struct {
	ServerID      int64  `json:"serverId"`
	ContainerName string `json:"containerName"`
	Success       bool   `json:"success"`
	Error         string `json:"error"`
}

// App is the main Wails application bound to the frontend.
type App struct {
	ctx            context.Context
	store          *db.Store
	cipher         *crypto.Cipher
	pool           *sshpool.Pool
	docker         *docker.Service
	monitor        *monitor.Service
	lanSync        *lansync.Service
	redis          *redisops.Service
	es             *esops.Service
	disk           *diskscan.Service
	sftp           *sftpops.Service
	term           *terminal.Service
	stopPoll       chan struct{}
	cacheMu        sync.RWMutex
	containerCache map[int64][]docker.ContainerSummary
}

// NewApp creates a new App instance.
func NewApp() *App {
	return &App{
		stopPoll:       make(chan struct{}),
		containerCache: make(map[int64][]docker.ContainerSummary),
	}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	cfgDir, err := os.UserConfigDir()
	if err != nil || cfgDir == "" {
		cfgDir = "."
	}
	dataDir := filepath.Join(cfgDir, "LManger")

	c, err := crypto.NewCipher(dataDir)
	if err != nil {
		runtime.LogErrorf(ctx, "init cipher failed: %v", err)
		return
	}
	store, err := db.Open(dataDir)
	if err != nil {
		runtime.LogErrorf(ctx, "open sqlite failed: %v", err)
		return
	}

	a.cipher = c
	a.store = store
	a.pool = sshpool.NewPool(store, c)
	a.docker = docker.NewService(a.pool)
	a.monitor = monitor.NewService(a.pool)
	a.lanSync = lansync.NewService(store)
	a.redis = redisops.NewService(a.pool, store, c)
	a.es = esops.NewService(a.pool, store, c)
	a.disk = diskscan.NewService(a.pool)
	a.sftp = sftpops.NewService(a.pool)
	a.term = terminal.NewService(a.pool)

	go a.metricsPollLoop()
}

func (a *App) shutdown(ctx context.Context) {
	select {
	case <-a.stopPoll:
	default:
		close(a.stopPoll)
	}
	if a.lanSync != nil {
		a.lanSync.Stop()
	}
	if a.docker != nil {
		a.docker.StopAllLogStreams()
	}
	if a.term != nil {
		a.term.CloseAll()
	}
	if a.pool != nil {
		a.pool.Close()
	}
	if a.store != nil {
		_ = a.store.Close()
	}
}

func (a *App) metricsPollLoop() {
	// Wait briefly for frontend to mount listeners
	time.Sleep(1500 * time.Millisecond)
	a.emitAllMetrics()

	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-a.stopPoll:
			return
		case <-ticker.C:
			a.emitAllMetrics()
		}
	}
}

func (a *App) emitAllMetrics() {
	if a.store == nil || a.pool == nil || a.ctx == nil {
		return
	}
	metrics := a.ProbeAllServers()
	runtime.EventsEmit(a.ctx, "server:metrics", metrics)
}

// ProbeAllServers concurrently collects CPU/Mem/Disk metrics for all configured servers.
func (a *App) ProbeAllServers() []sshpool.ServerMetrics {
	if a.store == nil || a.pool == nil {
		return []sshpool.ServerMetrics{}
	}
	servers, err := a.store.ListServers()
	if err != nil || len(servers) == 0 {
		return []sshpool.ServerMetrics{}
	}

	results := make([]sshpool.ServerMetrics, len(servers))
	var wg sync.WaitGroup
	for i, srv := range servers {
		wg.Add(1)
		go func(idx int, serverID int64) {
			defer wg.Done()
			ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
			defer cancel()
			results[idx] = a.pool.ProbeMetrics(ctx, serverID)
		}(i, srv.ID)
	}
	wg.Wait()
	return results
}

// --- Server Management ---

func (a *App) ListServers() ([]db.Server, error) {
	return a.store.ListServers()
}

func (a *App) SaveServer(input db.ServerInput) (int64, error) {
	if input.Port <= 0 {
		input.Port = 22
	}
	if input.AuthType == "" {
		input.AuthType = "password"
	}
	var enc string
	var err error
	if input.Secret != "" {
		enc, err = a.cipher.Encrypt(input.Secret)
		if err != nil {
			return 0, err
		}
	}
	srv := &db.Server{
		ID:              input.ID,
		Name:            input.Name,
		Host:            input.Host,
		Port:            input.Port,
		Username:        input.Username,
		AuthType:        input.AuthType,
		EncryptedSecret: enc,
	}
	if input.ID > 0 {
		if err := a.store.UpdateServer(srv, input.Secret != ""); err != nil {
			return 0, err
		}
		a.pool.Invalidate(input.ID)
		go a.emitAllMetrics()
		return input.ID, nil
	}
	id, err := a.store.CreateServer(srv)
	if err != nil {
		return 0, err
	}
	go a.emitAllMetrics()
	return id, nil
}

func (a *App) DeleteServer(id int64) error {
	a.pool.Invalidate(id)
	a.cacheMu.Lock()
	delete(a.containerCache, id)
	a.cacheMu.Unlock()
	return a.store.DeleteServer(id)
}

func (a *App) TestServerConnection(input db.ServerInput) error {
	secret := input.Secret
	if secret == "" && input.ID > 0 {
		srv, err := a.store.GetServer(input.ID)
		if err != nil {
			return err
		}
		secret, err = a.cipher.Decrypt(srv.EncryptedSecret)
		if err != nil {
			return err
		}
	}
	cli, err := sshpool.DialRaw(input.Host, input.Port, input.Username, input.AuthType, secret)
	if err != nil {
		return err
	}
	_ = cli.Close()
	return nil
}

func (a *App) GetConnectedServerCount() int {
	if a.pool == nil {
		return 0
	}
	return a.pool.ConnectedCount()
}

func (a *App) PickPrivateKeyFile() (string, error) {
	return runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "选择 SSH 私钥文件",
	})
}

// --- Project Management ---

func (a *App) ListProjects() ([]db.Project, error) {
	return a.store.ListProjects()
}

func (a *App) SaveProject(p db.Project) (int64, error) {
	if p.ID > 0 {
		if err := a.store.UpdateProject(&p); err != nil {
			return 0, err
		}
		return p.ID, nil
	}
	return a.store.CreateProject(&p)
}

func (a *App) DeleteProject(id int64) error {
	return a.store.DeleteProject(id)
}

// --- Project Containers ---

func (a *App) ListProjectContainers(projectID int64) ([]db.ProjectContainer, error) {
	return a.store.ListProjectContainers(projectID)
}

func (a *App) AddProjectContainer(pc db.ProjectContainer) (int64, error) {
	return a.store.AddProjectContainer(&pc)
}

func (a *App) UpdateProjectContainer(pc db.ProjectContainer) error {
	return a.store.UpdateProjectContainer(&pc)
}

func (a *App) RemoveProjectContainer(id int64) error {
	return a.store.RemoveProjectContainer(id)
}

// --- Config Bookmarks ---

func (a *App) ListBookmarks(projectContainerID int64) ([]db.ConfigBookmark, error) {
	return a.store.ListBookmarks(projectContainerID)
}

func (a *App) CreateBookmark(b db.ConfigBookmark) (int64, error) {
	return a.store.CreateBookmark(&b)
}

func (a *App) DeleteBookmark(id int64) error {
	return a.store.DeleteBookmark(id)
}

// --- Docker Operations ---

func (a *App) ListServerContainers(serverID int64) ([]docker.ContainerSummary, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	list, err := a.docker.ListContainers(ctx, serverID)
	if err != nil {
		return nil, err
	}
	a.cacheMu.Lock()
	a.containerCache[serverID] = list
	a.cacheMu.Unlock()
	return list, nil
}

// ListServerContainersCached returns cached containers when available unless forceRefresh is true.
func (a *App) ListServerContainersCached(serverID int64, forceRefresh bool) ([]docker.ContainerSummary, error) {
	if !forceRefresh {
		a.cacheMu.RLock()
		cached, ok := a.containerCache[serverID]
		a.cacheMu.RUnlock()
		if ok {
			return cached, nil
		}
	}
	return a.ListServerContainers(serverID)
}

// GetHostRadar collects host Top processes and NVIDIA GPU usage correlated with Docker containers.
func (a *App) GetHostRadar(serverID int64) (*monitor.HostRadar, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	return a.monitor.GetHostRadar(ctx, serverID)
}

func (a *App) InspectContainer(serverID int64, containerNameOrID string) (*docker.ContainerDetail, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	return a.docker.InspectContainer(ctx, serverID, containerNameOrID)
}

func (a *App) GetContainerStats(serverID int64, containerNameOrID string) (*docker.ContainerStats, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	return a.docker.GetContainerStats(ctx, serverID, containerNameOrID)
}

// --- Container Notes & Mount Sync Mappings ---

func (a *App) ListContainerNotes(serverID int64) ([]db.ContainerNote, error) {
	return a.store.ListContainerNotes(serverID)
}

func (a *App) SaveContainerNote(n db.ContainerNote) error {
	return a.store.UpsertContainerNote(&n)
}

func (a *App) ListMountMappings(serverID int64, containerName string) ([]db.MountSyncMapping, error) {
	return a.store.ListMountMappings(serverID, containerName)
}

func (a *App) SaveMountMapping(m db.MountSyncMapping) error {
	return a.store.UpsertMountMapping(&m)
}

func (a *App) DeleteMountMapping(serverID int64, containerName string, remotePath string) error {
	return a.store.DeleteMountMapping(serverID, containerName, remotePath)
}

func (a *App) PickSingleLocalFile() (string, error) {
	return runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "选择要绑定/上传的本地文件",
	})
}

func (a *App) ControlContainer(serverID int64, containerNameOrID string, action string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	return a.docker.ControlContainer(ctx, serverID, containerNameOrID, action)
}

// BatchControlProjectContainers runs start/stop/restart on all containers in a project (optionally filtered by roleTag).
func (a *App) BatchControlProjectContainers(projectID int64, roleTag string, action string) ([]BatchActionResult, error) {
	pcs, err := a.store.ListProjectContainers(projectID)
	if err != nil {
		return nil, err
	}
	var targets []db.ProjectContainer
	for _, pc := range pcs {
		if roleTag == "" || roleTag == "all" || pc.RoleTag == roleTag {
			targets = append(targets, pc)
		}
	}
	results := make([]BatchActionResult, len(targets))
	var wg sync.WaitGroup
	for i, pc := range targets {
		wg.Add(1)
		go func(idx int, item db.ProjectContainer) {
			defer wg.Done()
			ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
			defer cancel()
			err := a.docker.ControlContainer(ctx, item.ServerID, item.ContainerNameOrID, action)
			res := BatchActionResult{
				ServerID:      item.ServerID,
				ContainerName: item.ContainerNameOrID,
				Success:       err == nil,
			}
			if err != nil {
				res.Error = err.Error()
			}
			results[idx] = res
		}(i, pc)
	}
	wg.Wait()
	return results, nil
}

func (a *App) StartLogStream(serverID int64, containerNameOrID string, tail int) (string, error) {
	return a.docker.StartLogStream(
		a.ctx,
		serverID,
		containerNameOrID,
		tail,
		func(streamID string, line string) {
			runtime.EventsEmit(a.ctx, "docker:log:"+streamID, line)
		},
		func(streamID string, errMsg string) {
			runtime.EventsEmit(a.ctx, "docker:log-exit:"+streamID, errMsg)
		},
	)
}

func (a *App) StopLogStream(streamID string) {
	a.docker.StopLogStream(streamID)
}

// --- SFTP & File Operations ---

func (a *App) ListRemoteDir(serverID int64, remotePath string) (*sftpops.RemoteDirListing, error) {
	return a.sftp.ListRemoteDir(serverID, remotePath)
}

func (a *App) MakeRemoteDir(serverID int64, remotePath string) error {
	return a.sftp.MakeRemoteDir(serverID, remotePath)
}

func (a *App) RenameRemotePath(serverID int64, oldPath string, newPath string) error {
	return a.sftp.RenameRemotePath(serverID, oldPath, newPath)
}

func (a *App) DeleteRemotePath(serverID int64, remotePath string) error {
	return a.sftp.DeleteRemotePath(serverID, remotePath)
}

func (a *App) DownloadRemoteFile(serverID int64, remotePath string) (string, error) {
	baseName := filepath.Base(remotePath)
	savePath, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           "下载远程文件到本地",
		DefaultFilename: baseName,
	})
	if err != nil || savePath == "" {
		return "", err
	}
	if err := a.sftp.DownloadRemoteFile(serverID, remotePath, savePath); err != nil {
		return "", err
	}
	return savePath, nil
}

func (a *App) ReadRemoteFile(serverID int64, remotePath string) (string, error) {
	return a.sftp.ReadRemoteFile(serverID, remotePath)
}

func (a *App) WriteRemoteFile(serverID int64, remotePath string, content string) error {
	return a.sftp.WriteRemoteFile(serverID, remotePath, content)
}

func (a *App) UploadLocalPaths(serverID int64, localPaths []string, remoteDir string, backup bool) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()
	return a.sftp.UploadPaths(ctx, serverID, localPaths, remoteDir, backup, func(p sftpops.TransferProgress) {
		runtime.EventsEmit(a.ctx, "sftp:progress", p)
	})
}

func (a *App) PickLocalFiles() ([]string, error) {
	return runtime.OpenMultipleFilesDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "选择要上传的文件",
	})
}

func (a *App) PickLocalDirectory() (string, error) {
	return runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "选择要上传的目录 (如 dist)",
	})
}

// --- Terminal Operations ---

func (a *App) StartTerminal(serverID int64, containerName string, cols int, rows int) (string, error) {
	return a.term.StartSession(
		serverID,
		containerName,
		cols,
		rows,
		func(sessionID string, data string) {
			runtime.EventsEmit(a.ctx, "term:data:"+sessionID, data)
		},
		func(sessionID string, reason string) {
			runtime.EventsEmit(a.ctx, "term:exit:"+sessionID, reason)
		},
	)
}

// StartHostTerminalAtPath opens a host SSH terminal directly in the given directory (or file's parent directory).
func (a *App) StartHostTerminalAtPath(serverID int64, targetPath string, cols int, rows int) (string, error) {
	return a.term.StartHostAtPath(
		serverID,
		targetPath,
		cols,
		rows,
		func(sessionID string, data string) {
			runtime.EventsEmit(a.ctx, "term:data:"+sessionID, data)
		},
		func(sessionID string, reason string) {
			runtime.EventsEmit(a.ctx, "term:exit:"+sessionID, reason)
		},
	)
}

func (a *App) TerminalWrite(sessionID string, data string) error {
	return a.term.Write(sessionID, data)
}

func (a *App) TerminalResize(sessionID string, cols int, rows int) error {
	return a.term.Resize(sessionID, cols, rows)
}

func (a *App) TerminalClose(sessionID string) {
	a.term.Close(sessionID)
}

func (a *App) OpenExternalTerminal(serverID int64, containerName string) error {
	srv, err := a.store.GetServer(serverID)
	if err != nil {
		return fmt.Errorf("server not found: %w", err)
	}
	return terminal.OpenExternalTerminal(srv.Host, srv.Port, srv.Username, containerName)
}

func (a *App) OpenBrowserURL(url string) {
	runtime.BrowserOpenURL(a.ctx, url)
}

// --- LAN Team Sync (Zero Credentials, Git-Style Diff & Merge) ---

func (a *App) ConfigureLanSync(cfg lansync.Config) lansync.Status {
	return a.lanSync.Configure(cfg)
}

func (a *App) GetLanSyncStatus() lansync.Status {
	return a.lanSync.GetStatus()
}

func (a *App) ListLanSyncPeers() []lansync.DiscoveredPeer {
	return a.lanSync.ListPeers()
}

func (a *App) FetchLanSyncDiff(peerAddr string, token string) (*lansync.SyncDiffResult, error) {
	return a.lanSync.FetchPeerDiff(peerAddr, token)
}

func (a *App) ApplyLanSyncDecisions(req lansync.ApplyRequest) (*lansync.ApplySummary, error) {
	return a.lanSync.ApplyDecisions(req)
}

// --- Redis Browser (Tiny RDM Style over SSH Tunnel) ---

func (a *App) RedisGetOverview(spec redisops.ConnSpec) *redisops.RedisOverview {
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	return a.redis.GetOverview(ctx, spec)
}

func (a *App) RedisSaveCredential(serverID int64, containerName, username, password string) error {
	return a.redis.SaveCredential(serverID, containerName, username, password)
}

func (a *App) RedisScanKeys(spec redisops.ConnSpec, dbIdx int, pattern string, cursor uint64, count int64) (*redisops.ScanResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	return a.redis.ScanKeys(ctx, spec, dbIdx, pattern, cursor, count)
}

func (a *App) RedisGetKeyValue(spec redisops.ConnSpec, dbIdx int, key string) (*redisops.KeyValueDetail, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	return a.redis.GetKeyValue(ctx, spec, dbIdx, key)
}

func (a *App) RedisSetString(spec redisops.ConnSpec, dbIdx int, key, value string, ttlSec int64) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return a.redis.SetString(ctx, spec, dbIdx, key, value, ttlSec)
}

func (a *App) RedisCreateKey(spec redisops.ConnSpec, dbIdx int, key, keyType, value, field string, score float64, ttlSec int64) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return a.redis.CreateKey(ctx, spec, dbIdx, key, keyType, value, field, score, ttlSec)
}

func (a *App) RedisSetTTL(spec redisops.ConnSpec, dbIdx int, key string, ttlSec int64) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return a.redis.SetTTL(ctx, spec, dbIdx, key, ttlSec)
}

func (a *App) RedisRenameKey(spec redisops.ConnSpec, dbIdx int, oldKey, newKey string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return a.redis.RenameKey(ctx, spec, dbIdx, oldKey, newKey)
}

func (a *App) RedisDeleteKey(spec redisops.ConnSpec, dbIdx int, key string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return a.redis.DeleteKey(ctx, spec, dbIdx, key)
}

func (a *App) RedisHashSetField(spec redisops.ConnSpec, dbIdx int, key, field, value string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return a.redis.HashSetField(ctx, spec, dbIdx, key, field, value)
}

func (a *App) RedisHashDelField(spec redisops.ConnSpec, dbIdx int, key, field string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return a.redis.HashDelField(ctx, spec, dbIdx, key, field)
}

func (a *App) RedisListPush(spec redisops.ConnSpec, dbIdx int, key, value string, head bool) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return a.redis.ListPush(ctx, spec, dbIdx, key, value, head)
}

func (a *App) RedisListSetIndex(spec redisops.ConnSpec, dbIdx int, key string, index int64, value string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return a.redis.ListSetIndex(ctx, spec, dbIdx, key, index, value)
}

func (a *App) RedisListRemoveValue(spec redisops.ConnSpec, dbIdx int, key, value string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return a.redis.ListRemoveValue(ctx, spec, dbIdx, key, value)
}

func (a *App) RedisSetAddMember(spec redisops.ConnSpec, dbIdx int, key, member string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return a.redis.SetAddMember(ctx, spec, dbIdx, key, member)
}

func (a *App) RedisSetRemMember(spec redisops.ConnSpec, dbIdx int, key, member string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return a.redis.SetRemMember(ctx, spec, dbIdx, key, member)
}

func (a *App) RedisZSetAddMember(spec redisops.ConnSpec, dbIdx int, key, member string, score float64) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return a.redis.ZSetAddMember(ctx, spec, dbIdx, key, member, score)
}

func (a *App) RedisZSetRemMember(spec redisops.ConnSpec, dbIdx int, key, member string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return a.redis.ZSetRemMember(ctx, spec, dbIdx, key, member)
}

func (a *App) RedisExecCommand(spec redisops.ConnSpec, dbIdx int, cmdLine string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	return a.redis.ExecCommand(ctx, spec, dbIdx, cmdLine)
}

// --- Elasticsearch Browser (SSH Tunneled, Zero Extra Dependencies) ---

func (a *App) ESGetOverview(spec esops.ConnSpec) *esops.Overview {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	return a.es.GetOverview(ctx, spec)
}

func (a *App) ESSearchDocs(spec esops.ConnSpec, index, query string, from, size int) (*esops.SearchResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	return a.es.SearchDocs(ctx, spec, index, query, from, size)
}

func (a *App) ESGetIndexMeta(spec esops.ConnSpec, index string) (*esops.IndexMeta, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	return a.es.GetIndexMeta(ctx, spec, index)
}

func (a *App) ESExecuteDSL(spec esops.ConnSpec, method, path, body string) (*esops.DSLResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	return a.es.ExecuteDSL(ctx, spec, method, path, body)
}

// --- Command Snippets (Linux Troubleshooting Manual) ---

func (a *App) ListSnippets() ([]db.CommandSnippet, error) {
	return a.store.ListSnippets()
}

func (a *App) SaveSnippet(sn db.CommandSnippet) (int64, error) {
	return a.store.SaveSnippet(&sn)
}

func (a *App) DeleteSnippet(id int64) error {
	return a.store.DeleteSnippet(id)
}

// --- Log Export & App Lifecycle ---

func (a *App) ExportLogsToFile(defaultFilename string, content string) (string, error) {
	if defaultFilename == "" {
		defaultFilename = fmt.Sprintf("lmanger-logs-%s.log", time.Now().Format("20060102-150405"))
	}
	savePath, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           "导出日志文件",
		DefaultFilename: defaultFilename,
		Filters: []runtime.FileFilter{
			{DisplayName: "Log / Text Files (*.log, *.txt)", Pattern: "*.log;*.txt"},
		},
	})
	if err != nil {
		return "", err
	}
	if savePath == "" {
		return "", nil
	}
	if err := os.WriteFile(savePath, []byte(content), 0o644); err != nil {
		return "", err
	}
	return savePath, nil
}

func (a *App) QuitApp() {
	runtime.Quit(a.ctx)
}

// --- Transparent-Upload Concurrent Disk Space Analyzer ---

func (a *App) DiskGetOverview(serverID int64) (*diskscan.DiskOverview, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	return a.disk.GetOverview(ctx, serverID)
}

func (a *App) DiskPreparePlan(serverID int64, targetPath, remoteBinPath string, topN int, oneFS, autoCleanup bool) (*diskscan.ScanPlan, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	return a.disk.PreparePlan(ctx, serverID, targetPath, remoteBinPath, topN, oneFS, autoCleanup)
}

func (a *App) DiskExecuteScan(req diskscan.ScanRequest) (*diskscan.ScanReport, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	return a.disk.ExecuteScan(ctx, req)
}
