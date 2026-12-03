package lansync

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	"LManger/internal/db"
)

const discoveryUDPPort = 19877

// Config controls the optional LAN metadata sharing service.
type Config struct {
	Enabled  bool   `json:"enabled"`
	PeerName string `json:"peerName"`
	Port     int    `json:"port"`
	Token    string `json:"token"`
}

// Status reports the live state of the local LAN sync service.
type Status struct {
	Running  bool     `json:"running"`
	PeerName string   `json:"peerName"`
	Port     int      `json:"port"`
	LocalIPs []string `json:"localIps"`
	Error    string   `json:"error"`
}

// DiscoveredPeer represents another LManger instance found on the LAN.
type DiscoveredPeer struct {
	PeerName string `json:"peerName"`
	IP       string `json:"ip"`
	Port     int    `json:"port"`
	LastSeen string `json:"lastSeen"`
	seenTime time.Time
}

// --- Zero-Credential Sync Payload ---

type SyncNote struct {
	ServerHost    string `json:"serverHost"`
	ServerPort    int    `json:"serverPort"`
	ContainerName string `json:"containerName"`
	Remark        string `json:"remark"`
	Tags          string `json:"tags"`
	UpdatedAt     string `json:"updatedAt"`
}

type SyncBookmark struct {
	Title      string `json:"title"`
	RemotePath string `json:"remotePath"`
}

type SyncProjectContainer struct {
	ServerHost    string         `json:"serverHost"`
	ServerPort    int            `json:"serverPort"`
	ContainerName string         `json:"containerName"`
	RoleTag       string         `json:"roleTag"`
	Remark        string         `json:"remark"`
	Bookmarks     []SyncBookmark `json:"bookmarks"`
}

type SyncProject struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Containers  []SyncProjectContainer `json:"containers"`
}

// SyncSnapshot contains ONLY non-sensitive metadata (never passwords, keys, or usernames).
type SyncSnapshot struct {
	Format     string        `json:"format"`
	Version    int           `json:"version"`
	PeerName   string        `json:"peerName"`
	ExportedAt string        `json:"exportedAt"`
	Notes      []SyncNote    `json:"notes"`
	Projects   []SyncProject `json:"projects"`
}

// --- Git-Style Diff Models ---

type NoteDiffItem struct {
	Key           string `json:"key"`
	ServerID      int64  `json:"serverId"`
	ServerName    string `json:"serverName"`
	ServerHost    string `json:"serverHost"`
	ServerPort    int    `json:"serverPort"`
	ContainerName string `json:"containerName"`
	Status        string `json:"status"` // "new", "conflict", "missing_server"
	LocalRemark   string `json:"localRemark"`
	RemoteRemark  string `json:"remoteRemark"`
	LocalTags     string `json:"localTags"`
	RemoteTags    string `json:"remoteTags"`
}

type RoleChangeItem struct {
	ContainerName string `json:"containerName"`
	ServerHost    string `json:"serverHost"`
	LocalRole     string `json:"localRole"`
	RemoteRole    string `json:"remoteRole"`
}

type ProjectDiffItem struct {
	ProjectName         string           `json:"projectName"`
	Status              string           `json:"status"` // "new", "conflict"
	LocalDesc           string           `json:"localDesc"`
	RemoteDesc          string           `json:"remoteDesc"`
	LocalCount          int              `json:"localCount"`
	RemoteCount         int              `json:"remoteCount"`
	AddedContainers     []string         `json:"addedContainers"`
	OnlyLocalContainers []string         `json:"onlyLocalContainers"`
	RoleChanges         []RoleChangeItem `json:"roleChanges"`
	UnmatchedServers    []string         `json:"unmatchedServers"`
	RemoteProject       SyncProject      `json:"remoteProject"`
}

type SyncDiffResult struct {
	PeerName     string            `json:"peerName"`
	PeerAddr     string            `json:"peerAddr"`
	NoteDiffs    []NoteDiffItem    `json:"noteDiffs"`
	ProjectDiffs []ProjectDiffItem `json:"projectDiffs"`
}

