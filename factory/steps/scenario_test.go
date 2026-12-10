package steps

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

type scenario struct {
	onlyStart                                 bool
	lastEnv                                   []string
	holdRoles, says                           []string
	pieces                                    bool
	control                                   *testControl
	watcher                                   *liveWatch
	watched                                   string
	reviewerReports                           []string
	reviewerFault                             string
	fanBarrier                                bool
	workRecipients                            []string
	reviewerMode, synthMode                   string
	taskPrefix, lastPromptRole                string
	lineName, runName                         string
	runs                                      map[string]*fixtureRun
	onlyIdentity                              bool
	t                                         *testing.T
	root, target, targetArg, seed, harness    string
	output                                    []byte
	runErr                                    error
	finished                                  bool
	beforeRootHead, beforeTargetHead          string
	sentinel, prosePlan, badResult, realAgent bool
	chatter, protected                        string
	snapshots                                 map[string]string
	doerEnabled, doerUnavailable              bool
	validatorMode, lens                       string
	maxAttempts                               int
	apiKey                                    string
}

type planTask struct {
	name string
	done bool
}

func (s *scenario) git(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("git %v: %w\n%s", args, err, output)
	}
	return string(output), nil
}

func (s *scenario) copyFactory() error {
	s.root = s.t.TempDir()
	s.t.Cleanup(func() {
		s.stopDaemon()
		if s.watcher != nil {
			s.watcher.close()
		}
		if s.control != nil {
			s.control.close()
		}
	})
	// Copy source only: never clone real machine logins, caches, or sessions.
	for _, dir := range []string{"cmd", "steps", "spec"} {
		if err := os.CopyFS(filepath.Join(s.root, "factory", dir), os.DirFS(filepath.Join("..", dir))); err != nil {
			return err
		}
	}
	for _, name := range []string{"factory", "go.mod", "go.sum", ".gitignore"} {
		data, err := os.ReadFile(filepath.Join("..", name))
		if err != nil {
			return err
		}
		mode := os.FileMode(0o644)
		if name == "factory" {
			mode = 0o755
		}
		if err := os.WriteFile(filepath.Join(s.root, "factory", name), data, mode); err != nil {
			return err
		}
	}
	for _, args := range [][]string{
		{"init", "--quiet"}, {"config", "user.name", "Factory tests"},
		{"config", "user.email", "factory@example.test"}, {"add", "--", "factory"},
		{"commit", "--quiet", "-m", "Test baseline"},
	} {
		if _, err := s.git(s.root, args...); err != nil {
			return err
		}
	}
	return nil
}

func (s *scenario) writeSeed(text string) error {
	return os.WriteFile(filepath.Join(s.root, s.seed), []byte(text), 0o644)
}

func (s *scenario) runFolder() string {
	return filepath.Join(s.target, ".assembly-lines", s.selectedLine(), "runs", s.runName)
}
func (s *scenario) planPath() string { return filepath.Join(s.runFolder(), "plan.md") }
func (s *scenario) selectedLine() string {
	if s.lineName == "" {
		return "careful"
	}
	return s.lineName
}

func (s *scenario) installAgent() error {
	dir := filepath.Join(s.root, "bin")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	s.harness = filepath.Join(dir, "test-agent")
	for _, name := range []string{"agent.sh", "common.sh", "planner.sh", "doer.sh", "validator.sh", "fan-agent.py", "acp-agent.py"} {
		script, err := os.ReadFile(filepath.Join("testdata", name))
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dir, name), script, 0o755); err != nil {
			return err
		}
	}
	script, err := os.ReadFile(filepath.Join(dir, "acp-agent.py"))
	if err != nil {
		return err
	}
	for _, executable := range []string{s.harness, filepath.Join(dir, "pi-rpc-acp")} {
		if err := os.WriteFile(executable, script, 0o755); err != nil {
			return err
		}
	}

	data, err := os.ReadFile(filepath.Join(dir, "acp-agent.py"))
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "fan-agent"), data, 0o755)
}

