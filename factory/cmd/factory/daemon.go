package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"sync"
	"syscall"
	"time"
)

type command struct {
	Action, Name, Line, Seed, Target string
	MaxAttempts                      int
}
type reply struct {
	Error        string
	Running      bool
	Name, Target string
}
type activeRun struct {
	cfg    runConfig
	cancel context.CancelFunc
	done   chan struct{}
}
type daemon struct {
	mu       sync.Mutex
	active   *activeRun
	listener net.Listener
}
type readyKey struct{}

func waitRun(name, target string) error {
	abs, err := filepath.Abs(target)
	if err != nil {
		return err
	}
	for {
		status, err := daemonCommand(command{Action: "status"}, false)
		if err != nil {
			return nil
		}
		if !status.Running || status.Name != name || status.Target != abs {
			return nil
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func runtimeDir() string {
	if dir := os.Getenv("FACTORY_RUNTIME_DIR"); dir != "" {
		return dir
	}
	instance := os.Getenv("FACTORY_INSTANCE")
	if instance == "" {
		instance, _ = os.Executable()
	}
	hash := sha256.Sum256([]byte(instance))
	return filepath.Join(os.TempDir(), fmt.Sprintf("factory-%d-%s", os.Getuid(), hex.EncodeToString(hash[:8])))
}
func daemonCommand(req command, start bool) (reply, error) {
	dir := runtimeDir()
	path := filepath.Join(dir, "control.sock")
	conn, err := net.Dial("unix", path)
	if err != nil && start {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return reply{}, err
		}
		executable, err := os.Executable()
		if err != nil {
			return reply{}, err
		}
		log, err := os.OpenFile(filepath.Join(dir, "daemon.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
		if err != nil {
			return reply{}, err
		}
		cmd := exec.Command(executable, "_serve", dir)
		cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
		cmd.Stdout = log
		cmd.Stderr = log
		err = cmd.Start()
		log.Close()
		if err != nil {
			return reply{}, err
		}
		_ = cmd.Process.Release()
		deadline := time.Now().Add(5 * time.Second)
		for {
			conn, err = net.Dial("unix", path)
			if err == nil {
				break
			}
			if time.Now().After(deadline) {
				return reply{}, fmt.Errorf("factory did not start: %w (see %s)", err, filepath.Join(dir, "daemon.log"))
			}
			time.Sleep(10 * time.Millisecond)
		}
	}
	if err != nil {
		return reply{}, err
	}
	defer conn.Close()
	if err := json.NewEncoder(conn).Encode(req); err != nil {
		return reply{}, err
	}
	var response reply
	if err := json.NewDecoder(conn).Decode(&response); err != nil {
		return reply{}, err
	}
	if response.Error != "" {
		return response, fmt.Errorf("%s", response.Error)
	}
	return response, nil
}
func serve(dir string) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	lock, err := os.OpenFile(filepath.Join(dir, "lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return err
	}
	defer lock.Close()
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return err
	}
	path := filepath.Join(dir, "control.sock")
	_ = os.Remove(path)
	listener, err := net.Listen("unix", path)
	if err != nil {
		return err
	}
	defer listener.Close()
	defer os.Remove(path)
	d := &daemon{listener: listener}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() { <-ctx.Done(); d.stop("", "", true) }()
	for {
		conn, err := listener.Accept()
		if err != nil {
			return nil
		}
		go d.handle(conn)
	}
}
func (d *daemon) handle(conn net.Conn) {
	defer conn.Close()
	var req command
	if err := json.NewDecoder(conn).Decode(&req); err != nil {
		return
	}
	var response reply
	var err error
	shutdown := false
	switch req.Action {
	case "start":
		err = d.start(req)
	case "status":
		d.mu.Lock()
		if d.active != nil {
			response = reply{Running: true, Name: d.active.cfg.Name, Target: d.active.cfg.Target}
		}
		d.mu.Unlock()
	case "stop":
		err = d.stop(req.Name, req.Target, false)
		shutdown = req.Name == ""
	default:
		err = fmt.Errorf("unknown factory command %q", req.Action)
	}
	if err != nil {
		response.Error = err.Error()
	}
	_ = json.NewEncoder(conn).Encode(response)
	if shutdown && err == nil {
		_ = d.listener.Close()
	}
}
func (d *daemon) start(req command) error {
	d.mu.Lock()
	if d.active != nil {
		name := d.active.cfg.Name
		d.mu.Unlock()
		return fmt.Errorf("refused: run %s is running", name)
	}
	cfg, err := resolveRun(req.Name, req.Line, req.Seed, req.Target, req.MaxAttempts)
	if err == nil {
		err = validateRun(cfg)
	}
	if err != nil {
		d.mu.Unlock()
		return err
	}
	ctx, cancel := context.WithCancel(context.Background())
	ready := make(chan error, 1)
	var once sync.Once
	ctx = context.WithValue(ctx, readyKey{}, func() { once.Do(func() { ready <- nil }) })
	run := &activeRun{cfg: cfg, cancel: cancel, done: make(chan struct{})}
	d.active = run
	d.mu.Unlock()
	go func() {
		err := executeRun(ctx, cfg)
		once.Do(func() { ready <- err })
		cancel()
		d.mu.Lock()
		d.active = nil
		close(run.done)
		d.mu.Unlock()
	}()
	return <-ready
}
func (d *daemon) stop(name, target string, shutdown bool) error {
	d.mu.Lock()
	run := d.active
	if run != nil && name != "" {
		if target == "" {
			d.mu.Unlock()
			return fmt.Errorf("a target is required (--target)")
		}
		abs, err := filepath.Abs(target)
		if err != nil {
			d.mu.Unlock()
			return err
		}
		if name != run.cfg.Name || abs != run.cfg.Target {
			d.mu.Unlock()
			return fmt.Errorf("run %s is not running in that target", name)
		}
	}
	if run != nil {
		run.cancel()
	}
	d.mu.Unlock()
	if run != nil {
		<-run.done
	}
	if shutdown {
		_ = d.listener.Close()
	}
	return nil
}
