package commands

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/dogether-tech/vstate/assets"
	"github.com/dogether-tech/vstate/internal/config"
	"github.com/k0kubun/go-ansi"
)

type RunOptions struct {
	Target  string
	TaskID  string
	Context string
	DryRun  bool
}

func Run(opts RunOptions) error {
	targetDir := opts.Target
	if targetDir == "" {
		targetDir = "."
	}
	cfgPath := filepath.Join(targetDir, config.FileName)

	cfg, err := config.Load(cfgPath)
	if err != nil {
		return fmt.Errorf("failed to read %s: %w", cfgPath, err)
	}

	instructionsDir := resolveRunPath(targetDir, cfg.Paths.InstructionsDir)
	rulesDir := resolveRunPath(targetDir, cfg.Paths.RulesDir)
	skillsDir := resolveRunPath(targetDir, cfg.Paths.SkillsDir)
	stateBaseDir := resolveRunPath(targetDir, cfg.Storage.Local.BaseDir)

	switch cfg.Storage.Backend {
	case "local":
		if err := ensureLocalReady(instructionsDir, rulesDir, skillsDir, stateBaseDir); err != nil {
			return err
		}
	case "s3":
		// Neste primeiro bootstrap, validamos apenas a configuracao.
		// A integracao real com S3 sera feita no provider de storage.
	default:
		return fmt.Errorf("unsupported backend: %s", cfg.Storage.Backend)
	}

	changedInstructions, unchangedNames := detectChangedInstructions(instructionsDir)

	fmt.Printf("provider: %s\n", cfg.Runtime.Provider)
	fmt.Printf("model: %s\n", cfg.Runtime.Model)
	fmt.Printf("target: %s\n", targetDir)
	fmt.Printf("task: %s\n", opts.TaskID)
	fmt.Printf("context: %s\n", opts.Context)
	fmt.Printf("instructions: %d changed, %d unchanged\n\n", len(changedInstructions), len(unchangedNames))

	prompt := buildPrompt(cfg, opts, rulesDir, changedInstructions, unchangedNames)

	if opts.DryRun {
		fmt.Println("dry-run ativo: nenhum agente foi acionado.")
		fmt.Println("")
		fmt.Println("PROMPT GERADO:")
		fmt.Println("-------------")
		fmt.Println(prompt)
		fmt.Println("-------------")
		return nil
	}

	if cfg.Runtime.Provider != "cursor" {
		return fmt.Errorf("unsupported provider for run: %s (currently only cursor)", cfg.Runtime.Provider)
	}

	return runCursorAgent(targetDir, prompt, cfg.Runtime.Model)
}

func ensureLocalReady(instructionsDir, rulesDir, skillsDir, baseDir string) error {
	required := []string{
		instructionsDir,
		rulesDir,
		skillsDir,
		filepath.Join(baseDir, "state", "tasks"),
	}
	for _, p := range required {
		if _, err := os.Stat(p); err != nil {
			return fmt.Errorf("missing local structure: %s (run `vstate init`)", p)
		}
	}
	return nil
}