// ApplyRequest carries per-item Git-style merge decisions from the UI.
type NoteDecision struct {
	ServerID      int64  `json:"serverId"`
	ContainerName string `json:"containerName"`
	Action        string `json:"action"` // "take_remote", "keep_local"
	RemoteRemark  string `json:"remoteRemark"`
	RemoteTags    string `json:"remoteTags"`
}

type ProjectDecision struct {
	ProjectName   string      `json:"projectName"`
	Action        string      `json:"action"` // "merge_keep_local", "merge_take_remote", "keep_local"
	RemoteProject SyncProject `json:"remoteProject"`
}

type ApplyRequest struct {
	Notes    []NoteDecision    `json:"notes"`
	Projects []ProjectDecision `json:"projects"`
}

type ApplySummary struct {
	AppliedNotes    int `json:"appliedNotes"`
	AppliedProjects int `json:"appliedProjects"`
	AddedContainers int `json:"addedContainers"`
	AddedBookmarks  int `json:"addedBookmarks"`
}

type udpBeacon struct {
	App      string `json:"app"`
	PeerName string `json:"peerName"`
	HTTPPort int    `json:"httpPort"`
}

// Service manages LAN discovery, metadata HTTP sharing, and Git-style diff/merge.
type Service struct {
	store  *db.Store
	mu     sync.Mutex
	cfg    Config
	srv    *http.Server
	stopCh chan struct{}
	peers  map[string]DiscoveredPeer
	lastEr string
}

// NewService creates a LAN sync service (initially stopped until user enables it).
func NewService(store *db.Store) *Service {
	hostName, _ := os.Hostname()
	if hostName == "" {
		hostName = "LManger-User"
	}
	return &Service{
		store: store,
		cfg: Config{
			Enabled:  false,
			PeerName: hostName,
			Port:     19876,
		},
		peers: make(map[string]DiscoveredPeer),
	}
}

// Configure starts, restarts, or stops the LAN sharing HTTP & UDP discovery service.
func (s *Service) Configure(cfg Config) Status {
	s.mu.Lock()
	defer s.mu.Unlock()

	if cfg.Port <= 0 || cfg.Port > 65535 {
		cfg.Port = 19876
	}
	if strings.TrimSpace(cfg.PeerName) == "" {
		h, _ := os.Hostname()
		if h == "" {
			h = "LManger-User"
		}
		cfg.PeerName = h
	}
	s.stopLocked()
	s.cfg = cfg
	s.lastEr = ""

	if !cfg.Enabled {
		return s.statusLocked()
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/api/lmanger/ping", s.handlePing)
	mux.HandleFunc("/api/lmanger/snapshot", s.handleSnapshot)

	addr := fmt.Sprintf("0.0.0.0:%d", cfg.Port)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		s.lastEr = fmt.Sprintf("监听端口 %d 失败: %v", cfg.Port, err)
		return s.statusLocked()
	}

	s.srv = &http.Server{Handler: mux}
	s.stopCh = make(chan struct{})
	stopCh := s.stopCh

	go func() {
		_ = s.srv.Serve(ln)
	}()
	go s.udpBroadcastLoop(stopCh, cfg.PeerName, cfg.Port)
	go s.udpListenLoop(stopCh)

	return s.statusLocked()
}

// Stop shuts down the LAN sync service cleanly.
func (s *Service) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stopLocked()
}

func (s *Service) stopLocked() {
	if s.stopCh != nil {
		close(s.stopCh)
		s.stopCh = nil
	}
	if s.srv != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		_ = s.srv.Shutdown(ctx)
		cancel()
		s.srv = nil
	}
}

// GetStatus returns current service status and local LAN IPv4 addresses.
func (s *Service) GetStatus() Status {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.statusLocked()
}

func (s *Service) statusLocked() Status {
	return Status{
		Running:  s.srv != nil,
		PeerName: s.cfg.PeerName,
		Port:     s.cfg.Port,
		LocalIPs: getLocalIPv4s(),
		Error:    s.lastEr,
	}
}

