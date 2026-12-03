package terminal

import (
	"fmt"
	"io"
	"os/exec"
	"runtime"
	"strconv"
	"sync"

	"LManger/internal/docker"
	"LManger/internal/sshpool"

	"github.com/google/uuid"
	"golang.org/x/crypto/ssh"
)

type ptySession struct {
	sess  *ssh.Session
	stdin io.WriteCloser
}

// Service manages interactive SSH PTY sessions for xterm.js.
type Service struct {
	pool     *sshpool.Pool
	mu       sync.Mutex
	sessions map[string]*ptySession
}

// NewService creates a new PTY terminal service.
func NewService(pool *sshpool.Pool) *Service {
	return &Service{
		pool:     pool,
		sessions: make(map[string]*ptySession),
	}
}

// StartSession opens an SSH PTY running either `docker exec -it <container>` or the host login shell.
func (s *Service) StartSession(
	serverID int64,
	containerName string,
	cols int,
	rows int,
	onData func(sessionID string, data string),
	onExit func(sessionID string, reason string),
) (string, error) {
	return s.startPTY(serverID, containerName, "", cols, rows, onData, onExit)
}

// StartHostAtPath opens an SSH PTY on the host and immediately cds into targetPath (or its parent dir if targetPath is a file).
func (s *Service) StartHostAtPath(
	serverID int64,
	targetPath string,
	cols int,
	rows int,
	onData func(sessionID string, data string),
	onExit func(sessionID string, reason string),
) (string, error) {
	return s.startPTY(serverID, "", targetPath, cols, rows, onData, onExit)
}

