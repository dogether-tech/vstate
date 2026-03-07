package commands

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/dogether-tech/vstate/assets"
	"github.com/dogether-tech/vstate/internal/config"
)

func InstallRule(source, targetDir string) error {
	if targetDir == "" {
		targetDir = "."
	}

	cfgPath := filepath.Join(targetDir, config.FileName)
	cfg, err := config.Load(cfgPath)
	if err != nil {
		return fmt.Errorf("failed to read %s: %w (run 'vstate init' first)", cfgPath, err)
	}

	rulesDir := resolvePath(targetDir, cfg.Paths.RulesDir)

	if isLocalPath(source) {
		return installRuleFromPath(source, rulesDir)
	}

	return installRuleFromAssets(source, rulesDir)
}

func installRuleFromAssets(name string, rulesDir string) error {
	available, err := assets.RuleFileNames()
	if err != nil {
		return fmt.Errorf("failed to list available rules: %w", err)
	}

	matched := matchRuleName(name, available)
	if matched == "" {
		fmt.Println("Available rules:")
		for _, r := range available {
			fmt.Printf("  - %s\n", r)
		}
		return fmt.Errorf("rule %q not found in built-in catalog", name)
	}

	content, err := assets.RuleFile(matched)
	if err != nil {
		return fmt.Errorf("failed to read rule: %w", err)
	}

	dest := filepath.Join(rulesDir, matched)
	if err := os.MkdirAll(rulesDir, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(dest, content, 0o644); err != nil {
		return err
	}

	fmt.Printf("Rule %q installed successfully.\n", matched)
	fmt.Printf("  location: %s\n", dest)
	return nil
}

func installRuleFromPath(source, rulesDir string) error {
	info, err := os.Stat(source)
	if err != nil {
		return fmt.Errorf("path not found: %w", err)
	}

	if err := os.MkdirAll(rulesDir, 0o755); err != nil {
		return err
	}

	if !info.IsDir() {
		return copyRuleFile(source, rulesDir)
	}

	count := 0
	err = filepath.WalkDir(source, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			return nil
		}
		if err := copyRuleFile(path, rulesDir); err != nil {
			return err
		}
		count++
		return nil
	})
	if err != nil {
		return err
	}

	fmt.Printf("Installed %d rule(s) from %s\n", count, source)
	fmt.Printf("  location: %s\n", rulesDir)
	return nil
}

func copyRuleFile(src, rulesDir string) error {
	content, err := os.ReadFile(src)
	if err != nil {
		return fmt.Errorf("failed to read %s: %w", src, err)
	}
	dest := filepath.Join(rulesDir, filepath.Base(src))
	if err := os.WriteFile(dest, content, 0o644); err != nil {
		return err
	}
	fmt.Printf("  + %s\n", filepath.Base(src))
	return nil
}

func matchRuleName(input string, available []string) string {
	for _, r := range available {
		if r == input {
			return r
		}
	}
	for _, r := range available {
		if strings.Contains(r, input) {
			return r
		}
	}
	return ""
}

func isLocalPath(s string) bool {
	if strings.HasPrefix(s, "/") || strings.HasPrefix(s, "./") || strings.HasPrefix(s, "../") || strings.HasPrefix(s, "~") {
		return true
	}
	if _, err := os.Stat(s); err == nil {
		return true
	}
	return false
}