// ListPeers returns currently discovered LAN peers seen within the last 18 seconds.
func (s *Service) ListPeers() []DiscoveredPeer {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	res := make([]DiscoveredPeer, 0, len(s.peers))
	for k, p := range s.peers {
		if now.Sub(p.seenTime) > 18*time.Second {
			delete(s.peers, k)
			continue
		}
		res = append(res, p)
	}
	sort.Slice(res, func(i, j int) bool {
		return res[i].IP < res[j].IP
	})
	return res
}

func (s *Service) checkToken(r *http.Request) bool {
	s.mu.Lock()
	tok := strings.TrimSpace(s.cfg.Token)
	s.mu.Unlock()
	if tok == "" {
		return true
	}
	return strings.TrimSpace(r.Header.Get("X-LManger-Token")) == tok
}

func (s *Service) handlePing(w http.ResponseWriter, r *http.Request) {
	if !s.checkToken(r) {
		http.Error(w, "invalid sync token", http.StatusUnauthorized)
		return
	}
	s.mu.Lock()
	name := s.cfg.PeerName
	port := s.cfg.Port
	s.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"app":      "lmanger",
		"peerName": name,
		"port":     port,
	})
}

func (s *Service) handleSnapshot(w http.ResponseWriter, r *http.Request) {
	if !s.checkToken(r) {
		http.Error(w, "invalid sync token", http.StatusUnauthorized)
		return
	}
	snap, err := s.BuildLocalSnapshot()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(snap)
}

func (s *Service) udpBroadcastLoop(stopCh <-chan struct{}, peerName string, httpPort int) {
	payload, _ := json.Marshal(udpBeacon{
		App:      "lmanger",
		PeerName: peerName,
		HTTPPort: httpPort,
	})
	conn, err := net.DialUDP("udp4", nil, &net.UDPAddr{
		IP:   net.IPv4bcast,
		Port: discoveryUDPPort,
	})
	if err != nil {
		return
	}
	defer conn.Close()

	_, _ = conn.Write(payload)
	ticker := time.NewTicker(4 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-stopCh:
			return
		case <-ticker.C:
			_, _ = conn.Write(payload)
		}
	}
}

func (s *Service) udpListenLoop(stopCh <-chan struct{}) {
	conn, err := net.ListenUDP("udp4", &net.UDPAddr{
		IP:   net.IPv4zero,
		Port: discoveryUDPPort,
	})
	if err != nil {
		return
	}
	defer conn.Close()

	go func() {
		<-stopCh
		_ = conn.Close()
	}()

	localIPSet := make(map[string]struct{})
	for _, ip := range getLocalIPv4s() {
		localIPSet[ip] = struct{}{}
	}

	buf := make([]byte, 2048)
	for {
		n, remoteAddr, err := conn.ReadFromUDP(buf)
		if err != nil {
			return
		}
		var b udpBeacon
		if json.Unmarshal(buf[:n], &b) != nil || b.App != "lmanger" || b.HTTPPort <= 0 {
			continue
		}
		ip := remoteAddr.IP.String()
		if _, isSelf := localIPSet[ip]; isSelf {
			continue
		}
		key := fmt.Sprintf("%s:%d", ip, b.HTTPPort)
		s.mu.Lock()
		s.peers[key] = DiscoveredPeer{
			PeerName: b.PeerName,
			IP:       ip,
			Port:     b.HTTPPort,
			LastSeen: time.Now().Format("15:04:05"),
			seenTime: time.Now(),
		}
		s.mu.Unlock()
	}
}

