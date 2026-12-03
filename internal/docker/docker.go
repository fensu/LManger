package docker

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"
	"sync"
	"time"

	"LManger/internal/sshpool"

	"github.com/google/uuid"
)

// ContainerSummary represents an entry from `docker ps -a`.
type ContainerSummary struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	Image          string `json:"image"`
	State          string `json:"state"`  // running, exited, paused, restarting...
	Status         string `json:"status"` // Up 3 days, Exited (0) ...
	Ports          string `json:"ports"`
	Created        string `json:"created"`
	ComposeProject string `json:"composeProject"`
}

// ContainerStats represents live resource usage from `docker stats --no-stream`.
type ContainerStats struct {
	CPUPerc   string `json:"cpuPerc"`
	MemUsage  string `json:"memUsage"`
	MemPerc   string `json:"memPerc"`
	NetIO     string `json:"netIo"`
	BlockIO   string `json:"blockIo"`
	PIDs      string `json:"pids"`
	UpdatedAt string `json:"updatedAt"`
}

// PortMapping represents a container port binding.
type PortMapping struct {
	HostIP        string `json:"hostIp"`
	HostPort      string `json:"hostPort"`
	ContainerPort string `json:"containerPort"`
	Protocol      string `json:"protocol"`
}

// MountInfo represents a host-to-container mount mapping.
type MountInfo struct {
	Type        string `json:"type"`
	Source      string `json:"source"`
	Destination string `json:"destination"`
	Mode        string `json:"mode"`
	RW          bool   `json:"rw"`
}

// EnvVar represents a container environment variable.
type EnvVar struct {
	Key       string `json:"key"`
	Value     string `json:"value"`
	Sensitive bool   `json:"sensitive"`
}

// ContainerDetail holds parsed metadata from `docker inspect`.
type ContainerDetail struct {
	ID            string        `json:"id"`
	ShortID       string        `json:"shortId"`
	Name          string        `json:"name"`
	Image         string        `json:"image"`
	State         string        `json:"state"`
	Running       bool          `json:"running"`
	StartedAt     string        `json:"startedAt"`
	FinishedAt    string        `json:"finishedAt"`
	RestartCount  int           `json:"restartCount"`
	Pid           int           `json:"pid"`
	RestartPolicy string        `json:"restartPolicy"`
	Ports         []PortMapping `json:"ports"`
	Mounts        []MountInfo   `json:"mounts"`
	Env           []EnvVar      `json:"env"`
	Networks      []string      `json:"networks"`
	IPAddress     string        `json:"ipAddress"`
}

type logStream struct {
	cancel context.CancelFunc
	close  func()
}

// Service handles remote Docker CLI operations over SSH.
type Service struct {
	pool    *sshpool.Pool
	mu      sync.Mutex
	streams map[string]*logStream
}

// NewService creates a Docker service backed by the SSH connection pool.
func NewService(pool *sshpool.Pool) *Service {
	return &Service{
		pool:    pool,
		streams: make(map[string]*logStream),
	}
}

