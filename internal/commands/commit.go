package commands

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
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

	raw, err := runCursorAgentForOutput(prompt)
	if err != nil {
		return fmt.Errorf("failed to generate commit message: %w", err)
	}

	message := cleanCommitMessage(raw)
	if message == "" {
		fmt.Fprintln(os.Stderr, "[debug] raw agent output:")
		fmt.Fprintln(os.Stderr, raw)
		fmt.Fprintln(os.Stderr, "[/debug]")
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
	return fmt.Sprintf(`TASK: Output a git commit message. Output NOTHING else.

FORMAT (Conventional Commits):
<type>(<scope>): <short description>

<optional body with bullet points>

TYPES: feat, fix, refactor, docs, chore, test, style, ci, build
RULES:
- First line MUST be under 72 characters
- Describe WHAT changed, not HOW
- English only
- Do NOT explain your reasoning
- Do NOT include markdown or code blocks
- Output ONLY the final commit message, starting immediately with the type

FILES:
%s

DIFF:
%s`, strings.Join(files, "\n"), diff)
}

func runCursorAgentForOutput(prompt string) (string, error) {
	args := []string{
		"agent",
		"--print",
		"--force",
		prompt,
	}

	cmd := exec.Command("cursor", args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("cursor agent failed: %w\nstderr: %s", err, stderr.String())
	}

	raw := stdout.String()
	if strings.TrimSpace(raw) != "" {
		return raw, nil
	}

	return stderr.String(), nil
}


var conventionalCommitRe = regexp.MustCompile(
	`^(feat|fix|refactor|docs|chore|test|style|ci|build|perf|revert)(\(.+?\))?!?:\s+.+`,
)

func cleanCommitMessage(msg string) string {
	msg = strings.TrimSpace(msg)

	msg = strings.ReplaceAll(msg, "```", "")
	msg = strings.TrimSpace(msg)

	lines := strings.Split(msg, "\n")

	headerIdx := -1
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if conventionalCommitRe.MatchString(trimmed) {
			headerIdx = i
			break
		}
	}

	if headerIdx >= 0 {
		var result []string
		for _, line := range lines[headerIdx:] {
			trimmed := strings.TrimSpace(line)
			if isThinkingLine(trimmed) {
				break
			}
			result = append(result, line)
		}
		return strings.TrimSpace(strings.Join(result, "\n"))
	}

	var cleaned []string
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if isThinkingLine(trimmed) {
			continue
		}
		cleaned = append(cleaned, line)
	}
	return strings.TrimSpace(strings.Join(cleaned, "\n"))
}

func isThinkingLine(line string) bool {
	lower := strings.ToLower(line)
	thinkingPrefixes := []string{
		"the user want",
		"looking at the",
		"let me ",
		"i need to",
		"i should",
		"i'll ",
		"this is a ",
		"based on the ",
		"analyzing ",
		"here's ",
		"here is ",
	}
	for _, prefix := range thinkingPrefixes {
		if strings.HasPrefix(lower, prefix) {
			return true
		}
	}
	return false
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
