package patch

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type ApplyResult struct {
	FilePath string
	IsNew    bool
	Error    error
}

func Apply(blocks []PatchBlock, baseDir string) []ApplyResult {
	var results []ApplyResult
	for _, block := range blocks {
		r := applyBlock(block, baseDir)
		results = append(results, r)
	}
	return results
}

func applyBlock(block PatchBlock, baseDir string) ApplyResult {
	path := block.FilePath
	if !filepath.IsAbs(path) {
		path = filepath.Join(baseDir, path)
	}

	if block.SearchBlock == "" {
		return createNewFile(path, block.ReplaceBlock)
	}

	original, err := os.ReadFile(path)
	if err != nil {
		return ApplyResult{FilePath: block.FilePath, Error: fmt.Errorf("read file: %w", err)}
	}

	content := string(original)

	if strings.Contains(content, block.SearchBlock) {
		newContent := strings.Replace(content, block.SearchBlock, block.ReplaceBlock, 1)
		if err := os.WriteFile(path, []byte(newContent), 0o644); err != nil {
			return ApplyResult{FilePath: block.FilePath, Error: fmt.Errorf("write file: %w", err)}
		}
		return ApplyResult{FilePath: block.FilePath}
	}

	normalizedContent := normalizeWhitespace(content)
	normalizedSearch := normalizeWhitespace(block.SearchBlock)

	if strings.Contains(normalizedContent, normalizedSearch) {
		idx := strings.Index(normalizedContent, normalizedSearch)
		origIdx := mapNormalizedIndex(content, normalizedContent, idx)
		origEnd := mapNormalizedIndex(content, normalizedContent, idx+len(normalizedSearch))

		if origIdx >= 0 && origEnd >= 0 && origEnd <= len(content) {
			newContent := content[:origIdx] + block.ReplaceBlock + content[origEnd:]
			if err := os.WriteFile(path, []byte(newContent), 0o644); err != nil {
				return ApplyResult{FilePath: block.FilePath, Error: fmt.Errorf("write file: %w", err)}
			}
			return ApplyResult{FilePath: block.FilePath}
		}
	}

	return ApplyResult{
		FilePath: block.FilePath,
		Error:    fmt.Errorf("SEARCH block not found in %s", block.FilePath),
	}
}

func createNewFile(path, content string) ApplyResult {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return ApplyResult{FilePath: path, IsNew: true, Error: fmt.Errorf("create directory: %w", err)}
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		return ApplyResult{FilePath: path, IsNew: true, Error: fmt.Errorf("write new file: %w", err)}
	}
	return ApplyResult{FilePath: path, IsNew: true}
}

func normalizeWhitespace(s string) string {
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		lines[i] = strings.TrimRight(line, " \t")
	}
	return strings.Join(lines, "\n")
}

func mapNormalizedIndex(original, normalized string, normIdx int) int {
	if normIdx == 0 {
		return 0
	}

	origI := 0
	normI := 0
	origRunes := []rune(original)
	normRunes := []rune(normalized)

	for normI < normIdx && origI < len(origRunes) {
		if normI < len(normRunes) && origRunes[origI] == normRunes[normI] {
			origI++
			normI++
		} else {
			origI++
		}
	}

	if normI == normIdx {
		return origI
	}
	return -1
}

func FormatDiff(block PatchBlock) string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("\x1b[1m--- %s\x1b[0m\n", block.FilePath))

	if block.SearchBlock == "" {
		b.WriteString("\x1b[32m+ (new file)\x1b[0m\n")
		for _, line := range strings.Split(block.ReplaceBlock, "\n") {
			b.WriteString(fmt.Sprintf("\x1b[32m+ %s\x1b[0m\n", line))
		}
		return b.String()
	}

	for _, line := range strings.Split(block.SearchBlock, "\n") {
		b.WriteString(fmt.Sprintf("\x1b[31m- %s\x1b[0m\n", line))
	}
	for _, line := range strings.Split(block.ReplaceBlock, "\n") {
		b.WriteString(fmt.Sprintf("\x1b[32m+ %s\x1b[0m\n", line))
	}

	return b.String()
}