// ShellQuote safely single-quotes a string for POSIX sh.
func ShellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// ListContainers returns all containers (running and stopped) on a server using a lightweight tab-delimited format.
func (s *Service) ListContainers(ctx context.Context, serverID int64) ([]ContainerSummary, error) {
	cmd := `docker ps -a --format '{{.ID}}	{{.Names}}	{{.Image}}	{{.State}}	{{.Status}}	{{.Ports}}	{{.Label "com.docker.compose.project"}}'`
	out, stderr, err := s.pool.RunCommand(ctx, serverID, cmd)
	if err != nil {
		msg := strings.TrimSpace(stderr)
		if msg == "" {
			msg = err.Error()
		}
		return nil, fmt.Errorf("docker ps failed: %s", msg)
	}

	res := make([]ContainerSummary, 0)
	scanner := bufio.NewScanner(strings.NewReader(out))
	scanner.Buffer(make([]byte, 64*1024), 4*1024*1024)
	for scanner.Scan() {
		line := strings.TrimRight(scanner.Text(), "\r\n")
		if strings.TrimSpace(line) == "" {
			continue
		}
		parts := strings.Split(line, "\t")
		if len(parts) < 4 {
			continue
		}
		id := strings.TrimSpace(parts[0])
		rawName := strings.TrimSpace(parts[1])
		image := strings.TrimSpace(parts[2])
		state := strings.ToLower(strings.TrimSpace(parts[3]))
		status := ""
		ports := ""
		composeProj := ""
		if len(parts) >= 5 {
			status = strings.TrimSpace(parts[4])
		}
		if len(parts) >= 6 {
			ports = strings.TrimSpace(parts[5])
		}
		if len(parts) >= 7 {
			composeProj = strings.TrimSpace(parts[6])
		}
		name := strings.TrimPrefix(strings.Split(rawName, ",")[0], "/")
		res = append(res, ContainerSummary{
			ID:             id,
			Name:           name,
			Image:          image,
			State:          state,
			Status:         status,
			Ports:          ports,
			ComposeProject: composeProj,
		})
	}
	sort.Slice(res, func(i, j int) bool {
		if res[i].State != res[j].State {
			if res[i].State == "running" {
				return true
			}
			if res[j].State == "running" {
				return false
			}
		}
		return res[i].Name < res[j].Name
	})
	return res, nil
}

// InspectContainer runs `docker inspect` and parses structured metadata.
func (s *Service) InspectContainer(ctx context.Context, serverID int64, target string) (*ContainerDetail, error) {
	cmd := fmt.Sprintf(`PATH="$PATH:/usr/local/bin:/usr/bin:/sbin" docker inspect --format '{{json .}}' %s`, ShellQuote(target))
	out, stderr, err := s.pool.RunCommand(ctx, serverID, cmd)
	if err != nil {
		msg := strings.TrimSpace(stderr)
		if msg == "" {
			msg = err.Error()
		}
		return nil, fmt.Errorf("docker inspect failed: %s", msg)
	}

	var raw struct {
		ID           string `json:"Id"`
		Name         string `json:"Name"`
		RestartCount int    `json:"RestartCount"`
		State        struct {
			Status     string `json:"Status"`
			Running    bool   `json:"Running"`
			Pid        int    `json:"Pid"`
			StartedAt  string `json:"StartedAt"`
			FinishedAt string `json:"FinishedAt"`
		} `json:"State"`
		Config struct {
			Image string   `json:"Image"`
			Env   []string `json:"Env"`
		} `json:"Config"`
		HostConfig struct {
			RestartPolicy struct {
				Name string `json:"Name"`
			} `json:"RestartPolicy"`
		} `json:"HostConfig"`
		Mounts []struct {
			Type        string `json:"Type"`
			Source      string `json:"Source"`
			Destination string `json:"Destination"`
			Mode        string `json:"Mode"`
			RW          bool   `json:"RW"`
		} `json:"Mounts"`
		NetworkSettings struct {
			Ports    map[string][]struct {
				HostIP   string `json:"HostIp"`
				HostPort string `json:"HostPort"`
			} `json:"Ports"`
			Networks map[string]struct {
				IPAddress string `json:"IPAddress"`
			} `json:"Networks"`
		} `json:"NetworkSettings"`
	}

	if err := json.Unmarshal([]byte(strings.TrimSpace(out)), &raw); err != nil {
		return nil, fmt.Errorf("parse inspect json: %w", err)
	}

	shortID := raw.ID
	if len(shortID) > 12 {
		shortID = shortID[:12]
	}

	detail := &ContainerDetail{
		ID:            raw.ID,
		ShortID:       shortID,
		Name:          strings.TrimPrefix(raw.Name, "/"),
		Image:         raw.Config.Image,
		State:         strings.ToLower(raw.State.Status),
		Running:       raw.State.Running,
		StartedAt:     raw.State.StartedAt,
		FinishedAt:    raw.State.FinishedAt,
		RestartCount:  raw.RestartCount,
		Pid:           raw.State.Pid,
		RestartPolicy: raw.HostConfig.RestartPolicy.Name,
		Ports:         make([]PortMapping, 0),
		Mounts:        make([]MountInfo, 0, len(raw.Mounts)),
		Env:           make([]EnvVar, 0, len(raw.Config.Env)),
		Networks:      make([]string, 0, len(raw.NetworkSettings.Networks)),
	}

	// Parse ports
	for cPortProto, bindings := range raw.NetworkSettings.Ports {
		cPort := cPortProto
		proto := "tcp"
		if parts := strings.SplitN(cPortProto, "/", 2); len(parts) == 2 {
			cPort = parts[0]
			proto = parts[1]
		}
		if len(bindings) == 0 {
			detail.Ports = append(detail.Ports, PortMapping{
				ContainerPort: cPort,
				Protocol:      proto,
			})
			continue
		}
		for _, b := range bindings {
			// Skip duplicate IPv6 :: if 0.0.0.0 already covers it, or keep distinct
			detail.Ports = append(detail.Ports, PortMapping{
				HostIP:        b.HostIP,
				HostPort:      b.HostPort,
				ContainerPort: cPort,
				Protocol:      proto,
			})
		}
	}
	sort.Slice(detail.Ports, func(i, j int) bool {
		if detail.Ports[i].HostPort != detail.Ports[j].HostPort {
			return detail.Ports[i].HostPort < detail.Ports[j].HostPort
		}
		return detail.Ports[i].ContainerPort < detail.Ports[j].ContainerPort
	})

	// Parse mounts
	for _, m := range raw.Mounts {
		detail.Mounts = append(detail.Mounts, MountInfo{
			Type:        m.Type,
			Source:      m.Source,
			Destination: m.Destination,
			Mode:        m.Mode,
			RW:          m.RW,
		})
	}

	// Parse env
	for _, e := range raw.Config.Env {
		k, v := e, ""
		if idx := strings.Index(e, "="); idx >= 0 {
			k = e[:idx]
			v = e[idx+1:]
		}
		detail.Env = append(detail.Env, EnvVar{
			Key:       k,
			Value:     v,
			Sensitive: isSensitiveKey(k),
		})
	}
	sort.Slice(detail.Env, func(i, j int) bool {
		return detail.Env[i].Key < detail.Env[j].Key
	})

	for netName, netInfo := range raw.NetworkSettings.Networks {
		detail.Networks = append(detail.Networks, netName)
		if detail.IPAddress == "" && netInfo.IPAddress != "" {
			detail.IPAddress = netInfo.IPAddress
		}
	}
	sort.Strings(detail.Networks)

	return detail, nil
}

