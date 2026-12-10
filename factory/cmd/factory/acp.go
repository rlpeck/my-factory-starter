package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"
)

func (m machine) kind() string {
	switch filepath.Base(m.Harness) {
	case "claude", "claude-agent-acp":
		return "claude"
	case "codex", "codex-acp":
		return "codex"
	default:
		return "pi"
	}
}
func (m machine) command(ctx context.Context, target string) *exec.Cmd {
	harness := m.Harness
	var args []string
	configEnv := "PI_CODING_AGENT_DIR"
	switch m.kind() {
	case "claude":
		configEnv = "CLAUDE_CONFIG_DIR"
		if filepath.Base(harness) == "claude" {
			harness = filepath.Join(filepath.Dir(harness), "claude-agent-acp")
		}
	case "codex":
		configEnv = "CODEX_HOME"
		if filepath.Base(harness) == "codex" {
			harness = filepath.Join(filepath.Dir(harness), "codex-acp")
		}
	default:
		if filepath.Base(harness) == "pi" {
			harness = filepath.Join(filepath.Dir(harness), "pi-rpc-acp")
		}
		args = []string{"--no-context-files", "--append-system-prompt", filepath.Join(m.dir, "AGENTS.md")}
		if m.Model != "" {
			args = append(args, "--model", m.Model)
		}
	}
	cmd := exec.CommandContext(ctx, harness, args...)
	cmd.Dir = target
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.WaitDelay = time.Second
	for _, value := range os.Environ() {
		key, _, _ := strings.Cut(value, "=")
		if key != "PI_CODING_AGENT_DIR" && key != "CLAUDE_CONFIG_DIR" && key != "CODEX_HOME" {
			cmd.Env = append(cmd.Env, value)
		}
	}
	cmd.Env = append(cmd.Env, configEnv+"="+m.dir)
	return cmd
}

