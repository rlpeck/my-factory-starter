package steps

import (
	"encoding/json"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type testControl struct {
	mu       sync.Mutex
	path     string
	listener net.Listener
	peers    []net.Conn
	held     map[string]int
	released bool
	changed  chan struct{}
}

func newTestControl(root string) (*testControl, error) {
	c := &testControl{path: filepath.Join(root, "machines.sock"), held: map[string]int{}, changed: make(chan struct{}, 1)}
	l, err := net.Listen("unix", c.path)
	if err != nil {
		return nil, err
	}
	c.listener = l
	go func() {
		for {
			peer, err := l.Accept()
			if err != nil {
				return
			}
			var message struct {
				Role string `json:"role"`
			}
			if json.NewDecoder(peer).Decode(&message) != nil {
				peer.Close()
				continue
			}
			c.mu.Lock()
			c.held[message.Role]++
			if c.released {
				_, _ = peer.Write([]byte("g"))
				peer.Close()
			} else {
				c.peers = append(c.peers, peer)
			}
			c.mu.Unlock()
			select {
			case c.changed <- struct{}{}:
			default:
			}
		}
	}()
	return c, nil
}
func (c *testControl) wait(role string) error {
	timer := time.NewTimer(10 * time.Second)
	defer timer.Stop()
	for {
		c.mu.Lock()
		held := c.held[role]
		c.mu.Unlock()
		if held > 0 {
			return nil
		}
		select {
		case <-c.changed:
		case <-timer.C:
			return fmt.Errorf("%s never reached its controlled gate", role)
		}
	}
}
func (c *testControl) release() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.released = true
	for _, peer := range c.peers {
		_, _ = peer.Write([]byte("g"))
		peer.Close()
	}
	c.peers = nil
}
func (c *testControl) close() {
	c.listener.Close()
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, peer := range c.peers {
		peer.Close()
	}
}

type liveWatch struct {
	mu      sync.Mutex
	text    strings.Builder
	changed chan struct{}
	done    chan struct{}
	err     error
	cmd     *exec.Cmd
}

func (w *liveWatch) Write(data []byte) (int, error) {
	w.mu.Lock()
	n, _ := w.text.Write(data)
	w.mu.Unlock()
	select {
	case w.changed <- struct{}{}:
	default:
	}
	return n, nil
}
func (w *liveWatch) snapshot() string { w.mu.Lock(); defer w.mu.Unlock(); return w.text.String() }
func (w *liveWatch) waitFor(text string) error {
	timer := time.NewTimer(10 * time.Second)
	defer timer.Stop()
	for {
		if strings.Contains(w.snapshot(), text) {
			return nil
		}
		select {
		case <-w.changed:
		case <-w.done:
			return fmt.Errorf("watch ended before %q: %s", text, w.snapshot())
		case <-timer.C:
			return fmt.Errorf("watch never showed %q: %s", text, w.snapshot())
		}
	}
}
func (w *liveWatch) close() {
	if w.cmd.Process != nil {
		_ = w.cmd.Process.Kill()
	}
	<-w.done
}
func (s *scenario) startWatch(name string) error {
	if s.watcher != nil {
		s.watcher.close()
	}
	w := &liveWatch{changed: make(chan struct{}, 1), done: make(chan struct{})}
	w.cmd = exec.Command(filepath.Join(s.root, "factory", "factory"), "watch", name, "--target", s.target)
	w.cmd.Dir = s.root
	w.cmd.Env = s.lastEnv
	w.cmd.Stdout = w
	w.cmd.Stderr = w
	if err := w.cmd.Start(); err != nil {
		return err
	}
	s.watcher = w
	go func() { w.err = w.cmd.Wait(); close(w.done) }()
	return w.waitFor("run | running")
}
func (s *scenario) watchText() string {
	if s.watcher != nil {
		return s.watcher.snapshot()
	}
	return s.watched
}
func (s *scenario) controlCommand(action, name, target string) (map[string]any, error) {
	conn, err := net.Dial("unix", filepath.Join(s.root, "daemon", "control.sock"))
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(10 * time.Second))
	if err := json.NewEncoder(conn).Encode(map[string]any{"Action": action, "Name": name, "Target": target}); err != nil {
		return nil, err
	}
	var response map[string]any
	if err := json.NewDecoder(conn).Decode(&response); err != nil {
		return nil, err
	}
	if message, _ := response["Error"].(string); message != "" {
		return response, fmt.Errorf("%s", message)
	}
	return response, nil
}
func (s *scenario) stopDaemon() { _, _ = s.controlCommand("stop", "", "") }
func (s *scenario) startHeld(name string, roles []string, text string) error {
	if err := s.selectRun(name); err != nil {
		return err
	}
	s.holdRoles = roles
	if text != "" {
		if len(s.says) == 0 {
			s.says = []string{text}
		} else {
			s.says[0] = text
		}
	}
	s.onlyStart = true
	defer func() { s.onlyStart = false }()
	if err := s.run(false, false); err != nil {
		return err
	}
	if err := s.success(); err != nil {
		return err
	}
	for _, role := range roles {
		if err := s.control.wait(role); err != nil {
			return err
		}
	}
	return nil
}
func (s *scenario) finishRun() error {
	if s.control != nil {
		s.control.release()
	}
	if s.watcher == nil {
		if err := s.startWatch(s.runName); err != nil {
			return err
		}
	}
	select {
	case <-s.watcher.done:
		s.runErr = s.watcher.err
		s.output = append(s.output, []byte(s.watcher.snapshot())...)
		s.finished = true
		return s.success()
	case <-time.After(15 * time.Second):
		return fmt.Errorf("run did not finish")
	}
}

var _ = os.ErrNotExist