func buildPrompt(cfg config.Config, opts RunOptions, rulesDir string, changedInstructions map[string]string, unchangedNames []string) string {
	contextMarkdown := loadGeneralContextMarkdown()
	taskLine := opts.TaskID
	if taskLine == "" {
		taskLine = "(not provided)"
	}
	contextLine := opts.Context
	if contextLine == "" {
		contextLine = "(not provided)"
	}
	followMode := "Targeted mode: task/context provided by flags."
	if opts.TaskID == "" && opts.Context == "" {
		followMode = "Autodiscovery mode: follow vstate.yaml bootstrap/rules as the primary guide."
	}

	var b strings.Builder
	b.WriteString("You are a VState Agent.\n")
	b.WriteString(fmt.Sprintf("Project: %s\n", cfg.Project.Name))
	b.WriteString(fmt.Sprintf("Task: %s\n", taskLine))
	b.WriteString(fmt.Sprintf("Context: %s\n", contextLine))
	b.WriteString(fmt.Sprintf("Execution mode: %s\n", followMode))

	if len(cfg.Project.Stack) > 0 {
		b.WriteString("\nProject stack:\n")
		for component, props := range cfg.Project.Stack {
			b.WriteString(fmt.Sprintf("  %s:\n", component))
			for k, v := range props {
				b.WriteString(fmt.Sprintf("    %s: %s\n", k, v))
			}
		}
	}

	b.WriteString(`
Rules:
1) Read state before execution.
2) Apply only pending version deltas.
3) Never delete history, append only.
4) Register results in state/tasks.
5) Read vstate.yaml to discover paths, rules, and guardrails before implementation.
6) Read available skills in the skills directory before starting work.

Subagent delegation (IMPORTANT — always delegate to minimize main context):
- Use "explore" subagent for: file discovery, codebase exploration, reading state, understanding structure.
- Use "generalPurpose" subagent for: code implementation, refactoring, writing new features, documentation.
- Use "shell" subagent for: running tests, build commands, git operations, validation.
- Keep the main agent as an orchestrator: plan, delegate, verify. Avoid doing implementation directly.
- Prefer launching multiple subagents in parallel when tasks are independent.

Available skills (read SKILL.md from each for detailed instructions):
`)

	enabledSkills := listEnabledSkills(cfg)
	for _, name := range enabledSkills {
		b.WriteString(fmt.Sprintf("- %s\n", name))
	}

	if len(changedInstructions) > 0 {
		b.WriteString("\n--- Changed instructions (read these carefully) ---\n")
		names := make([]string, 0, len(changedInstructions))
		for name := range changedInstructions {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			b.WriteString(fmt.Sprintf("\n### %s\n%s\n", name, changedInstructions[name]))
		}
	} else {
		b.WriteString("\nNo instruction files were changed since last commit. Read instructions/ only if needed for context.\n")
	}

	if len(unchangedNames) > 0 {
		b.WriteString("\nUnchanged instruction files (already applied, read only if you need reference):\n")
		for _, name := range unchangedNames {
			b.WriteString(fmt.Sprintf("- %s\n", name))
		}
	}

	b.WriteString(fmt.Sprintf("\nGeneral runtime context (injected by run):\n%s\n", contextMarkdown))
	b.WriteString(fmt.Sprintf("\nvstate bootstrap (injected by run):\n%s\n", buildBootstrapRuntimeContext(cfg, rulesDir)))

	return b.String()
}

func detectChangedInstructions(instructionsDir string) (changed map[string]string, unchangedNames []string) {
	changed = make(map[string]string)

	allFiles := listInstructionFiles(instructionsDir)
	if len(allFiles) == 0 {
		return changed, nil
	}

	modifiedSet := gitChangedFiles(instructionsDir)

	if len(modifiedSet) == 0 {
		for _, f := range allFiles {
			content, err := os.ReadFile(filepath.Join(instructionsDir, f))
			if err != nil {
				continue
			}
			changed[f] = string(content)
		}
		return changed, nil
	}

	for _, f := range allFiles {
		if modifiedSet[f] {
			content, err := os.ReadFile(filepath.Join(instructionsDir, f))
			if err != nil {
				continue
			}
			changed[f] = string(content)
		} else {
			unchangedNames = append(unchangedNames, f)
		}
	}

	return changed, unchangedNames
}

func listInstructionFiles(dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var files []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if strings.HasSuffix(name, ".md") || strings.HasSuffix(name, ".txt") || strings.HasSuffix(name, ".yaml") || strings.HasSuffix(name, ".yml") {
			files = append(files, name)
		}
	}
	sort.Strings(files)
	return files
}

