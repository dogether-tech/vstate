package commands

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/dogether-tech/vstate/assets"
	"github.com/dogether-tech/vstate/internal/config"
)

type InitOptions struct {
	Target          string
	Backend         string
	BaseDir         string
	Bucket          string
	Prefix          string
	Region          string
	Endpoint        string
	PathStyle       bool
	Provider        string
	InstructionsDir string
	RulesDir        string
	SkillsDir       string
	Force           bool
}

func Init(opts InitOptions) error {
	targetDir := opts.Target
	if targetDir == "" {
		targetDir = "."
	}
	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		return err
	}

	if !opts.Force {
		if err := ensureProjectNotInitialized(targetDir); err != nil {
			return err
		}
	}
	cfgPath := filepath.Join(targetDir, config.FileName)

	cfg := config.Default()
	cfg.Runtime.Provider = opts.Provider
	cfg.Paths.InstructionsDir = opts.InstructionsDir
	cfg.Paths.RulesDir = opts.RulesDir
	cfg.Paths.SkillsDir = opts.SkillsDir
	cfg.Bootstrap.RulesLocation = opts.RulesDir

	switch opts.Backend {
	case "local", "":
		cfg.Storage.Backend = "local"
		if opts.BaseDir != "" {
			cfg.Storage.Local.BaseDir = opts.BaseDir
		}
	case "s3":
		cfg.Storage.Backend = "s3"
		cfg.Storage.S3.Bucket = opts.Bucket
		cfg.Storage.S3.Prefix = opts.Prefix
		cfg.Storage.S3.Region = opts.Region
		cfg.Storage.S3.Endpoint = opts.Endpoint
		cfg.Storage.S3.PathStyle = opts.PathStyle
	default:
		return errors.New("invalid backend: use local or s3")
	}

	if cfg.Storage.Backend == "local" {
		if err := bootstrapLocalState(resolvePath(targetDir, cfg.Storage.Local.BaseDir)); err != nil {
			return err
		}
	}
	ruleNames, err := bootstrapWorkspaceAssets(
		resolvePath(targetDir, cfg.Paths.InstructionsDir),
		resolvePath(targetDir, cfg.Paths.RulesDir),
		resolvePath(targetDir, cfg.Paths.SkillsDir),
	)
	if err != nil {
		return err
	}
	cfg.Bootstrap.RulesReadOrder = make([]string, 0, len(ruleNames))
	for _, name := range ruleNames {
		cfg.Bootstrap.RulesReadOrder = append(cfg.Bootstrap.RulesReadOrder, filepath.ToSlash(filepath.Join(cfg.Bootstrap.RulesLocation, name)))
	}

	if err := config.Save(cfgPath, cfg); err != nil {
		return err
	}

	fmt.Printf("vstate initialized successfully (%s)\n", cfg.Storage.Backend)
	fmt.Printf("target: %s\n", targetDir)
	fmt.Printf("config: %s\n", cfgPath)
	fmt.Printf("instructions: %s\n", cfg.Paths.InstructionsDir)
	fmt.Printf("rules: %s\n", cfg.Paths.RulesDir)
	fmt.Printf("skills: %s\n", cfg.Paths.SkillsDir)
	return nil
}

func resolvePath(targetDir, p string) string {
	if filepath.IsAbs(p) {
		return p
	}
	return filepath.Join(targetDir, p)
}

func ensureProjectNotInitialized(targetDir string) error {
	cfgPath := filepath.Join(targetDir, config.FileName)
	if _, err := os.Stat(cfgPath); err == nil {
		return fmt.Errorf("vstate project is already initialized in %s. run `vstate clear project --target %s` to reset", targetDir, targetDir)
	}
	legacyMarkers := []string{
		filepath.Join(targetDir, ".vstate"),
		filepath.Join(targetDir, ".vstate", "scripts", "rules", "00_index.mdc"),
		filepath.Join(targetDir, ".vstate", "scripts", "skills", "vstate-explore"),
		filepath.Join(targetDir, ".cursor", "skills", "vstate-explore"),
		filepath.Join(targetDir, ".cursor", "rules", "vstate-workflow.mdc"),
	}
	for _, marker := range legacyMarkers {
		if _, err := os.Stat(marker); err == nil {
			return fmt.Errorf("vstate project appears initialized in %s. run `vstate clear project --target %s` to reset", targetDir, targetDir)
		}
	}
	return nil
}