// BuildLocalSnapshot constructs a zero-credential snapshot of local notes, projects, and bookmarks.
func (s *Service) BuildLocalSnapshot() (*SyncSnapshot, error) {
	servers, err := s.store.ListServers()
	if err != nil {
		return nil, err
	}
	srvMap := make(map[int64]db.Server, len(servers))
	for _, srv := range servers {
		srvMap[srv.ID] = srv
	}

	notes, err := s.store.ListContainerNotes(0)
	if err != nil {
		return nil, err
	}
	syncNotes := make([]SyncNote, 0, len(notes))
	for _, n := range notes {
		if strings.TrimSpace(n.Remark) == "" && strings.TrimSpace(n.Tags) == "" {
			continue
		}
		srv, ok := srvMap[n.ServerID]
		if !ok {
			continue
		}
		syncNotes = append(syncNotes, SyncNote{
			ServerHost:    strings.TrimSpace(srv.Host),
			ServerPort:    srv.Port,
			ContainerName: n.ContainerName,
			Remark:        n.Remark,
			Tags:          n.Tags,
			UpdatedAt:     n.UpdatedAt,
		})
	}

	projects, err := s.store.ListProjects()
	if err != nil {
		return nil, err
	}
	allPCs, err := s.store.ListProjectContainers(0)
	if err != nil {
		return nil, err
	}
	allBms, err := s.store.ListAllBookmarks()
	if err != nil {
		return nil, err
	}
	bmsByPC := make(map[int64][]SyncBookmark)
	for _, b := range allBms {
		bmsByPC[b.ProjectContainerID] = append(bmsByPC[b.ProjectContainerID], SyncBookmark{
			Title:      b.Title,
			RemotePath: b.RemotePath,
		})
	}

	syncProjects := make([]SyncProject, 0, len(projects))
	for _, p := range projects {
		sp := SyncProject{
			Name:        p.Name,
			Description: p.Description,
			Containers:  make([]SyncProjectContainer, 0),
		}
		for _, pc := range allPCs {
			if pc.ProjectID != p.ID {
				continue
			}
			srv, ok := srvMap[pc.ServerID]
			if !ok {
				continue
			}
			sp.Containers = append(sp.Containers, SyncProjectContainer{
				ServerHost:    strings.TrimSpace(srv.Host),
				ServerPort:    srv.Port,
				ContainerName: pc.ContainerNameOrID,
				RoleTag:       pc.RoleTag,
				Remark:        pc.Remark,
				Bookmarks:     bmsByPC[pc.ID],
			})
		}
		syncProjects = append(syncProjects, sp)
	}

	s.mu.Lock()
	peerName := s.cfg.PeerName
	s.mu.Unlock()

	return &SyncSnapshot{
		Format:     "lmanger-lan-sync",
		Version:    1,
		PeerName:   peerName,
		ExportedAt: time.Now().Format(time.RFC3339),
		Notes:      syncNotes,
		Projects:   syncProjects,
	}, nil
}