func (s *scenario) preparePlan(done int) error {
	if err := os.MkdirAll(filepath.Dir(s.planPath()), 0o755); err != nil {
		return err
	}
	var plan strings.Builder
	for i, task := range []string{"alpha", "beta", "gamma"} {
		task = s.taskPrefix + task
		mark := " "
		if i < done {
			mark = "x"
			if err := os.WriteFile(filepath.Join(s.target, task+".txt"), []byte("Implemented "+task+"\n"), 0o644); err != nil {
				return err
			}
		} else {
			if err := os.Remove(filepath.Join(s.target, task+".txt")); err != nil && !os.IsNotExist(err) {
				return err
			}
		}
		fmt.Fprintf(&plan, "- [%s] %s\n", mark, task)
	}
	if err := os.WriteFile(s.planPath(), []byte(plan.String()), 0o644); err != nil {
		return err
	}
	relative, err := filepath.Rel(s.root, s.target)
	if err != nil {
		return err
	}
	if _, err := s.git(s.root, "add", "--", relative); err != nil {
		return err
	}
	_, err = s.git(s.root, "commit", "--quiet", "--only", "-m", "Fixture plan", "--", relative)
	return err
}

func (s *scenario) run(checkLine, absolute bool) error {
	var err error
	s.beforeRootHead, err = s.git(s.root, "rev-parse", "HEAD")
	if err != nil {
		return err
	}
	// A missing target can still be inside a repository. Standalone targets
	// have no starting HEAD; their first generated commit is counted too.
	dir := s.target
	for {
		if _, err := os.Stat(dir); err == nil {
			break
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	s.beforeTargetHead, _ = s.git(dir, "rev-parse", "HEAD")

	args := []string{}
	if !s.onlyIdentity {
		args = append(args, "--line", s.selectedLine())
	}
	if !checkLine {
		args = append(args, "--run", s.runName)
	}
	if s.seed != "" && !s.onlyIdentity {
		args = append(args, "--seed", s.seed)
	}
	if s.targetArg != "" {
		target := s.targetArg
		if absolute {
			target = s.target
		}
		args = append(args, "--target", target)
	}
	if s.maxAttempts > 0 {
		args = append(args, "--max-attempts", fmt.Sprint(s.maxAttempts))
	}
	if checkLine {
		args = append(args, "--check-line")
	}
	if s.protected != "" {
		// All Given steps, including machine setup, precede the run being checked.
		s.protected, err = s.protectedState()
		if err != nil {
			return err
		}
	}
	timeout := 15 * time.Second
	if s.realAgent {
		timeout = 10 * time.Minute
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, filepath.Join(s.root, "factory", "factory"), args...)
	cmd.Dir = s.root
	cmd.Env = append(os.Environ(), "FACTORY_RUNTIME_DIR="+filepath.Join(s.root, "daemon"),
		"GIT_AUTHOR_NAME=Factory tests", "GIT_AUTHOR_EMAIL=factory@example.test",
		"GIT_COMMITTER_NAME=Factory tests", "GIT_COMMITTER_EMAIL=factory@example.test")
	if !s.realAgent {
		cmd.Env = append(cmd.Env, "PATH="+filepath.Join(s.root, "bin")+string(os.PathListSeparator)+os.Getenv("PATH"),
			"ANTHROPIC_API_KEY="+s.apiKey,
			fmt.Sprintf("FACTORY_TEST_SENTINEL=%t", s.sentinel), fmt.Sprintf("FACTORY_TEST_PROSE_PLAN=%t", s.prosePlan),
			fmt.Sprintf("FACTORY_TEST_BAD_RESULT=%t", s.badResult), "FACTORY_TEST_CHATTER="+s.chatter,
			fmt.Sprintf("FACTORY_TEST_DOER_ENABLED=%t", s.doerEnabled),
			fmt.Sprintf("FACTORY_TEST_DOER_UNAVAILABLE=%t", s.doerUnavailable),
			"FACTORY_TEST_VALIDATOR_MODE="+s.validatorMode,
			"FACTORY_TEST_REVIEWER_MODE="+s.reviewerMode, "FACTORY_TEST_SYNTH_MODE="+s.synthMode,
			"FACTORY_TEST_REVIEWER_FAULT="+s.reviewerFault)
		reports, err := json.Marshal(s.reviewerReports)
		if err != nil {
			return err
		}
		cmd.Env = append(cmd.Env, "FACTORY_TEST_REPORTS="+string(reports))
		if s.fanBarrier {
			path, closeGate, err := s.reviewerGate()
			if err != nil {
				return err
			}
			defer closeGate()
			cmd.Env = append(cmd.Env, "FACTORY_TEST_REVIEWER_GATE="+path)
		}
	}
	hold, _ := json.Marshal(s.holdRoles)
	says, _ := json.Marshal(s.says)
	cmd.Env = append(cmd.Env, "FACTORY_TEST_HOLD="+string(hold), "FACTORY_TEST_SAYS="+string(says), fmt.Sprintf("FACTORY_TEST_PIECES=%t", s.pieces))
	if len(s.holdRoles) > 0 {
		if s.control == nil {
			s.control, err = newTestControl(s.root)
			if err != nil {
				return err
			}
		}
		cmd.Env = append(cmd.Env, "FACTORY_TEST_CONTROL="+s.control.path)
	}
	s.lastEnv = cmd.Env
	// Kill the entire test process group if a broken --all loop never exits.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.WaitDelay = time.Second
	s.output, s.runErr = cmd.CombinedOutput()
	if s.runErr == nil && !checkLine && !s.onlyStart {
		watch := exec.CommandContext(ctx, filepath.Join(s.root, "factory", "factory"), "watch", s.runName, "--target", s.target)
		watch.Dir = s.root
		watch.Env = cmd.Env
		output, err := watch.CombinedOutput()
		s.output = append(s.output, output...)
		s.runErr = err
	}
	s.finished = ctx.Err() == nil
	return nil
}

func (s *scenario) success() error {
	if !s.finished {
		return fmt.Errorf("factory timed out: %s", s.output)
	}
	if s.runErr != nil {
		return fmt.Errorf("factory failed: %w\n%s", s.runErr, s.output)
	}
	return nil
}

func absent(path string) error {
	_, err := os.Stat(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	return fmt.Errorf("expected %s to be absent", path)
}

func (s *scenario) agentExecutable() string {
	if s.harness != "" {
		return s.harness
	}
	return filepath.Join(s.root, "bin", "pi")
}

func (s *scenario) wasCalled(executable string) error {
	if err := s.success(); err != nil {
		return err
	}
	data, err := os.ReadFile(executable + ".calls")
	if err != nil {
		return fmt.Errorf("agent was not called: %w", err)
	}
	if strings.TrimSpace(string(data)) == "" {
		return fmt.Errorf("agent call record is empty")
	}
	return nil
}

func (s *scenario) agentPrompt() (string, error) {
	return s.machinePrompt("doer")
}

func (s *scenario) reportsMissing(what string) error {
	if s.runErr == nil || !strings.Contains(strings.ToLower(string(s.output)), what) {
		return fmt.Errorf("expected a missing-%s error; got %v: %s", what, s.runErr, s.output)
	}
	return nil
}

func (s *scenario) planExists() error {
	if err := s.success(); err != nil {
		return err
	}
	data, err := os.ReadFile(s.planPath())
	if err != nil {
		return err
	}
	if strings.TrimSpace(string(data)) == "" {
		return fmt.Errorf("plan is empty")
	}
	return nil
}

func (s *scenario) readTasks() ([]planTask, error) {
	if err := s.planExists(); err != nil {
		return nil, err
	}
	return s.planTasks()
}

func (s *scenario) planTasks() ([]planTask, error) {
	data, err := os.ReadFile(s.planPath())
	if err != nil {
		return nil, err
	}
	var tasks []planTask
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, "- [ ] ") || strings.HasPrefix(line, "- [x] ") {
			tasks = append(tasks, planTask{name: line[6:], done: line[3] == 'x'})
		}
	}
	if len(tasks) == 0 {
		return nil, fmt.Errorf("no test tasks found in plan: %s", data)
	}
	return tasks, nil
}

func (s *scenario) checkTask(index int, done bool) error {
	tasks, err := s.readTasks()
	if err != nil {
		return err
	}
	if len(tasks) <= index || tasks[index].done != done {
		return fmt.Errorf("expected task %d done=%t; got %+v", index+1, done, tasks)
	}
	return nil
}

func (s *scenario) checkAllTasks(done bool) error {
	var tasks []planTask
	var err error
	if !done && s.validatorMode == "never" {
		// A failed, exhausted pass must still leave all parent tasks open.
		// Require the attempts so a failure before doing any work cannot pass.
		if err := s.checkMachineCalls("doer", s.maxAttempts); err != nil {
			return err
		}
		tasks, err = s.planTasks()
	} else {
		tasks, err = s.readTasks()
	}
	if err != nil {
		return err
	}
	for _, task := range tasks {
		if task.done != done {
			return fmt.Errorf("expected %s done=%t", task.name, done)
		}
	}
	return nil
}

func (s *scenario) repoPath(name string) string {
	prefix, err := s.git(s.target, "rev-parse", "--show-prefix")
	if err != nil {
		return name
	}
	return strings.TrimSpace(prefix) + filepath.ToSlash(name)
}

func (s *scenario) workCommits() ([]string, error) {
	repo, err := s.git(s.target, "rev-parse", "--show-toplevel")
	if err != nil {
		return nil, err
	}
	repo = strings.TrimSpace(repo)
	relative, err := filepath.Rel(repo, s.target)
	if err != nil {
		return nil, err
	}
	revision := "HEAD"
	if strings.TrimSpace(s.beforeTargetHead) != "" {
		revision = strings.TrimSpace(s.beforeTargetHead) + "..HEAD"
	}
	history, err := s.git(repo, "rev-list", "--reverse", revision, "--", relative)
	if err != nil {
		return nil, err
	}
	var work []string
	for _, commit := range strings.Fields(history) {
		files, err := s.productFiles(commit)
		if err != nil {
			return nil, err
		}
		if len(files) > 0 {
			work = append(work, commit)
		}
	}
	return work, nil
}

func (s *scenario) productFiles(commit string) ([]string, error) {
	repo, err := s.git(s.target, "rev-parse", "--show-toplevel")
	if err != nil {
		return nil, err
	}
	relative, err := filepath.Rel(strings.TrimSpace(repo), s.target)
	if err != nil {
		return nil, err
	}
	output, err := s.git(strings.TrimSpace(repo), "-c", "core.quotePath=false", "diff-tree", "--root", "--no-commit-id", "--name-only", "-r", "-z", commit, "--", relative)
	if err != nil {
		return nil, err
	}
	prefix := filepath.ToSlash(relative) + "/"
	if relative == "." {
		prefix = ""
	}
	var product []string
	for _, name := range strings.Split(output, "\x00") {
		name = strings.TrimPrefix(name, prefix)
		if name != "" && !strings.HasPrefix(name, ".assembly-lines/") {
			product = append(product, name)
		}
	}
	return product, nil
}

func (s *scenario) checkWorkCount(want int) error {
	if !s.finished {
		return fmt.Errorf("factory timed out: %s", s.output)
	}
	if want > 0 {
		if err := s.success(); err != nil {
			return err
		}
	}
	work, err := s.workCommits()
	if err != nil {
		return err
	}
	if len(work) != want {
		return fmt.Errorf("expected %d new work commits, got %d", want, len(work))
	}
	return nil
}

func (s *scenario) lastWorkFiles() ([]string, error) {
	if err := s.success(); err != nil {
		return nil, err
	}
	work, err := s.workCommits()
	if err != nil {
		return nil, err
	}
	if len(work) == 0 {
		return nil, fmt.Errorf("no new work commit")
	}
	return s.productFiles(work[len(work)-1])
}

func (s *scenario) lastWorkContains(name string) error {
	files, err := s.lastWorkFiles()
	if err != nil {
		return err
	}
	for _, file := range files {
		if file == name {
			return nil
		}
	}
	return fmt.Errorf("last work commit does not contain %s: %v", name, files)
}

func (s *scenario) checkCommittedPlan() error {
	if err := s.success(); err != nil {
		return err
	}
	disk, err := os.ReadFile(s.planPath())
	if err != nil {
		return err
	}
	committed, err := s.git(s.target, "show", "HEAD:"+s.repoPath(filepath.ToSlash(mustRelative(s.target, s.planPath()))))
	if err != nil {
		return err
	}
	if committed != string(disk) {
		return fmt.Errorf("committed plan differs from disk")
	}
	return nil
}

func (s *scenario) checkCleanTarget() error {
	if err := s.success(); err != nil {
		return err
	}
	status, err := s.git(s.target, "status", "--porcelain", "--untracked-files=all", "--", ".")
	if err != nil {
		return err
	}
	if status != "" {
		return fmt.Errorf("target has uncommitted changes:\n%s", status)
	}
	return nil
}

var protectedPaths = []string{"factory", "unrelated-staged.txt", "unrelated-unstaged.txt"}

func (s *scenario) prepareUnrelatedChanges() error {
	for _, name := range []string{"factory/staged.txt", "factory/unstaged.txt", "unrelated-staged.txt", "unrelated-unstaged.txt"} {
		if err := os.WriteFile(filepath.Join(s.root, name), []byte("original\n"), 0o644); err != nil {
			return err
		}
	}
	if _, err := s.git(s.root, "add", "--", "factory", "unrelated-staged.txt", "unrelated-unstaged.txt"); err != nil {
		return err
	}
	if _, err := s.git(s.root, "commit", "--quiet", "-m", "Unrelated fixture files"); err != nil {
		return err
	}
	for _, name := range []string{"factory/staged.txt", "factory/unstaged.txt", "unrelated-staged.txt", "unrelated-unstaged.txt"} {
		if err := os.WriteFile(filepath.Join(s.root, name), []byte("edited\n"), 0o644); err != nil {
			return err
		}
	}
	if _, err := s.git(s.root, "add", "--", "factory/staged.txt", "unrelated-staged.txt"); err != nil {
		return err
	}
	var err error
	s.protected, err = s.protectedState()
	return err
}

func treeState(dir string) (string, error) {
	files := map[string]string{}
	err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if entry.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		relative, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		files[relative] = fmt.Sprintf("%o:%s", info.Mode().Perm(), data)
		return nil
	})
	if err != nil {
		return "", err
	}
	data, err := json.Marshal(files)
	return string(data), err
}

