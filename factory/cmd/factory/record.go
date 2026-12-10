package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

type usage struct {
	Input  int64 `json:"inputTokens"`
	Output int64 `json:"outputTokens"`
}
type event struct {
	Kind     string `json:"kind"`
	Machine  string `json:"machine,omitempty"`
	State    string `json:"state,omitempty"`
	Text     string `json:"text,omitempty"`
	Provider string `json:"provider,omitempty"`
	Usage    *usage `json:"usage,omitempty"`
	Error    string `json:"error,omitempty"`
}
type runLog struct {
	mu   sync.Mutex
	file *os.File
	dir  string
	call int
	err  error
}
type logKey struct{}

func openRunLog(dir string) (*runLog, error) {
	f, err := os.OpenFile(filepath.Join(dir, "record.jsonl"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return nil, err
	}
	return &runLog{file: f, dir: dir}, nil
}
func (r *runLog) add(e event) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.err == nil {
		r.err = json.NewEncoder(r.file).Encode(e)
	}
	return r.err
}
func logEvent(ctx context.Context, e event) error {
	if r, ok := ctx.Value(logKey{}).(*runLog); ok {
		return r.add(e)
	}
	return nil
}
func (r *runLog) transcript(name string) (*os.File, *os.File, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.call++
	dir := filepath.Join(r.dir, "transcripts")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, nil, err
	}
	path := filepath.Join(dir, fmt.Sprintf("%d-%d-%s", time.Now().UnixNano(), r.call, name))
	f, err := os.Create(path + ".jsonl")
	if err != nil {
		return nil, nil, err
	}
	stderr, err := os.Create(path + ".stderr")
	if err != nil {
		f.Close()
		return nil, nil, err
	}
	return f, stderr, nil
}

func watchRecord(ctx context.Context, dir string, out io.Writer) error {
	f, err := os.Open(filepath.Join(dir, "record.jsonl"))
	if err != nil {
		return err
	}
	defer f.Close()
	reader := bufio.NewReader(f)
	pending := ""
	terminal := false
	lastError := ""
	totals := map[string]usage{}
	providers := map[string]int64{}
	tick := time.NewTicker(20 * time.Millisecond)
	defer tick.Stop()
	for {
		line, err := reader.ReadString('\n')
		pending += line
		if strings.HasSuffix(pending, "\n") {
			var e event
			if err := json.Unmarshal([]byte(pending), &e); err != nil {
				return err
			}
			pending = ""
			switch e.Kind {
			case "line":
				_, err = fmt.Fprintf(out, "%s | %s\n", e.Machine, e.Text)
			case "machine":
				_, err = fmt.Fprintf(out, "%s | %s\n", e.Machine, e.State)
			case "run":
				terminal = e.State != "running"
				lastError = e.Error
				_, err = fmt.Fprintf(out, "run | %s\n", e.State)
			case "usage":
				if e.Usage == nil {
					_, err = fmt.Fprintf(out, "tokens %s unknown\n", e.Machine)
					break
				}
				u := totals[e.Machine]
				u.Input += e.Usage.Input
				u.Output += e.Usage.Output
				totals[e.Machine] = u
				providers[e.Provider] += e.Usage.Input + e.Usage.Output
				var keys []string
				for key := range providers {
					keys = append(keys, key)
				}
				sort.Strings(keys)
				var summary strings.Builder
				var total int64
				for _, key := range keys {
					fmt.Fprintf(&summary, "   %s %d", key, providers[key])
					total += providers[key]
				}
				_, err = fmt.Fprintf(out, "tokens %s %d in / %d out%s   run %d\n", e.Machine, u.Input, u.Output, summary.String(), total)
			}
			if err != nil && err != io.EOF {
				return err
			}
			continue
		}
		if err != nil && err != io.EOF {
			return err
		}
		if terminal {
			if lastError != "" {
				return fmt.Errorf("%s", lastError)
			}
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-tick.C:
		}
	}
}