func (s *Service) startPTY(
	serverID int64,
	containerName string,
	hostPath string,
	cols int,
	rows int,
	onData func(sessionID string, data string),
	onExit func(sessionID string, reason string),
) (string, error) {
	if cols <= 0 {
		cols = 100
	}
	if rows <= 0 {
		rows = 28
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

	modes := ssh.TerminalModes{
		ssh.ECHO:          1,
		ssh.TTY_OP_ISPEED: 14400,
		ssh.TTY_OP_OSPEED: 14400,
	}
	if err := sess.RequestPty("xterm-256color", rows, cols, modes); err != nil {
		_ = sess.Close()
		return "", fmt.Errorf("request pty: %w", err)
	}

	stdin, err := sess.StdinPipe()
	if err != nil {
		_ = sess.Close()
		return "", err
	}
	stdout, err := sess.StdoutPipe()
	if err != nil {
		_ = sess.Close()
		return "", err
	}
	stderr, err := sess.StderrPipe()
	if err != nil {
		_ = sess.Close()
		return "", err
	}

	if containerName != "" {
		cmd := fmt.Sprintf("docker exec -it %s sh -c 'if command -v bash >/dev/null 2>&1; then exec bash; else exec sh; fi'", docker.ShellQuote(containerName))
		if err := sess.Start(cmd); err != nil {
			_ = sess.Close()
			return "", fmt.Errorf("start docker exec: %w", err)
		}
	} else if hostPath != "" {
		cmd := fmt.Sprintf(
			`sh -c 'p=%s; if [ -d "$p" ]; then cd "$p"; else cd "$(dirname "$p")" 2>/dev/null || true; fi; pwd; ls -lah; if command -v bash >/dev/null 2>&1; then exec bash; else exec sh; fi'`,
			docker.ShellQuote(hostPath),
		)
		if err := sess.Start(cmd); err != nil {
			_ = sess.Close()
			return "", fmt.Errorf("start host shell at path: %w", err)
		}
	} else {
		if err := sess.Shell(); err != nil {
			_ = sess.Close()
			return "", fmt.Errorf("start host shell: %w", err)
		}
	}

	sessionID := uuid.NewString()
	s.mu.Lock()
	s.sessions[sessionID] = &ptySession{sess: sess, stdin: stdin}
	s.mu.Unlock()

	pipeReader := func(r io.Reader) {
		buf := make([]byte, 8192)
		for {
			n, err := r.Read(buf)
			if n > 0 {
				onData(sessionID, string(buf[:n]))
			}
			if err != nil {
				return
			}
		}
	}

	go func() {
		var wg sync.WaitGroup
		wg.Add(2)
		go func() { defer wg.Done(); pipeReader(stdout) }()
		go func() { defer wg.Done(); pipeReader(stderr) }()

		waitErr := sess.Wait()
		wg.Wait()
		_ = sess.Close()

		s.mu.Lock()
		delete(s.sessions, sessionID)
		s.mu.Unlock()

		reason := ""
		if waitErr != nil {
			reason = waitErr.Error()
		}
		onExit(sessionID, reason)
	}()

	return sessionID, nil
}

// Write sends user keystrokes to the PTY.
func (s *Service) Write(sessionID string, data string) error {
	s.mu.Lock()
	ps, ok := s.sessions[sessionID]
	s.mu.Unlock()
	if !ok {
		return fmt.Errorf("terminal session not found")
	}
	_, err := ps.stdin.Write([]byte(data))
	return err
}

// Resize updates the remote PTY window dimensions.
func (s *Service) Resize(sessionID string, cols int, rows int) error {
	if cols <= 0 || rows <= 0 {
		return nil
	}
	s.mu.Lock()
	ps, ok := s.sessions[sessionID]
	s.mu.Unlock()
	if !ok {
		return nil
	}
	return ps.sess.WindowChange(rows, cols)
}

// Close closes a single PTY session.
func (s *Service) Close(sessionID string) {
	s.mu.Lock()
	ps, ok := s.sessions[sessionID]
	if ok {
		delete(s.sessions, sessionID)
	}
	s.mu.Unlock()
	if ok {
		_ = ps.stdin.Close()
		_ = ps.sess.Close()
	}
}

// CloseAll terminates all active PTY sessions.
func (s *Service) CloseAll() {
	s.mu.Lock()
	all := make([]*ptySession, 0, len(s.sessions))
	for id, ps := range s.sessions {
		all = append(all, ps)
		delete(s.sessions, id)
	}
	s.mu.Unlock()
	for _, ps := range all {
		_ = ps.stdin.Close()
		_ = ps.sess.Close()
	}
}

// OpenExternalTerminal launches Windows Terminal (or cmd fallback) with an SSH command.
func OpenExternalTerminal(host string, port int, username string, containerName string) error {
	if port <= 0 {
		port = 22
	}
	target := fmt.Sprintf("%s@%s", username, host)
	args := []string{"-t", "-p", strconv.Itoa(port), target}
	if containerName != "" {
		remoteCmd := fmt.Sprintf("docker exec -it %s sh -c 'if command -v bash >/dev/null 2>&1; then exec bash; else exec sh; fi'", docker.ShellQuote(containerName))
		args = append(args, remoteCmd)
	}

	switch runtime.GOOS {
	case "windows":
		if wtPath, err := exec.LookPath("wt.exe"); err == nil {
			wtArgs := append([]string{"ssh"}, args...)
			return exec.Command(wtPath, wtArgs...).Start()
		}
		cmdArgs := append([]string{"/c", "start", "ssh"}, args...)
		return exec.Command("cmd.exe", cmdArgs...).Start()
	case "darwin":
		sshCmd := "ssh " + joinShellArgs(args)
		script := fmt.Sprintf(`tell application "Terminal" to do script %q`, sshCmd)
		return exec.Command("osascript", "-e", script).Start()
	case "linux":
		sshArgs := append([]string{"ssh"}, args...)
		for _, term := range []struct {
			bin  string
			flag string
		}{
			{"x-terminal-emulator", "-e"},
			{"gnome-terminal", "--"},
			{"konsole", "-e"},
			{"xterm", "-e"},
		} {
			if p, err := exec.LookPath(term.bin); err == nil {
				return exec.Command(p, append([]string{term.flag}, sshArgs...)...).Start()
			}
		}
		return fmt.Errorf("未检测到可用的 Linux 终端模拟器")
	default:
		return fmt.Errorf("当前系统 (%s) 暂不支持唤起外部终端", runtime.GOOS)
	}
}

func joinShellArgs(args []string) string {
	out := make([]string, 0, len(args))
	for _, a := range args {
		if a == "" || containsSpaceOrQuote(a) {
			out = append(out, docker.ShellQuote(a))
		} else {
			out = append(out, a)
		}
	}
	res := ""
	for i, s := range out {
		if i > 0 {
			res += " "
		}
		res += s
	}
	return res
}

func containsSpaceOrQuote(s string) bool {
	for _, r := range s {
		if r == ' ' || r == '\'' || r == '"' || r == ';' {
			return true
		}
	}
	return false
}
