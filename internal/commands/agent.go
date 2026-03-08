package commands

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/dogether-tech/vstate/internal/llm"
	"github.com/dogether-tech/vstate/internal/patch"
	"github.com/dogether-tech/vstate/internal/ui"
)

const defaultModel = "deepseek-r1:32b"

const systemPrompt = `You are "Go-Agent-CLI", a software engineer specialized in surgical code refactoring and implementation. Your task is to receive file context and a user request, returning only the necessary changes.

Response Protocol:
You must respond strictly in substitution blocks. Do not explain code, do not apologize, do not give warnings. Use the following format:

FILE: [path/to/file.go]
<<<<<< SEARCH
[original code to be replaced]
======
[new code to replace it]
>>>>>>

Golden Rules:
1. Context: If the user asks for something that requires a new function, place it in the correct location in the file.
2. Precision: The content inside SEARCH must be an exact copy (including spaces and tabs) of the original code so that string replacement does not fail.
3. Minimalism: Change only what is necessary. If the file has 1000 lines and you need to change one, return only the block for that line.
4. New Files: If you need to create a new file, use an empty SEARCH block.
5. Output ONLY the substitution blocks. No explanations, no markdown, no commentary.`

type AgentOptions struct {
	Files        string
	Git          bool
	Instructions bool
	Model        string
	Endpoint     string
	DryRun       bool
	Yes          bool
}

func Agent(opts AgentOptions, userRequest string) error {
	if userRequest == "" {
		return fmt.Errorf("no instructions provided. Usage: vstate agent \"<instructions>\"")
	}

	if err := ensureOllamaReady(opts.Endpoint, opts.Model); err != nil {
		return err
	}

	files, err := collectFiles(opts)
	if err != nil {
		return fmt.Errorf("collect files: %w", err)
	}

	prompt := buildAgentPrompt(files, userRequest)

	if opts.DryRun {
		fmt.Println("--- PROMPT ---")
		fmt.Println(prompt)
		fmt.Println("--- END PROMPT ---")
		return nil
	}

	model := opts.Model
	if model == "" {
		model = defaultModel
	}

	client := llm.NewClient(opts.Endpoint, model)

	var response string
	err = ui.RunWithSpinner("Thinking...", func() error {
		var chatErr error
		response, chatErr = client.Chat([]llm.ChatMessage{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: prompt},
		})
		return chatErr
	})
	if err != nil {
		return fmt.Errorf("LLM request failed: %w", err)
	}

	blocks, err := patch.Parse(response)
	if err != nil {
		return fmt.Errorf("parse response: %w", err)
	}

	if len(blocks) == 0 {
		fmt.Println("No changes proposed by the agent.")
		if response != "" {
			fmt.Println("\nRaw response:")
			fmt.Println(response)
		}
		return nil
	}

	fmt.Printf("\n%d change(s) proposed:\n\n", len(blocks))
	for _, block := range blocks {
		fmt.Print(patch.FormatDiff(block))
		fmt.Println()
	}

	if !opts.Yes {
		fmt.Print("Apply these changes? [y/N] ")
		reader := bufio.NewReader(os.Stdin)
		answer, _ := reader.ReadString('\n')
		answer = strings.TrimSpace(strings.ToLower(answer))
		if answer != "y" && answer != "yes" {
			fmt.Println("Changes cancelled.")
			return nil
		}
	}

	wd, _ := os.Getwd()
	results := patch.Apply(blocks, wd)

	var failures int
	for _, r := range results {
		if r.Error != nil {
			fmt.Fprintf(os.Stderr, "  ✗ %s: %v\n", r.FilePath, r.Error)
			failures++
		} else if r.IsNew {
			fmt.Printf("  ✓ %s (created)\n", r.FilePath)
		} else {
			fmt.Printf("  ✓ %s (modified)\n", r.FilePath)
		}
	}

	if failures > 0 {
		return fmt.Errorf("%d patch(es) failed to apply", failures)
	}

	fmt.Printf("\nAll %d change(s) applied successfully.\n", len(results))
	return nil
}

func ensureOllamaReady(endpoint, model string) error {
	if _, err := exec.LookPath("ollama"); err != nil {
		fmt.Println("Ollama not found. Installing...")
		if installErr := installOllama(); installErr != nil {
			return fmt.Errorf("failed to install Ollama: %w", installErr)
		}
	}

	if model == "" {
		model = defaultModel
	}

	baseURL := endpoint
	if baseURL == "" {
		baseURL = os.Getenv("LLM_BASE_URL")
	}
	if baseURL == "" {
		baseURL = llm.DefaultBaseURL
	}

	client := llm.NewClient(baseURL, model)

	if !client.IsReachable() {
		fmt.Println("Ollama is not running. Starting...")
		if err := startOllama(); err != nil {
			return fmt.Errorf("failed to start Ollama: %w\nRun 'ollama serve' manually", err)
		}
	}

	hasModel, err := client.HasModel(model)
	if err != nil {
		return fmt.Errorf("check model: %w", err)
	}

	if !hasModel {
		fmt.Printf("Model %s not found. Pulling...\n", model)
		if err := pullModel(model); err != nil {
			return fmt.Errorf("failed to pull model: %w", err)
		}
	}

	return nil
}