func (s *scenario) protectedState() (string, error) {
	files, err := treeState(filepath.Join(s.root, "factory"))
	if err != nil {
		return "", err
	}
	parts := []string{files}
	for _, name := range protectedPaths[1:] {
		data, err := os.ReadFile(filepath.Join(s.root, name))
		if err != nil {
			return "", err
		}
		parts = append(parts, string(data))
	}
	for _, args := range [][]string{
		{"diff", "--binary", "--"}, {"diff", "--cached", "--binary", "--"},
		{"log", "--format=%H", "--"},
	} {
		output, err := s.git(s.root, append(args, protectedPaths...)...)
		if err != nil {
			return "", err
		}
		parts = append(parts, output)
	}
	data, err := json.Marshal(parts)
	return string(data), err
}

func (s *scenario) snapshot(target string) (string, error) {
	files, err := treeState(target)
	if err != nil {
		return "", err
	}
	history, err := s.git(target, "log", "--format=%H", "--", ".")
	if err != nil {
		return "", err
	}
	index, err := s.git(target, "diff", "--cached", "--binary", "--", ".")
	if err != nil {
		return "", err
	}
	data, err := json.Marshal([]string{files, history, index})
	return string(data), err
}

// Real-agent scenarios require semantic checks of arbitrary generated code.
// Ask pi to verify the stated behavior and supply evidence, without editing it.
func (s *scenario) review(statement string) error {
	if err := s.success(); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	prompt := fmt.Sprintf("Verify this acceptance criterion in the current target: %s\nSeed: %s\nRead the source and gather evidence. Do not edit files. Finish with one line of JSON: {\"pass\":true or false,\"evidence\":\"specific observations\"}.", statement, filepath.Join(s.root, s.seed))
	cmd := exec.CommandContext(ctx, "pi", "--print", "--no-session", "--tools", "read,bash", prompt)
	cmd.Dir = s.target
	cmd.WaitDelay = time.Second
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("real-agent verification failed: %w\n%s", err, output)
	}
	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		var verdict struct {
			Pass     *bool  `json:"pass"`
			Evidence string `json:"evidence"`
		}
		if json.Unmarshal([]byte(lines[i]), &verdict) != nil || verdict.Pass == nil {
			continue
		}
		if !*verdict.Pass || verdict.Evidence == "" {
			return fmt.Errorf("acceptance check failed: %s", verdict.Evidence)
		}
		return nil
	}
	return fmt.Errorf("real-agent verifier returned no verdict: %s", output)
}
