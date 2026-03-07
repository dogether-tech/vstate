package commands

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func Commit(dryRun bool) error {
	diff, err := stagedDiff()
	if err != nil {
		return err
	}
	if strings.TrimSpace(diff) == "" {
		return errors.New("no staged changes. Use 'git add' first")
	}

	files, err := stagedFiles()
	if err != nil {
		return err
	}

	fmt.Println("Staged files:")
	for _, f := range files {
		fmt.Printf("  %s\n", f)
	}
	fmt.Println()

	fmt.Println("Generating commit message...")

	prompt := buildCommitPrompt(diff, files)

	message, err := runCursorAgentForOutput(prompt)
	if err != nil {
		return fmt.Errorf("failed to generate commit message: %w", err)
	}

	message = cleanCommitMessage(message)
	if message == "" {
		return errors.New("agent returned an empty commit message")
	}

	fmt.Println()
	fmt.Println("Proposed commit message:")
	fmt.Println("------------------------")
	fmt.Println(message)
	fmt.Println("------------------------")
	fmt.Println()

	if dryRun {
		fmt.Println("Dry run: commit was not created.")
		return nil
	}

	fmt.Print("Create this commit? [y/N] ")
	reader := bufio.NewReader(os.Stdin)
	answer, _ := reader.ReadString('\n')
	answer = strings.TrimSpace(strings.ToLower(answer))
	if answer != "y" && answer != "yes" {
		fmt.Println("Commit cancelled.")
		return nil
	}

	if err := gitCommit(message); err != nil {
		return err
	}

	fmt.Println("Commit created successfully.")
	return nil
}

func stagedDiff() (string, error) {
	cmd := exec.Command("git", "diff", "--cached", "--stat")
	statOut, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git diff --cached --stat failed: %w", err)
	}

	cmd2 := exec.Command("git", "diff", "--cached")
	diffOut, err := cmd2.Output()
	if err != nil {
		return "", fmt.Errorf("git diff --cached failed: %w", err)
	}

	combined := string(statOut) + "\n" + string(diffOut)

	const maxLen = 12000
	if len(combined) > maxLen {
		combined = combined[:maxLen] + "\n\n... (diff truncated) ..."
	}

	return combined, nil
}

func stagedFiles() ([]string, error) {
	cmd := exec.Command("git", "diff", "--cached", "--name-only")
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git diff --cached --name-only failed: %w", err)
	}
	var files []string
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if line != "" {
			files = append(files, line)
		}
	}
	return files, nil
}

func buildCommitPrompt(diff string, files []string) string {
	return fmt.Sprintf(`You are a commit message generator.

Analyze the git diff below and generate a concise, conventional commit message in English.

Rules:
- Use conventional commits format: type(scope): description
- Types: feat, fix, refactor, docs, chore, test, style, ci, build
- Keep the first line under 72 characters
- If needed, add a blank line and bullet points for details
- Be specific about what changed, not how
- Write ONLY the commit message, nothing else. No explanations, no markdown, no code blocks

Staged files:
%s

Diff:
%s`, strings.Join(files, "\n"), diff)
}

func runCursorAgentForOutput(prompt string) (string, error) {
	jsonResult, jsonErr := runAgentWithFormat(prompt, "stream-json")
	if jsonErr == nil {
		result := extractAssistantText(jsonResult)
		if result != "" {
			return result, nil
		}
	}

	plainResult, plainErr := runAgentWithFormat(prompt, "")
	if plainErr != nil {
		if jsonErr != nil {
			return "", fmt.Errorf("cursor agent failed: %w", jsonErr)
		}
		return "", fmt.Errorf("cursor agent failed: %w", plainErr)
	}

	return strings.TrimSpace(plainResult), nil
}

func runAgentWithFormat(prompt, format string) (string, error) {
	args := []string{
		"agent",
		"--print",
		"--force",
	}
	if format != "" {
		args = append(args, "--output-format", format)
	}
	args = append(args, prompt)

	cmd := exec.Command("cursor", args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("cursor agent: %w\nstderr: %s", err, stderr.String())
	}

	return stdout.String(), nil
}

func extractAssistantText(raw string) string {
	var parts []string
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		var obj map[string]any
		if err := json.Unmarshal([]byte(line), &obj); err != nil {
			continue
		}

		for _, key := range []string{"content", "text", "message", "delta", "value"} {
			if text, ok := obj[key].(string); ok && text != "" {
				parts = append(parts, text)
				break
			}
			if nested, ok := obj[key].(map[string]any); ok {
				for _, innerKey := range []string{"content", "text", "value"} {
					if text, ok := nested[innerKey].(string); ok && text != "" {
						parts = append(parts, text)
						break
					}
				}
			}
		}
	}

	return strings.Join(parts, "")
}

func extractPlainText(raw string) string {
	var nonJSON []string
	for _, line := range strings.Split(raw, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		var obj map[string]any
		if json.Unmarshal([]byte(trimmed), &obj) == nil {
			continue
		}
		nonJSON = append(nonJSON, trimmed)
	}
	return strings.Join(nonJSON, "\n")
}

func cleanCommitMessage(msg string) string {
	msg = strings.TrimSpace(msg)

	msg = strings.TrimPrefix(msg, "```")
	msg = strings.TrimSuffix(msg, "```")
	msg = strings.TrimSpace(msg)

	var lines []string
	for _, line := range strings.Split(msg, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") {
			continue
		}
		lines = append(lines, line)
	}

	return strings.TrimSpace(strings.Join(lines, "\n"))
}

func gitCommit(message string) error {
	cmd := exec.Command("git", "commit", "-m", message)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("git commit failed: %w", err)
	}
	return nil
}
