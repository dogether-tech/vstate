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
		cfg,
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

func bootstrapWorkspaceAssets(cfg config.Config, instructionsDir, rulesDir, skillsDir string) ([]string, error) {
	dirs := []string{instructionsDir, rulesDir, skillsDir}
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

	skillNames, err := assets.SkillNames()
	if err != nil {
		return nil, err
	}
	for _, skillName := range skillNames {
		if !cfg.IsSkillEnabled(skillName) {
			continue
		}
		files, readErr := assets.SkillFiles(skillName)
		if readErr != nil {
			return nil, readErr
		}
		for relPath, content := range files {
			dest := filepath.Join(skillsDir, skillName, relPath)
			if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
				return nil, err
			}
			if err := writeIfMissing(dest, content); err != nil {
				return nil, err
			}
		}
	}

	if err := writeIfMissing(filepath.Join(instructionsDir, "core.md"), []byte(coreInstructionTemplate)); err != nil {
		return nil, err
	}

	return ruleNames, nil
}

const coreInstructionTemplate = `# Core Instructions

Describe the core architecture and design principles of this project.

## Architecture

- Apply Domain-Driven Design (DDD) principles
- Keep bounded contexts well-defined
- Separate domain logic from infrastructure concerns

## Conventions

- Write clean, idiomatic code for each stack language
- Prefer composition over inheritance
- Keep functions small and focused

## Constraints

- All public APIs must have tests
- No business logic in controllers/handlers
`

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

