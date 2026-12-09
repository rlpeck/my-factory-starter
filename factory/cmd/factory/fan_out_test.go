package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

type workerStarted struct {
	Name, Prompt string
	PID          int
}

// A subprocess helper whose state is controlled by the test over a socket.
func TestFanWorkerProcess(t *testing.T) {
	if os.Getenv("FACTORY_FAN_HELPER") == "" {
		return
	}
	name := filepath.Base(os.Getenv("PI_CODING_AGENT_DIR"))
	prompt := os.Args[len(os.Args)-1]
	if os.Getenv("FACTORY_FAN_CHILD") != "" {
		name, prompt = "descendant", ""
	} else if name == "holding" {
		child := exec.Command(os.Args[0], "-test.run=^TestFanWorkerProcess$")
		child.Env = append(os.Environ(), "FACTORY_FAN_CHILD=1")
		if err := child.Start(); err != nil {
			os.Exit(2)
		}
	}
	peer, err := net.Dial("unix", os.Getenv("FACTORY_FAN_SOCKET"))
	if err != nil {
		os.Exit(2)
	}
	defer peer.Close()
	if err := json.NewEncoder(peer).Encode(workerStarted{name, prompt, os.Getpid()}); err != nil {
		os.Exit(2)
	}
	var command [1]byte
	if _, err := peer.Read(command[:]); err != nil {
		os.Exit(2)
	}
	if name == "failing" {
		if os.Getenv("FACTORY_FAN_FAILURE") == "prose" {
			fmt.Println("No JSON result.")
			os.Exit(0)
		}
		os.Exit(3)
	}
	fmt.Println(`{"released":true}`)
	os.Exit(0)
}

func TestFanFailureCancelsProcessesAndDescendants(t *testing.T) {
	for _, failure := range []string{"crash", "prose"} {
		t.Run(failure, func(t *testing.T) {
			root := t.TempDir()
			path := filepath.Join(root, "control.sock")
			listener, err := net.ListenUnix("unix", &net.UnixAddr{Name: path, Net: "unix"})
			if err != nil {
				t.Fatal(err)
			}
			defer listener.Close()
			_ = listener.SetDeadline(time.Now().Add(5 * time.Second))
			t.Setenv("FACTORY_FAN_HELPER", "1")
			t.Setenv("FACTORY_FAN_SOCKET", path)
			t.Setenv("FACTORY_FAN_FAILURE", failure)
			harness := filepath.Join(root, "worker")
			quoted := "'" + strings.ReplaceAll(os.Args[0], "'", "'\"'\"'") + "'"
			if err := os.WriteFile(harness, []byte("#!/bin/sh\nexec "+quoted+" -test.run=^TestFanWorkerProcess$ -- \"$@\"\n"), 0o755); err != nil {
				t.Fatal(err)
			}
			machines := map[string]machine{
				"holding": {Harness: harness, dir: filepath.Join(root, "holding")},
				"failing": {Harness: harness, dir: filepath.Join(root, "failing")},
			}
			prompts := map[string]string{"holding": "holding input", "failing": "failing input"}
			finished := make(chan error, 1)
			go func() {
				_, err := runBranches(machines, []string{"holding", "failing"}, root, prompts)
				finished <- err
			}()
			peers := map[string]net.Conn{}
			pids := map[string]int{}
			defer func() {
				for _, peer := range peers {
					_ = peer.Close()
				}
				for _, pid := range pids {
					_ = syscall.Kill(pid, syscall.SIGKILL)
				}
			}()
			// The failure is released only once its peer and the peer's child are blocked.
			for range 3 {
				peer, err := listener.Accept()
				if err != nil {
					t.Fatal(err)
				}
				_ = peer.SetReadDeadline(time.Now().Add(5 * time.Second))
				var started workerStarted
				if err := json.NewDecoder(peer).Decode(&started); err != nil {
					_ = peer.Close()
					t.Fatal(err)
				}
				peers[started.Name], pids[started.Name] = peer, started.PID
				if started.Name != "descendant" && started.Prompt != prompts[started.Name] {
					t.Fatalf("wrong branch prompt: %+v", started)
				}
			}
			if _, err := peers["failing"].Write([]byte("f")); err != nil {
				t.Fatal(err)
			}
			select {
			case err := <-finished:
				if err == nil || !strings.Contains(err.Error(), "failing") {
					t.Fatalf("missing failed branch: %v", err)
				}
			case <-time.After(5 * time.Second):
				t.Fatal("fan-out did not cancel blocked processes")
			}
			for _, name := range []string{"holding", "descendant"} {
				// EOF acknowledges that the held process has closed its socket.
				// Checking /proc immediately after SIGKILL races with process exit.
				_ = peers[name].SetReadDeadline(time.Now().Add(5 * time.Second))
				var data [1]byte
				if _, err := peers[name].Read(data[:]); err != io.EOF {
					t.Fatalf("%s did not stop: %v", name, err)
				}
			}

		})
	}
}