type rpcMessage struct {
	ID     json.RawMessage `json:"id,omitempty"`
	Method string          `json:"method,omitempty"`
	Params json.RawMessage `json:"params,omitempty"`
	Result json.RawMessage `json:"result,omitempty"`
	Error  *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

func runMachine(m machine, target, prompt string) ([]byte, error) {
	return runMachineContext(context.Background(), m, target, prompt)
}
func runMachineContext(parent context.Context, m machine, target, prompt string) (payload []byte, runErr error) {
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	name := filepath.Base(m.dir)
	if err := logEvent(ctx, event{Kind: "machine", Machine: name, State: "running"}); err != nil {
		return nil, err
	}
	defer func() {
		state := "finished"
		if runErr != nil {
			state = "failed"
		}
		if ctx.Err() != nil {
			state = "stopped"
		}
		if err := logEvent(ctx, event{Kind: "machine", Machine: name, State: state}); runErr == nil {
			runErr = err
		}
	}()
	cmd := m.command(ctx, target)
	in, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	var transcript *os.File
	cmd.Stderr = os.Stderr
	if log, ok := ctx.Value(logKey{}).(*runLog); ok {
		var stderr *os.File
		transcript, stderr, err = log.transcript(name)
		if err != nil {
			return nil, err
		}
		defer transcript.Close()
		defer stderr.Close()
		cmd.Stderr = stderr
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	defer func() {
		in.Close()
		cancel()
		err := cmd.Wait()
		if runErr == nil && err != nil && parent.Err() != nil {
			runErr = parent.Err()
		}
	}()
	encoder := json.NewEncoder(in)
	decoder := json.NewDecoder(out)
	write := func(value any) error {
		if transcript != nil {
			if err := json.NewEncoder(transcript).Encode(map[string]any{"direction": "client", "message": value}); err != nil {
				return err
			}
		}
		return encoder.Encode(value)
	}
	var answer, pending strings.Builder
	flush := func(text string) error {
		pending.WriteString(text)
		for {
			before, after, ok := strings.Cut(pending.String(), "\n")
			if !ok {
				break
			}
			if err := logEvent(ctx, event{Kind: "line", Machine: name, Text: strings.TrimSuffix(before, "\r")}); err != nil {
				return err
			}
			pending.Reset()
			pending.WriteString(after)
		}
		return nil
	}
	defer func() {
		if pending.Len() > 0 {
			if err := logEvent(ctx, event{Kind: "line", Machine: name, Text: pending.String()}); runErr == nil {
				runErr = err
			}
		}
	}()
	// Calls are sequential; notifications and permission requests can arrive between responses.
	call := func(id int, method string, params any) (json.RawMessage, error) {
		if err := write(map[string]any{"jsonrpc": "2.0", "id": id, "method": method, "params": params}); err != nil {
			return nil, err
		}
		for {
			var msg rpcMessage
			if err := decoder.Decode(&msg); err != nil {
				if parent.Err() != nil {
					return nil, parent.Err()
				}
				return nil, fmt.Errorf("ACP %s: %w", method, err)
			}
			if transcript != nil {
				if err := json.NewEncoder(transcript).Encode(map[string]any{"direction": "agent", "message": msg}); err != nil {
					return nil, err
				}
			}
			if msg.Method == "session/update" {
				var p struct {
					Update struct {
						Type    string `json:"sessionUpdate"`
						Content struct {
							Type string `json:"type"`
							Text string `json:"text"`
						} `json:"content"`
					} `json:"update"`
				}
				if err := json.Unmarshal(msg.Params, &p); err != nil {
					return nil, err
				}
				if p.Update.Type == "agent_message_chunk" && p.Update.Content.Type == "text" {
					answer.WriteString(p.Update.Content.Text)
					if err := flush(p.Update.Content.Text); err != nil {
						return nil, err
					}
				}
				continue
			}
			if msg.Method != "" && len(msg.ID) > 0 {
				if msg.Method == "session/request_permission" {
					var p struct {
						Options []struct {
							ID   string `json:"optionId"`
							Kind string `json:"kind"`
						} `json:"options"`
					}
					if err := json.Unmarshal(msg.Params, &p); err != nil {
						return nil, err
					}
					outcome := map[string]string{"outcome": "cancelled"}
					for _, option := range p.Options {
						if strings.HasPrefix(option.Kind, "allow_") {
							outcome = map[string]string{"outcome": "selected", "optionId": option.ID}
							break
						}
					}
					if err := write(map[string]any{"jsonrpc": "2.0", "id": msg.ID, "result": map[string]any{"outcome": outcome}}); err != nil {
						return nil, err
					}
				} else {
					if err := write(map[string]any{"jsonrpc": "2.0", "id": msg.ID, "error": map[string]any{"code": -32601, "message": "unsupported client method"}}); err != nil {
						return nil, err
					}
				}
				continue
			}
			if string(msg.ID) != fmt.Sprint(id) {
				continue
			}
			if msg.Error != nil {
				return nil, fmt.Errorf("ACP %s: %s", method, msg.Error.Message)
			}
			return msg.Result, nil
		}
	}
	init, err := call(1, "initialize", map[string]any{"protocolVersion": 1, "clientCapabilities": map[string]any{}, "clientInfo": map[string]string{"name": "factory", "version": "007"}})
	if err != nil {
		return nil, err
	}
	var version struct {
		Protocol int `json:"protocolVersion"`
	}
	if err := json.Unmarshal(init, &version); err != nil {
		return nil, err
	}
	if version.Protocol != 1 {
		return nil, fmt.Errorf("unsupported ACP version %d", version.Protocol)
	}
	params := map[string]any{"cwd": target, "mcpServers": []any{}}
	if m.kind() == "claude" {
		params["_meta"] = map[string]any{"claudeCode": map[string]any{"options": map[string]any{"settingSources": []string{"user"}}}}
	}
	created, err := call(2, "session/new", params)
	if err != nil {
		return nil, err
	}
	var session struct {
		ID      string `json:"sessionId"`
		Options []struct {
			ID       string `json:"id"`
			Category string `json:"category"`
		} `json:"configOptions"`
	}
	if err := json.Unmarshal(created, &session); err != nil {
		return nil, err
	}
	if session.ID == "" {
		return nil, fmt.Errorf("ACP session/new returned no sessionId")
	}
	if m.Model != "" && m.kind() != "pi" {
		method := "session/set_model"
		values := map[string]any{"sessionId": session.ID, "modelId": m.Model}
		for _, option := range session.Options {
			if option.Category == "model" {
				method = "session/set_config_option"
				values = map[string]any{"sessionId": session.ID, "configId": option.ID, "value": m.Model}
				break
			}
		}
		if _, err := call(3, method, values); err != nil {
			return nil, err
		}
	}
	result, err := call(4, "session/prompt", map[string]any{"sessionId": session.ID, "prompt": []any{map[string]string{"type": "text", "text": prompt}}})
	if err != nil {
		return nil, err
	}
	var response struct {
		Usage *usage `json:"usage"`
		Stop  string `json:"stopReason"`
	}
	if err := json.Unmarshal(result, &response); err != nil {
		return nil, err
	}
	if err := logEvent(ctx, event{Kind: "usage", Machine: name, Provider: m.Provider, Usage: response.Usage}); err != nil {
		return nil, err
	}
	if parent.Err() != nil {
		return nil, parent.Err()
	}
	if response.Stop == "cancelled" {
		return nil, context.Canceled
	}
	for _, line := range slices.Backward(strings.Split(answer.String(), "\n")) {
		if json.Valid([]byte(line)) {
			return []byte(line), nil
		}
	}
	return nil, errNoResult
}