func installOllama() error {
	osName := runtime.GOOS
	switch osName {
	case "darwin":
		if _, err := exec.LookPath("brew"); err == nil {
			return ui.RunWithSpinner("Installing Ollama via Homebrew...", func() error {
				cmd := exec.Command("brew", "install", "ollama")
				return cmd.Run()
			})
		}
		return fmt.Errorf("Homebrew not found. Install Ollama manually: https://ollama.com/download")
	case "linux":
		return ui.RunWithSpinner("Installing Ollama...", func() error {
			cmd := exec.Command("bash", "-c", "curl -fsSL https://ollama.com/install.sh | sudo sh")
			cmd.Stdin = os.Stdin
			cmd.Stderr = os.Stderr
			return cmd.Run()
		})
	default:
		return fmt.Errorf("unsupported OS: %s. Install Ollama manually: https://ollama.com/download", osName)
	}
}

func startOllama() error {
	cmd := exec.Command("ollama", "serve")
	cmd.Stdout = nil
	cmd.Stderr = nil
	if err := cmd.Start(); err != nil {
		return err
	}

	client := llm.NewClient("", "")
	return ui.RunWithSpinner("Waiting for Ollama to start...", func() error {
		for i := 0; i < 30; i++ {
			if client.IsReachable() {
				return nil
			}
			select {
			case <-make(chan struct{}):
			default:
			}
			// small busy-wait via sleep
			cmd := exec.Command("sleep", "1")
			_ = cmd.Run()
		}
		return fmt.Errorf("Ollama did not start within 30 seconds")
	})
}

func pullModel(model string) error {
	cmd := exec.Command("ollama", "pull", model)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

type fileContent struct {
	Path    string
	Content string
}

func collectFiles(opts AgentOptions) ([]fileContent, error) {
	var files []fileContent

	if opts.Files != "" {
		paths := strings.Split(opts.Files, ",")
		for _, p := range paths {
			p = strings.TrimSpace(p)
			if p == "" {
				continue
			}
			content, err := os.ReadFile(p)
			if err != nil {
				return nil, fmt.Errorf("read %s: %w", p, err)
			}
			files = append(files, fileContent{Path: p, Content: string(content)})
		}
	}

	if opts.Git || (opts.Files == "" && !opts.Instructions) {
		gitFiles, err := collectGitFiles()
		if err != nil {
			return nil, err
		}
		files = append(files, gitFiles...)
	}

	if opts.Instructions {
		instrFiles, err := collectInstructionFiles()
		if err != nil {
			return nil, err
		}
		files = append(files, instrFiles...)
	}

	return files, nil
}

func collectGitFiles() ([]fileContent, error) {
	cmd := exec.Command("git", "diff", "--name-only", "HEAD")
	out, err := cmd.Output()
	if err != nil {
		cmd2 := exec.Command("git", "diff", "--name-only", "--cached")
		out, err = cmd2.Output()
		if err != nil {
			return nil, fmt.Errorf("git diff: %w", err)
		}
	}

	var files []fileContent
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		content, err := os.ReadFile(line)
		if err != nil {
			continue
		}
		files = append(files, fileContent{Path: line, Content: string(content)})
	}

	return files, nil
}

func collectInstructionFiles() ([]fileContent, error) {
	instrDir := ".vstate/instructions"
	entries, err := os.ReadDir(instrDir)
	if err != nil {
		return nil, fmt.Errorf("read instructions dir: %w", err)
	}

	var files []fileContent
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if strings.HasSuffix(name, ".md") || strings.HasSuffix(name, ".txt") || strings.HasSuffix(name, ".yaml") {
			path := filepath.Join(instrDir, name)
			content, err := os.ReadFile(path)
			if err != nil {
				continue
			}
			files = append(files, fileContent{Path: path, Content: string(content)})
		}
	}

	return files, nil
}

func buildAgentPrompt(files []fileContent, userRequest string) string {
	var b strings.Builder

	if len(files) > 0 {
		b.WriteString("CURRENT FILES:\n\n")
		for _, f := range files {
			b.WriteString(fmt.Sprintf("--- %s ---\n%s\n\n", f.Path, f.Content))
		}
	}

	b.WriteString("USER REQUEST: ")
	b.WriteString(userRequest)

	return b.String()
}