func isSensitiveKey(key string) bool {
	u := strings.ToUpper(key)
	keywords := []string{"PASS", "SECRET", "TOKEN", "KEY", "PWD", "CREDENTIAL", "DSN", "AUTH", "PRIVATE", "JDBC", "REDIS_URL", "DATABASE_URL"}
	for _, kw := range keywords {
		if strings.Contains(u, kw) {
			return true
		}
	}
	return false
}

// ControlContainer executes start, stop, or restart on a container.
func (s *Service) ControlContainer(ctx context.Context, serverID int64, target string, action string) error {
	switch action {
	case "start", "stop", "restart":
	default:
		return fmt.Errorf("unsupported docker action: %s", action)
	}
	cmd := fmt.Sprintf(`PATH="$PATH:/usr/local/bin:/usr/bin:/sbin" docker %s %s`, action, ShellQuote(target))
	_, stderr, err := s.pool.RunCommand(ctx, serverID, cmd)
	if err != nil {
		msg := strings.TrimSpace(stderr)
		if msg == "" {
			msg = err.Error()
		}
		return fmt.Errorf("docker %s failed: %s", action, msg)
	}
	return nil
}

// GetContainerStats runs a single lightweight `docker stats --no-stream` for one container.
func (s *Service) GetContainerStats(ctx context.Context, serverID int64, target string) (*ContainerStats, error) {
	cmd := fmt.Sprintf(
		`docker stats --no-stream --format '{{.CPUPerc}}	{{.MemUsage}}	{{.MemPerc}}	{{.NetIO}}	{{.BlockIO}}	{{.PIDs}}' %s`,
		ShellQuote(target),
	)
	out, stderr, err := s.pool.RunCommand(ctx, serverID, cmd)
	if err != nil {
		msg := strings.TrimSpace(stderr)
		if msg == "" {
			msg = err.Error()
		}
		return nil, fmt.Errorf("docker stats failed: %s", msg)
	}
	line := strings.TrimSpace(out)
	if line == "" {
		return nil, fmt.Errorf("no stats returned for %s", target)
	}
	parts := strings.Split(line, "\t")
	st := &ContainerStats{
		UpdatedAt: time.Now().Format("15:04:05"),
	}
	if len(parts) > 0 {
		st.CPUPerc = strings.TrimSpace(parts[0])
	}
	if len(parts) > 1 {
		st.MemUsage = strings.TrimSpace(parts[1])
	}
	if len(parts) > 2 {
		st.MemPerc = strings.TrimSpace(parts[2])
	}
	if len(parts) > 3 {
		st.NetIO = strings.TrimSpace(parts[3])
	}
	if len(parts) > 4 {
		st.BlockIO = strings.TrimSpace(parts[4])
	}
	if len(parts) > 5 {
		st.PIDs = strings.TrimSpace(parts[5])
	}
	return st, nil
}