func gitChangedFiles(instructionsDir string) map[string]bool {
	result := make(map[string]bool)

	absDir, err := filepath.Abs(instructionsDir)
	if err != nil {
		return result
	}

	cmd := exec.Command("git", "status", "--porcelain", "--", absDir)
	out, err := cmd.Output()
	if err != nil {
		return result
	}

	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if len(line) < 4 {
			continue
		}
		filePath := strings.TrimSpace(line[2:])
		filePath = strings.TrimPrefix(filePath, "-> ")
		rel, err := filepath.Rel(absDir, filePath)
		if err != nil {
			base := filepath.Base(filePath)
			result[base] = true
			continue
		}
		if !strings.HasPrefix(rel, "..") {
			result[rel] = true
		} else {
			result[filepath.Base(filePath)] = true
		}
	}

	return result
}

func listEnabledSkills(cfg config.Config) []string {
	if cfg.Skills == nil {
		return nil
	}
	var enabled []string
	for name, sc := range cfg.Skills {
		if sc.Enabled {
			enabled = append(enabled, name)
		}
	}
	sort.Strings(enabled)
	return enabled
}

func resolveRunPath(targetDir, p string) string {
	if filepath.IsAbs(p) {
		return p
	}
	return filepath.Join(targetDir, p)
}

func loadGeneralContextMarkdown() string {
	names, err := assets.GeneralContextFileNames()
	if err != nil {
		return "- Failed to load runtime context markdowns."
	}
	sections := make([]string, 0, len(names))
	for _, name := range names {
		content, readErr := assets.GeneralContextFile(name)
		if readErr != nil {
			continue
		}
		sections = append(sections, string(content))
	}
	if len(sections) == 0 {
		return "- No runtime context markdowns found."
	}
	return strings.Join(sections, "\n\n---\n\n")
}

func buildBootstrapRuntimeContext(cfg config.Config, resolvedRulesDir string) string {
	var b strings.Builder
	b.WriteString("paths:\n")
	b.WriteString("- instructions_dir: " + cfg.Paths.InstructionsDir + "\n")
	b.WriteString("- rules_dir: " + resolvedRulesDir + "\n")
	b.WriteString("- skills_dir: " + cfg.Paths.SkillsDir + "\n")
	b.WriteString("\nbootstrap.rules_location:\n")
	b.WriteString("- " + cfg.Bootstrap.RulesLocation + "\n")
	b.WriteString("\nbootstrap.rules_read_order:\n")
	for _, rule := range cfg.Bootstrap.RulesReadOrder {
		b.WriteString("- " + rule + "\n")
	}
	b.WriteString("\nbootstrap.execution_guardrails:\n")
	for _, g := range cfg.Bootstrap.ExecutionGuardrails {
		b.WriteString("- " + g + "\n")
	}
	return b.String()
}

func runCursorAgent(workspacePath, prompt, model string) error {
	args := []string{
		"agent",
		"--workspace", workspacePath,
		"--print",
		"--output-format", "stream-json",
		"--stream-partial-output",
		"--force",
	}
	if model != "" && model != "auto" {
		args = append(args, "--model", model)
	}
	args = append(args, prompt)
	cmd := exec.Command("cursor", args...)
	cmd.Stdin = os.Stdin

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("failed to open agent stdout: %w", err)
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return fmt.Errorf("failed to open agent stderr: %w", err)
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed to start cursor agent: %w", err)
	}

	updates := make(chan streamEvent, 256)
	var readersWG sync.WaitGroup
	readersWG.Add(2)
	go streamReader(stdout, "stdout", &readersWG, updates)
	go streamReader(stderr, "stderr", &readersWG, updates)
	go func() {
		readersWG.Wait()
		close(updates)
	}()

	// Wait in a separate goroutine, as requested.
	waitCh := make(chan error, 1)
	go func() {
		waitCh <- cmd.Wait()
	}()

	renderer := newOutputRenderer()
	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()
	var cmdErr error
	waitOpen := true
	updatesOpen := true
	for waitOpen || updatesOpen {
		select {
		case event, ok := <-updates:
			if !ok {
				updatesOpen = false
				continue
			}
			renderer.consume(event)
		case <-ticker.C:
			renderer.draw(false)
		case cmdErr = <-waitCh:
			waitOpen = false
		}
	}
	renderer.renderFinal(cmdErr)

	if cmdErr != nil {
		return fmt.Errorf("failed to execute cursor agent: %w", cmdErr)
	}
	return nil
}