// FetchPeerDiff pulls a colleague's snapshot over HTTP and computes a Git-style diff against local SQLite.
func (s *Service) FetchPeerDiff(peerAddr string, token string) (*SyncDiffResult, error) {
	addr := strings.TrimSpace(peerAddr)
	if addr == "" {
		return nil, errors.New("请输入同事的局域网地址 (如 192.168.1.55:19876)")
	}
	if !strings.HasPrefix(addr, "http://") && !strings.HasPrefix(addr, "https://") {
		if !strings.Contains(addr, ":") {
			addr = addr + ":19876"
		}
		addr = "http://" + addr
	}
	url := strings.TrimRight(addr, "/") + "/api/lmanger/snapshot"

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(token) != "" {
		req.Header.Set("X-LManger-Token", strings.TrimSpace(token))
	}

	// Bypass system HTTP proxy for direct LAN peer communication.
	transport := &http.Transport{
		Proxy: nil,
		DialContext: (&net.Dialer{
			Timeout: 4 * time.Second,
		}).DialContext,
	}
	client := &http.Client{
		Timeout:   8 * time.Second,
		Transport: transport,
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("连接同事节点失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusUnauthorized {
		return nil, errors.New("同步口令不正确 (401 Unauthorized)")
	}
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return nil, fmt.Errorf("对方返回错误 (%d): %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	var snap SyncSnapshot
	if err := json.NewDecoder(resp.Body).Decode(&snap); err != nil {
		return nil, fmt.Errorf("解析同步数据失败: %w", err)
	}
	if snap.Format != "lmanger-lan-sync" {
		return nil, errors.New("目标地址不是有效的 LManger 同步服务")
	}

	return s.ComputeDiff(&snap, peerAddr)
}

// ComputeDiff compares a remote SyncSnapshot against local SQLite state.
func (s *Service) ComputeDiff(snap *SyncSnapshot, peerAddr string) (*SyncDiffResult, error) {
	servers, err := s.store.ListServers()
	if err != nil {
		return nil, err
	}
	hostPortToSrv := make(map[string]db.Server)
	hostToSrv := make(map[string]db.Server)
	srvByID := make(map[int64]db.Server)
	for _, srv := range servers {
		srvByID[srv.ID] = srv
		hp := fmt.Sprintf("%s:%d", strings.TrimSpace(srv.Host), srv.Port)
		hostPortToSrv[hp] = srv
		hostToSrv[strings.TrimSpace(srv.Host)] = srv
	}
	findLocalServer := func(host string, port int) (db.Server, bool) {
		hp := fmt.Sprintf("%s:%d", strings.TrimSpace(host), port)
		if srv, ok := hostPortToSrv[hp]; ok {
			return srv, true
		}
		if srv, ok := hostToSrv[strings.TrimSpace(host)]; ok {
			return srv, true
		}
		return db.Server{}, false
	}

	localNotes, err := s.store.ListContainerNotes(0)
	if err != nil {
		return nil, err
	}
	localNoteMap := make(map[string]db.ContainerNote)
	for _, n := range localNotes {
		localNoteMap[fmt.Sprintf("%d:%s", n.ServerID, n.ContainerName)] = n
	}

	res := &SyncDiffResult{
		PeerName:     snap.PeerName,
		PeerAddr:     peerAddr,
		NoteDiffs:    make([]NoteDiffItem, 0),
		ProjectDiffs: make([]ProjectDiffItem, 0),
	}

	// 1. Diff Container Notes
	for _, rn := range snap.Notes {
		srv, ok := findLocalServer(rn.ServerHost, rn.ServerPort)
		key := fmt.Sprintf("%s:%d/%s", rn.ServerHost, rn.ServerPort, rn.ContainerName)
		if !ok {
			res.NoteDiffs = append(res.NoteDiffs, NoteDiffItem{
				Key:           key,
				ServerID:      0,
				ServerHost:    rn.ServerHost,
				ServerPort:    rn.ServerPort,
				ContainerName: rn.ContainerName,
				Status:        "missing_server",
				RemoteRemark:  rn.Remark,
				RemoteTags:    rn.Tags,
			})
			continue
		}
		ln, exists := localNoteMap[fmt.Sprintf("%d:%s", srv.ID, rn.ContainerName)]
		if exists && strings.TrimSpace(ln.Remark) == strings.TrimSpace(rn.Remark) && strings.TrimSpace(ln.Tags) == strings.TrimSpace(rn.Tags) {
			continue // identical
		}
		status := "new"
		if exists && strings.TrimSpace(ln.Remark) != "" {
			status = "conflict"
		}
		res.NoteDiffs = append(res.NoteDiffs, NoteDiffItem{
			Key:           key,
			ServerID:      srv.ID,
			ServerName:    srv.Name,
			ServerHost:    rn.ServerHost,
			ServerPort:    rn.ServerPort,
			ContainerName: rn.ContainerName,
			Status:        status,
			LocalRemark:   ln.Remark,
			RemoteRemark:  rn.Remark,
			LocalTags:     ln.Tags,
			RemoteTags:    rn.Tags,
		})
	}

	// 2. Diff Projects
	localProjects, err := s.store.ListProjects()
	if err != nil {
		return nil, err
	}
	localProjByName := make(map[string]db.Project)
	for _, p := range localProjects {
		localProjByName[p.Name] = p
	}
	localPCs, err := s.store.ListProjectContainers(0)
	if err != nil {
		return nil, err
	}

	for _, rp := range snap.Projects {
		lp, exists := localProjByName[rp.Name]
		unmatchedSet := make(map[string]struct{})
		for _, rc := range rp.Containers {
			if _, ok := findLocalServer(rc.ServerHost, rc.ServerPort); !ok {
				unmatchedSet[rc.ServerHost] = struct{}{}
			}
		}
		unmatched := make([]string, 0, len(unmatchedSet))
		for h := range unmatchedSet {
			unmatched = append(unmatched, h)
		}
		sort.Strings(unmatched)

		if !exists {
			added := make([]string, 0, len(rp.Containers))
			for _, rc := range rp.Containers {
				added = append(added, fmt.Sprintf("%s (%s)", rc.ContainerName, rc.ServerHost))
			}
			res.ProjectDiffs = append(res.ProjectDiffs, ProjectDiffItem{
				ProjectName:         rp.Name,
				Status:              "new",
				RemoteDesc:          rp.Description,
				RemoteCount:         len(rp.Containers),
				AddedContainers:     added,
				OnlyLocalContainers: make([]string, 0),
				RoleChanges:         make([]RoleChangeItem, 0),
				UnmatchedServers:    unmatched,
				RemoteProject:       rp,
			})
			continue
		}

		// Same-name project exists locally -> compute detailed container diff
		localMap := make(map[string]db.ProjectContainer) // host/cname -> pc
		for _, pc := range localPCs {
			if pc.ProjectID != lp.ID {
				continue
			}
			srv := srvByID[pc.ServerID]
			k := fmt.Sprintf("%s/%s", strings.TrimSpace(srv.Host), pc.ContainerNameOrID)
			localMap[k] = pc
		}

		remoteKeys := make(map[string]struct{})
		added := make([]string, 0)
		roleChanges := make([]RoleChangeItem, 0)
		for _, rc := range rp.Containers {
			k := fmt.Sprintf("%s/%s", strings.TrimSpace(rc.ServerHost), rc.ContainerName)
			remoteKeys[k] = struct{}{}
			lpc, ok := localMap[k]
			if !ok {
				added = append(added, fmt.Sprintf("%s (%s)", rc.ContainerName, rc.ServerHost))
			} else if lpc.RoleTag != rc.RoleTag {
				roleChanges = append(roleChanges, RoleChangeItem{
					ContainerName: rc.ContainerName,
					ServerHost:    rc.ServerHost,
					LocalRole:     lpc.RoleTag,
					RemoteRole:    rc.RoleTag,
				})
			}
		}

		onlyLocal := make([]string, 0)
		for k, lpc := range localMap {
			if _, ok := remoteKeys[k]; !ok {
				srv := srvByID[lpc.ServerID]
				onlyLocal = append(onlyLocal, fmt.Sprintf("%s (%s)", lpc.ContainerNameOrID, srv.Host))
			}
		}

		if len(added) == 0 && len(roleChanges) == 0 && strings.TrimSpace(lp.Description) == strings.TrimSpace(rp.Description) {
			continue // nothing new to merge from colleague
		}

		res.ProjectDiffs = append(res.ProjectDiffs, ProjectDiffItem{
			ProjectName:         rp.Name,
			Status:              "conflict",
			LocalDesc:           lp.Description,
			RemoteDesc:          rp.Description,
			LocalCount:          len(localMap),
			RemoteCount:         len(rp.Containers),
			AddedContainers:     added,
			OnlyLocalContainers: onlyLocal,
			RoleChanges:         roleChanges,
			UnmatchedServers:    unmatched,
			RemoteProject:       rp,
		})
	}

	return res, nil
}

// ApplyDecisions executes the user's confirmed Git-style merge selections against local SQLite.
func (s *Service) ApplyDecisions(req ApplyRequest) (*ApplySummary, error) {
	summary := &ApplySummary{}

	// 1. Apply Note decisions
	for _, nd := range req.Notes {
		if nd.Action != "take_remote" || nd.ServerID <= 0 {
			continue
		}
		if err := s.store.UpsertContainerNote(&db.ContainerNote{
			ServerID:      nd.ServerID,
			ContainerName: nd.ContainerName,
			Remark:        nd.RemoteRemark,
			Tags:          nd.RemoteTags,
		}); err != nil {
			return summary, err
		}
		summary.AppliedNotes++
	}

	// Build local server lookup for projects
	servers, err := s.store.ListServers()
	if err != nil {
		return summary, err
	}
	hostPortToSrv := make(map[string]db.Server)
	hostToSrv := make(map[string]db.Server)
	for _, srv := range servers {
		hostPortToSrv[fmt.Sprintf("%s:%d", strings.TrimSpace(srv.Host), srv.Port)] = srv
		hostToSrv[strings.TrimSpace(srv.Host)] = srv
	}
	findLocalServer := func(host string, port int) (db.Server, bool) {
		if srv, ok := hostPortToSrv[fmt.Sprintf("%s:%d", strings.TrimSpace(host), port)]; ok {
			return srv, true
		}
		if srv, ok := hostToSrv[strings.TrimSpace(host)]; ok {
			return srv, true
		}
		return db.Server{}, false
	}

	localProjects, err := s.store.ListProjects()
	if err != nil {
		return summary, err
	}
	projByName := make(map[string]db.Project)
	for _, p := range localProjects {
		projByName[p.Name] = p
	}

	// 2. Apply Project decisions
	for _, pd := range req.Projects {
		if pd.Action == "keep_local" || pd.Action == "" {
			continue
		}
		rp := pd.RemoteProject
		lp, exists := projByName[rp.Name]
		var projID int64
		if !exists {
			id, err := s.store.CreateProject(&db.Project{
				Name:        rp.Name,
				Description: rp.Description,
			})
			if err != nil {
				return summary, err
			}
			projID = id
		} else {
			projID = lp.ID
			if pd.Action == "merge_take_remote" && rp.Description != "" {
				lp.Description = rp.Description
				_ = s.store.UpdateProject(&lp)
			}
		}

		existingPCs, _ := s.store.ListProjectContainers(projID)
		existingMap := make(map[string]db.ProjectContainer)
		for _, pc := range existingPCs {
			existingMap[fmt.Sprintf("%d:%s", pc.ServerID, pc.ContainerNameOrID)] = pc
		}

		for _, rc := range rp.Containers {
			srv, ok := findLocalServer(rc.ServerHost, rc.ServerPort)
			if !ok {
				continue
			}
			key := fmt.Sprintf("%d:%s", srv.ID, rc.ContainerName)
			existing, hasExisting := existingMap[key]

			var pcID int64
			if hasExisting && pd.Action == "merge_keep_local" {
				pcID = existing.ID
			} else {
				id, err := s.store.AddProjectContainer(&db.ProjectContainer{
					ProjectID:         projID,
					ServerID:          srv.ID,
					ContainerNameOrID: rc.ContainerName,
					RoleTag:           rc.RoleTag,
					Remark:            rc.Remark,
				})
				if err != nil {
					return summary, err
				}
				pcID = id
				if !hasExisting {
					summary.AddedContainers++
				}
			}

			// Merge bookmarks without duplicating remotePath
			if len(rc.Bookmarks) > 0 && pcID > 0 {
				localBms, _ := s.store.ListBookmarks(pcID)
				bmPaths := make(map[string]struct{}, len(localBms))
				for _, b := range localBms {
					bmPaths[b.RemotePath] = struct{}{}
				}
				for _, rbm := range rc.Bookmarks {
					if _, dup := bmPaths[rbm.RemotePath]; dup {
						continue
					}
					if _, err := s.store.CreateBookmark(&db.ConfigBookmark{
						ProjectContainerID: pcID,
						Title:              rbm.Title,
						RemotePath:         rbm.RemotePath,
					}); err == nil {
						summary.AddedBookmarks++
					}
				}
			}
		}
		summary.AppliedProjects++
	}

	return summary, nil
}

func getLocalIPv4s() []string {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return nil
	}
	res := make([]string, 0)
	for _, a := range addrs {
		ipNet, ok := a.(*net.IPNet)
		if !ok || ipNet.IP.IsLoopback() {
			continue
		}
		v4 := ipNet.IP.To4()
		if v4 == nil {
			continue
		}
		res = append(res, v4.String())
	}
	return res
}
