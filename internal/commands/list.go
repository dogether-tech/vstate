package commands

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/dogether-tech/vstate/assets"
	"github.com/dogether-tech/vstate/internal/config"
)

func ListSkills(targetDir string, installedOnly bool) error {
	if targetDir == "" {
		targetDir = "."
	}

	cfgPath := filepath.Join(targetDir, config.FileName)
	cfg, err := config.Load(cfgPath)
	if err != nil {
		return fmt.Errorf("failed to read %s: %w (run 'vstate init' first)", cfgPath, err)
	}

	available, err := assets.SkillNames()
	if err != nil {
		return fmt.Errorf("failed to list available skills: %w", err)
	}

	skillsDir := resolvePath(targetDir, cfg.Paths.SkillsDir)
	installed := detectInstalledSkills(skillsDir)

	if installedOnly {
		fmt.Println("Installed skills:")
		found := false
		names := sortedKeys(installed)
		for _, name := range names {
			status := "enabled"
			if !cfg.IsSkillEnabled(name) {
				status = "disabled"
			}
			fmt.Printf("  %-30s (%s)\n", name, status)
			found = true
		}
		if !found {
			fmt.Println("  (none)")
		}
		return nil
	}

	fmt.Println("Available skills:")
	for _, name := range available {
		if installed[name] {
			fmt.Printf("  %-30s (installed)\n", name)
		} else {
			fmt.Printf("  %s\n", name)
		}
	}
	return nil
}

func ListRules(targetDir string, installedOnly bool) error {
	if targetDir == "" {
		targetDir = "."
	}

	cfgPath := filepath.Join(targetDir, config.FileName)
	cfg, err := config.Load(cfgPath)
	if err != nil {
		return fmt.Errorf("failed to read %s: %w (run 'vstate init' first)", cfgPath, err)
	}

	available, err := assets.RuleFileNames()
	if err != nil {
		return fmt.Errorf("failed to list available rules: %w", err)
	}

	rulesDir := resolvePath(targetDir, cfg.Paths.RulesDir)
	installed := detectInstalledRules(rulesDir)

	if installedOnly {
		fmt.Println("Installed rules:")
		found := false
		names := sortedKeys(installed)
		for _, name := range names {
			fmt.Printf("  %s\n", name)
			found = true
		}
		if !found {
			fmt.Println("  (none)")
		}
		return nil
	}

	fmt.Println("Available rules:")
	for _, name := range available {
		if installed[name] {
			fmt.Printf("  %-40s (installed)\n", name)
		} else {
			fmt.Printf("  %s\n", name)
		}
	}

	extra := extraInstalledRules(installed, available)
	if len(extra) > 0 {
		fmt.Println("\nCustom rules (not in catalog):")
		for _, name := range extra {
			fmt.Printf("  %-40s (installed)\n", name)
		}
	}
	return nil
}

func detectInstalledSkills(skillsDir string) map[string]bool {
	result := make(map[string]bool)
	entries, err := os.ReadDir(skillsDir)
	if err != nil {
		return result
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		skillMD := filepath.Join(skillsDir, e.Name(), "SKILL.md")
		if _, statErr := os.Stat(skillMD); statErr == nil {
			result[e.Name()] = true
		}
	}
	return result
}

func detectInstalledRules(rulesDir string) map[string]bool {
	result := make(map[string]bool)
	entries, err := os.ReadDir(rulesDir)
	if err != nil {
		return result
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		result[e.Name()] = true
	}
	return result
}

func extraInstalledRules(installed map[string]bool, catalog []string) []string {
	catalogSet := make(map[string]bool, len(catalog))
	for _, name := range catalog {
		catalogSet[name] = true
	}
	var extra []string
	for name := range installed {
		if !catalogSet[name] {
			extra = append(extra, name)
		}
	}
	sort.Strings(extra)
	return extra
}

func sortedKeys(m map[string]bool) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
