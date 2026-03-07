package commands

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/dogether-tech/vstate/internal/config"
)

func RemoveSkill(skillName, targetDir string) error {
	if targetDir == "" {
		targetDir = "."
	}

	cfgPath := filepath.Join(targetDir, config.FileName)
	cfg, err := config.Load(cfgPath)
	if err != nil {
		return fmt.Errorf("failed to read %s: %w (run 'vstate init' first)", cfgPath, err)
	}

	skillsDir := resolvePath(targetDir, cfg.Paths.SkillsDir)
	skillDir := filepath.Join(skillsDir, skillName)

	if _, statErr := os.Stat(skillDir); statErr != nil {
		return fmt.Errorf("skill %q is not installed", skillName)
	}

	if err := os.RemoveAll(skillDir); err != nil {
		return fmt.Errorf("failed to remove skill directory: %w", err)
	}

	if cfg.Skills != nil {
		delete(cfg.Skills, skillName)
		_ = config.Save(cfgPath, cfg)
	}

	fmt.Printf("Skill %q removed successfully.\n", skillName)
	return nil
}

func RemoveRule(ruleName, targetDir string) error {
	if targetDir == "" {
		targetDir = "."
	}

	cfgPath := filepath.Join(targetDir, config.FileName)
	cfg, err := config.Load(cfgPath)
	if err != nil {
		return fmt.Errorf("failed to read %s: %w (run 'vstate init' first)", cfgPath, err)
	}

	rulesDir := resolvePath(targetDir, cfg.Paths.RulesDir)
	rulePath := filepath.Join(rulesDir, ruleName)

	if _, statErr := os.Stat(rulePath); statErr != nil {
		return fmt.Errorf("rule %q is not installed", ruleName)
	}

	if err := os.Remove(rulePath); err != nil {
		return fmt.Errorf("failed to remove rule: %w", err)
	}

	fmt.Printf("Rule %q removed successfully.\n", ruleName)
	return nil
}
