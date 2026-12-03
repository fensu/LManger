package sshpool

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"LManger/internal/crypto"
	"LManger/internal/db"

	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
)

// ServerMetrics represents lightweight resource utilization and architecture for a server.
type ServerMetrics struct {
	ServerID  int64   `json:"serverId"`
	Online    bool    `json:"online"`
	CPU       float64 `json:"cpu"`  // percentage 0-100
	Mem       float64 `json:"mem"`  // percentage 0-100
	Disk      float64 `json:"disk"` // percentage 0-100
	Arch      string  `json:"arch"` // amd64, arm64, etc.
	Error     string  `json:"error"`
	UpdatedAt string  `json:"updatedAt"`
}

type safeBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *safeBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *safeBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

// Pool manages persistent SSH connections keyed by server ID.
type Pool struct {
	mu       sync.RWMutex
	clients  map[int64]*ssh.Client
	dialMus  map[int64]*sync.Mutex
	store    *db.Store
	cipher   *crypto.Cipher
	stopCh   chan struct{}
}

// NewPool creates a new SSH connection pool and starts the keepalive loop.
func NewPool(store *db.Store, c *crypto.Cipher) *Pool {
	p := &Pool{
		clients: make(map[int64]*ssh.Client),
		dialMus: make(map[int64]*sync.Mutex),
		store:   store,
		cipher:  c,
		stopCh:  make(chan struct{}),
	}
	go p.keepaliveLoop()
	return p
}

// Close closes all active SSH connections and stops background routines.
func (p *Pool) Close() {
	close(p.stopCh)
	p.mu.Lock()
	defer p.mu.Unlock()
	for id, cli := range p.clients {
		_ = cli.Close()
		delete(p.clients, id)
	}
}

// Invalidate closes and removes a cached SSH client (e.g., when server config changes or socket stalls).
func (p *Pool) Invalidate(serverID int64) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if cli, ok := p.clients[serverID]; ok {
		_ = cli.Close()
		delete(p.clients, serverID)
	}
}

func (p *Pool) invalidateIfMatch(serverID int64, target *ssh.Client) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if cur, ok := p.clients[serverID]; ok && cur == target {
		_ = cur.Close()
		delete(p.clients, serverID)
	}
}

func (p *Pool) getDialMutex(serverID int64) *sync.Mutex {
	p.mu.Lock()
	defer p.mu.Unlock()
	m, ok := p.dialMus[serverID]
	if !ok {
		m = &sync.Mutex{}
		p.dialMus[serverID] = m
	}
	return m
}

// ConnectedCount returns the number of currently pooled SSH connections.
func (p *Pool) ConnectedCount() int {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return len(p.clients)
}

func (p *Pool) keepaliveLoop() {
	ticker := time.NewTicker(20 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-p.stopCh:
			return
		case <-ticker.C:
			p.mu.RLock()
			snapshot := make(map[int64]*ssh.Client, len(p.clients))
			for id, cli := range p.clients {
				snapshot[id] = cli
			}
			p.mu.RUnlock()

			for id, cli := range snapshot {
				go func(serverID int64, client *ssh.Client) {
					done := make(chan error, 1)
					go func() {
						_, _, err := client.SendRequest("keepalive@openssh.com", true, nil)
						done <- err
					}()
					select {
					case err := <-done:
						if err != nil {
							p.invalidateIfMatch(serverID, client)
						}
					case <-time.After(5 * time.Second):
						p.invalidateIfMatch(serverID, client)
					}
				}(id, cli)
			}
		}
	}
}

func buildSSHConfig(username, authType, secret string) (*ssh.ClientConfig, error) {
	var authMethods []ssh.AuthMethod
	switch authType {
	case "key":
		keyBytes := []byte(secret)
		if !strings.Contains(secret, "BEGIN ") {
			trimmed := strings.TrimSpace(secret)
			if data, err := os.ReadFile(trimmed); err == nil {
				keyBytes = data
			}
		}
		signer, err := ssh.ParsePrivateKey(keyBytes)
		if err != nil {
			return nil, fmt.Errorf("parse private key failed: %w", err)
		}
		authMethods = append(authMethods, ssh.PublicKeys(signer))
	default:
		authMethods = append(authMethods, ssh.Password(secret))
		authMethods = append(authMethods, ssh.KeyboardInteractive(func(user, instruction string, questions []string, echos []bool) ([]string, error) {
			answers := make([]string, len(questions))
			for i := range questions {
				answers[i] = secret
			}
			return answers, nil
		}))
	}

	return &ssh.ClientConfig{
		User:            username,
		Auth:            authMethods,
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         15 * time.Second,
	}, nil
}