// StartLogStream starts `docker logs -f --tail <tail> <target>` and emits lines via callbacks.
func (s *Service) StartLogStream(
	parentCtx context.Context,
	serverID int64,
	target string,
	tail int,
	onLine func(streamID string, line string),
	onExit func(streamID string, errMsg string),
) (string, error) {
	if tail <= 0 {
		tail = 300
	}
	cli, err := s.pool.GetClient(serverID)
	if err != nil {
		return "", err
	}
	sess, err := cli.NewSession()
	if err != nil {
		s.pool.Invalidate(serverID)
		cli, err = s.pool.GetClient(serverID)
		if err != nil {
			return "", err
		}
		sess, err = cli.NewSession()
		if err != nil {
			return "", err
		}
	}

	stdoutPipe, err := sess.StdoutPipe()
	if err != nil {
		_ = sess.Close()
		return "", err
	}
	stderrPipe, err := sess.StderrPipe()
	if err != nil {
		_ = sess.Close()
		return "", err
	}

	cmd := fmt.Sprintf("docker logs -f -t --tail %d %s", tail, ShellQuote(target))
	if err := sess.Start(cmd); err != nil {
		_ = sess.Close()
		return "", err
	}

	streamID := uuid.NewString()
	ctx, cancel := context.WithCancel(parentCtx)

	s.mu.Lock()
	s.streams[streamID] = &logStream{
		cancel: cancel,
		close:  func() { _ = sess.Close() },
	}
	s.mu.Unlock()

	readPipe := func(r io.Reader) {
		scanner := bufio.NewScanner(r)
		scanner.Buffer(make([]byte, 64*1024), 1024*1024)
		for scanner.Scan() {
			select {
			case <-ctx.Done():
				return
			default:
				onLine(streamID, scanner.Text())
			}
		}
	}

	go func() {
		var wg sync.WaitGroup
		wg.Add(2)
		go func() { defer wg.Done(); readPipe(stdoutPipe) }()
		go func() { defer wg.Done(); readPipe(stderrPipe) }()

		waitErr := sess.Wait()
		wg.Wait()
		_ = sess.Close()

		s.mu.Lock()
		delete(s.streams, streamID)
		s.mu.Unlock()

		errMsg := ""
		if waitErr != nil && ctx.Err() == nil {
			errMsg = waitErr.Error()
		}
		onExit(streamID, errMsg)
	}()

	return streamID, nil
}

// StopLogStream terminates an active log stream.
func (s *Service) StopLogStream(streamID string) {
	s.mu.Lock()
	ls, ok := s.streams[streamID]
	if ok {
		delete(s.streams, streamID)
	}
	s.mu.Unlock()

	if ok {
		ls.cancel()
		ls.close()
	}
}

// StopAllLogStreams terminates all active log streams.
func (s *Service) StopAllLogStreams() {
	s.mu.Lock()
	all := make([]*logStream, 0, len(s.streams))
	for id, ls := range s.streams {
		all = append(all, ls)
		delete(s.streams, id)
	}
	s.mu.Unlock()

	for _, ls := range all {
		ls.cancel()
		ls.close()
	}
}