func bootstrapLocalState(baseDir string) error {
	dirs := []string{
		filepath.Join(baseDir, "state", "tasks"),
		filepath.Join(baseDir, "state", "locks"),
	}
	for _, d := range dirs {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return err
		}
	}

	indexPath := filepath.Join(baseDir, "state", "index.json")
	if _, err := os.Stat(indexPath); errors.Is(err, os.ErrNotExist) {
		if err := os.WriteFile(indexPath, []byte("{}\n"), 0o644); err != nil {
			return err
		}
	}

	return nil
}

func bootstrapWorkspaceAssets(instructionsDir, rulesDir, skillsDir string) ([]string, error) {
	dirs := []string{
		instructionsDir,
		rulesDir,
		skillsDir,
		filepath.Join(skillsDir, "vstate-explore"),
		filepath.Join(skillsDir, "vstate-implement"),
		filepath.Join(skillsDir, "vstate-validate"),
	}
	for _, d := range dirs {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return nil, err
		}
	}

	ruleNames, err := assets.RuleFileNames()
	if err != nil {
		return nil, err
	}
	for _, ruleName := range ruleNames {
		content, readErr := assets.RuleFile(ruleName)
		if readErr != nil {
			return nil, readErr
		}
		if err := writeIfMissing(filepath.Join(rulesDir, ruleName), content); err != nil {
			return nil, err
		}
	}
	if err := writeIfMissing(filepath.Join(skillsDir, "vstate-explore", "SKILL.md"), []byte(vstateExploreSkill)); err != nil {
		return nil, err
	}
	if err := writeIfMissing(filepath.Join(skillsDir, "vstate-implement", "SKILL.md"), []byte(vstateImplementSkill)); err != nil {
		return nil, err
	}
	if err := writeIfMissing(filepath.Join(skillsDir, "vstate-validate", "SKILL.md"), []byte(vstateValidateSkill)); err != nil {
		return nil, err
	}
	return ruleNames, nil
}

func writeIfMissing(path string, content []byte) error {
	if _, err := os.Stat(path); err == nil {
		return nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return os.WriteFile(path, content, 0o644)
}

func ClearProject(targetDir string) error {
	if targetDir == "" {
		targetDir = "."
	}
	cfgPath := filepath.Join(targetDir, config.FileName)
	cfg, err := config.Load(cfgPath)
	if err != nil {
		return fmt.Errorf("failed to read %s in %s: %w", config.FileName, targetDir, err)
	}

	paths := []string{
		cfgPath,
		resolvePath(targetDir, cfg.Paths.InstructionsDir),
		resolvePath(targetDir, cfg.Paths.RulesDir),
		resolvePath(targetDir, cfg.Paths.SkillsDir),
	}
	if cfg.Storage.Backend == "local" {
		paths = append(paths, resolvePath(targetDir, cfg.Storage.Local.BaseDir))
	}

	for _, p := range paths {
		if err := os.RemoveAll(p); err != nil {
			return err
		}
	}

	fmt.Printf("vstate project cleared in %s\n", targetDir)
	fmt.Println("run `vstate init` to start again")
	return nil
}

const vstateExploreSkill = `---
name: vstate-explore
description: Explores vstate contexts, pending versions, and task history before implementation. Use when starting a new vstate task or when state is unclear.
---

# VState Explore

## Goal
Map current state before code changes.

## Execution
1. Launch an ` + "`explore`" + ` subagent to inspect ` + "`instructions/`" + ` and ` + "`state/tasks`" + `.
2. Return:
   - latest applied version per context
   - pending versions
   - possible conflicts
3. Do not edit files in this phase.
`

const vstateImplementSkill = `---
name: vstate-implement
description: Implements a vstate delta safely after exploration. Use when a task has a clear pending version and files to change.
---

# VState Implement

## Goal
Apply only one pending delta per context.

## Execution
1. Launch a ` + "`generalPurpose`" + ` subagent for implementation steps.
2. Keep scope limited to requested task/context.
3. Ensure append-only updates for state artifacts.
4. Return list of changed files and rationale.
`

const vstateValidateSkill = `---
name: vstate-validate
description: Validates vstate changes through commands and consistency checks. Use after implementing code or state updates.
---

# VState Validate

## Goal
Verify that code and state are consistent.

## Execution
1. Launch a ` + "`shell`" + ` subagent for tests/build/lint.
2. Confirm that task/state records match implemented delta.
3. Report failures with exact remediation suggestions.
`