// DialRaw dials an SSH connection with TCP keepalive without caching.
func DialRaw(host string, port int, username, authType, secret string) (*ssh.Client, error) {
	if port <= 0 {
		port = 22
	}
	cfg, err := buildSSHConfig(username, authType, secret)
	if err != nil {
		return nil, err
	}
	addr := net.JoinHostPort(strings.TrimSpace(host), strconv.Itoa(port))
	dialer := &net.Dialer{
		Timeout:   12 * time.Second,
		KeepAlive: 15 * time.Second,
	}
	rawConn, err := dialer.Dial("tcp", addr)
	if err != nil {
		return nil, err
	}
	_ = rawConn.SetDeadline(time.Now().Add(15 * time.Second))
	c, chans, reqs, err := ssh.NewClientConn(rawConn, addr, cfg)
	if err != nil {
		_ = rawConn.Close()
		return nil, err
	}
	_ = rawConn.SetDeadline(time.Time{}) // clear handshake deadline
	return ssh.NewClient(c, chans, reqs), nil
}

// GetClient returns an active SSH client for serverID, deduplicating concurrent dials.
func (p *Pool) GetClient(serverID int64) (*ssh.Client, error) {
	p.mu.RLock()
	if cli, ok := p.clients[serverID]; ok {
		p.mu.RUnlock()
		return cli, nil
	}
	p.mu.RUnlock()

	dm := p.getDialMutex(serverID)
	dm.Lock()
	defer dm.Unlock()

	// Double-check after acquiring per-server dial lock.
	p.mu.RLock()
	if cli, ok := p.clients[serverID]; ok {
		p.mu.RUnlock()
		return cli, nil
	}
	p.mu.RUnlock()

	srv, err := p.store.GetServer(serverID)
	if err != nil {
		return nil, fmt.Errorf("load server %d: %w", serverID, err)
	}
	secret, err := p.cipher.Decrypt(srv.EncryptedSecret)
	if err != nil {
		return nil, fmt.Errorf("decrypt server secret: %w", err)
	}

	cli, err := DialRaw(srv.Host, srv.Port, srv.Username, srv.AuthType, secret)
	if err != nil {
		return nil, err
	}

	p.mu.Lock()
	p.clients[serverID] = cli
	p.mu.Unlock()
	return cli, nil
}

// RunCommand executes a command on the remote server with automatic reconnect on broken/stalled connection.
func (p *Pool) RunCommand(ctx context.Context, serverID int64, command string) (string, string, error) {
	out, stderr, cli, err := p.runOnce(ctx, serverID, command)
	if err != nil && (isConnectionBroken(err) || errors.Is(err, context.DeadlineExceeded)) {
		if cli != nil {
			p.invalidateIfMatch(serverID, cli)
		} else {
			p.Invalidate(serverID)
		}
		// Only retry if the caller context still has remaining budget
		if ctx.Err() == nil {
			out, stderr, _, err = p.runOnce(ctx, serverID, command)
		}
	}
	return out, stderr, err
}