type streamEvent struct {
	kind string
	raw  string
}

func streamReader(r io.Reader, kind string, wg *sync.WaitGroup, updates chan<- streamEvent) {
	defer wg.Done()
	scanner := bufio.NewScanner(r)
	buf := make([]byte, 0, 64*1024)
	scanner.Buffer(buf, 1024*1024)
	for scanner.Scan() {
		updates <- streamEvent{kind: kind, raw: scanner.Text()}
	}
	if err := scanner.Err(); err != nil {
		updates <- streamEvent{kind: "stderr", raw: fmt.Sprintf("stream read error: %v", err)}
	}
}

type outputRenderer struct {
	startedAt     time.Time
	assistantMsgs int
	toolEvents    int
	errorEvents   int
	spinnerIndex  int
	spinnerFrames []string
	lastDrawAt    time.Time
	writer        io.Writer
}

func newOutputRenderer() *outputRenderer {
	return &outputRenderer{
		startedAt:     time.Now(),
		spinnerFrames: []string{"|", "/", "-", "\\"},
		writer:        ansi.NewAnsiStdout(),
	}
}

func (r *outputRenderer) consume(event streamEvent) {
	class := classifyEvent(event)
	if class == "" {
		return
	}
	switch class {
	case "assistant":
		r.assistantMsgs++
	case "tool":
		r.toolEvents++
	case "error":
		r.errorEvents++
	}
	r.draw(false)
}

func (r *outputRenderer) renderFinal(cmdErr error) {
	r.draw(true)
	fmt.Fprint(r.writer, "\x1b[2K\r")
	if cmdErr != nil {
		fmt.Fprintf(r.writer, "x Agent finished with error: %v\n", cmdErr)
		return
	}
	elapsed := time.Since(r.startedAt).Round(time.Second)
	fmt.Fprintf(r.writer, "ok Agent finished successfully in %s.\n", elapsed)
}

func (r *outputRenderer) draw(force bool) {
	now := time.Now()
	if !force && !r.lastDrawAt.IsZero() && now.Sub(r.lastDrawAt) < 120*time.Millisecond {
		return
	}
	r.lastDrawAt = now

	frame := r.spinnerFrames[r.spinnerIndex%len(r.spinnerFrames)]
	r.spinnerIndex++
	status := "running"
	if r.errorEvents > 0 {
		status = "running-with-warnings"
	}

	elapsed := time.Since(r.startedAt).Round(time.Second)
	line := fmt.Sprintf("%s vstate run [%s] elapsed=%s tools=%d assistant=%d errors=%d",
		frame,
		status,
		elapsed,
		r.toolEvents,
		r.assistantMsgs,
		r.errorEvents,
	)
	fmt.Fprintf(r.writer, "\x1b[2K\r%s", line)
}

func classifyEvent(event streamEvent) string {
	raw := strings.TrimSpace(event.raw)
	if raw == "" {
		return ""
	}
	if event.kind == "stderr" {
		return "error"
	}

	var obj map[string]any
	if err := json.Unmarshal([]byte(raw), &obj); err != nil {
		return "assistant"
	}
	kind := strings.ToLower(getString(obj, "type"))
	switch {
	case strings.Contains(kind, "error"):
		return "error"
	case strings.Contains(kind, "tool"):
		return "tool"
	default:
		return "assistant"
	}
}

func getString(m map[string]any, key string) string {
	v, ok := m[key]
	if !ok || v == nil {
		return ""
	}
	s, ok := v.(string)
	if !ok {
		return ""
	}
	return s
}