func (p *Pool) runOnce(ctx context.Context, serverID int64, command string) (string, string, *ssh.Client, error) {
	type dialRes struct {
		cli *ssh.Client
		err error
	}
	dialCh := make(chan dialRes, 1)
	go func() {
		cli, err := p.GetClient(serverID)
		dialCh <- dialRes{cli: cli, err: err}
	}()

	var cli *ssh.Client
	select {
	case <-ctx.Done():
		return "", "", nil, fmt.Errorf("ssh connect timeout: %w", ctx.Err())
	case r := <-dialCh:
		if r.err != nil {
			return "", "", nil, r.err
		}
		cli = r.cli
	}

	type sessRes struct {
		sess *ssh.Session
		err  error
	}
	sessCh := make(chan sessRes, 1)
	go func() {
		sess, err := cli.NewSession()
		sessCh <- sessRes{sess: sess, err: err}
	}()

	var sess *ssh.Session
	select {
	case <-ctx.Done():
		p.invalidateIfMatch(serverID, cli)
		return "", "", cli, fmt.Errorf("ssh open session timeout: %w", ctx.Err())
	case r := <-sessCh:
		if r.err != nil {
			return "", "", cli, r.err
		}
		sess = r.sess
	}
	defer sess.Close()

	var stdoutBuf, stderrBuf safeBuffer
	sess.Stdout = &stdoutBuf
	sess.Stderr = &stderrBuf

	done := make(chan error, 1)
	go func() {
		done <- sess.Run(command)
	}()

	select {
	case <-ctx.Done():
		_ = sess.Signal(ssh.SIGKILL)
		_ = sess.Close()
		return stdoutBuf.String(), stderrBuf.String(), cli, fmt.Errorf("remote command timeout (%w)", ctx.Err())
	case err := <-done:
		return stdoutBuf.String(), stderrBuf.String(), cli, err
	}
}

// NewSFTP opens an SFTP client over the pooled SSH connection.
func (p *Pool) NewSFTP(serverID int64) (*sftp.Client, error) {
	cli, err := p.GetClient(serverID)
	if err != nil {
		return nil, err
	}
	sc, err := sftp.NewClient(cli)
	if err != nil {
		p.invalidateIfMatch(serverID, cli)
		cli, err = p.GetClient(serverID)
		if err != nil {
			return nil, err
		}
		return sftp.NewClient(cli)
	}
	return sc, nil
}

// ProbeMetrics collects CPU, memory, and root disk usage in one lightweight shell command.
func (p *Pool) ProbeMetrics(ctx context.Context, serverID int64) ServerMetrics {
	m := ServerMetrics{
		ServerID:  serverID,
		UpdatedAt: time.Now().Format("15:04:05"),
	}
	cmd := `sh -c '
cpu=$(awk "/^cpu /{u=\$2+\$4; t=\$2+\$4+\$5; if(t>0) printf \"%.1f\", u*100/t; else print 0}" /proc/stat 2>/dev/null || echo 0)
mem=$(free 2>/dev/null | awk "/^Mem:/{if(\$2>0) printf \"%.1f\", (\$2-\$7)*100/\$2; else print 0}")
if [ -z "$mem" ]; then mem=$(free 2>/dev/null | awk "/^Mem:/{if(\$2>0) printf \"%.1f\", \$3*100/\$2; else print 0}"); fi
disk=$(df -P / 2>/dev/null | awk "NR==2{gsub(/%/,\"\",\$5); print \$5}")
arch=$(uname -m 2>/dev/null || echo "")
echo "${cpu:-0}|${mem:-0}|${disk:-0}|${arch}"
'`
	out, _, err := p.RunCommand(ctx, serverID, cmd)
	if err != nil {
		m.Online = false
		m.Error = err.Error()
		return m
	}
	m.Online = true
	parts := strings.Split(strings.TrimSpace(out), "|")
	if len(parts) >= 3 {
		m.CPU, _ = strconv.ParseFloat(strings.TrimSpace(parts[0]), 64)
		m.Mem, _ = strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
		m.Disk, _ = strconv.ParseFloat(strings.TrimSpace(parts[2]), 64)
	}
	if len(parts) >= 4 {
		m.Arch = normalizeArch(strings.TrimSpace(parts[3]))
	}
	return m
}

func normalizeArch(raw string) string {
	switch strings.ToLower(raw) {
	case "x86_64", "amd64":
		return "amd64"
	case "aarch64", "arm64":
		return "arm64"
	case "armv7l", "armhf":
		return "arm"
	default:
		return raw
	}
}

func isConnectionBroken(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, net.ErrClosed) {
		return true
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "eof") ||
		strings.Contains(msg, "broken pipe") ||
		strings.Contains(msg, "connection reset") ||
		strings.Contains(msg, "use of closed network connection") ||
		strings.Contains(msg, "session timeout")
}
