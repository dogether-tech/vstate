package commands

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/dogether-tech/vstate/assets"
	"github.com/dogether-tech/vstate/internal/config"
)

func InstallSkill(source, targetDir string) error {
	if targetDir == "" {
		targetDir = "."
	}

	cfgPath := filepath.Join(targetDir, config.FileName)
	cfg, err := config.Load(cfgPath)
	if err != nil {
		return fmt.Errorf("failed to read %s: %w (run 'vstate init' first)", cfgPath, err)
	}

	skillsDir := resolvePath(targetDir, cfg.Paths.SkillsDir)

	if isLocalPath(source) {
		return installSkillFromPath(source, skillsDir, cfgPath, cfg)
	}

	return installSkillFromAssets(source, skillsDir, cfgPath, cfg)
}

func installSkillFromAssets(skillName, skillsDir, cfgPath string, cfg config.Config) error {
	available, err := assets.SkillNames()
	if err != nil {
		return fmt.Errorf("failed to list available skills: %w", err)
	}

	found := false
	for _, s := range available {
		if s == skillName {
			found = true
			break
		}
	}
	if !found {
		fmt.Println("Available skills:")
		for _, s := range available {
			fmt.Printf("  - %s\n", s)
		}
		return fmt.Errorf("skill %q not found in built-in catalog", skillName)
	}

	if cfg.IsSkillEnabled(skillName) {
		skillDir := filepath.Join(skillsDir, skillName)
		if _, statErr := os.Stat(filepath.Join(skillDir, "SKILL.md")); statErr == nil {
			fmt.Printf("Skill %q is already installed and enabled.\n", skillName)
			return nil
		}
	}

	files, err := assets.SkillFiles(skillName)
	if err != nil {
		return fmt.Errorf("failed to read skill files: %w", err)
	}

	for relPath, content := range files {
		dest := filepath.Join(skillsDir, skillName, relPath)
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(dest, content, 0o644); err != nil {
			return err
		}
	}

	enableSkill(skillName, cfgPath, cfg)

	fmt.Printf("Skill %q installed successfully (%d files).\n", skillName, len(files))
	fmt.Printf("  location: %s\n", filepath.Join(skillsDir, skillName))
	fmt.Printf("  enabled: true\n")
	return nil
}

func installSkillFromPath(source, skillsDir, cfgPath string, cfg config.Config) error {
	info, err := os.Stat(source)
	if err != nil {
		return fmt.Errorf("path not found: %w", err)
	}

	var skillName string
	var srcDir string

	if info.IsDir() {
		skillName = filepath.Base(source)
		srcDir = source
	} else {
		skillName = stripExt(filepath.Base(source))
		srcDir = ""
	}

	destDir := filepath.Join(skillsDir, skillName)
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return err
	}

	count := 0
	if srcDir != "" {
		err = filepath.WalkDir(srcDir, func(path string, d fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if d.IsDir() {
				return nil
			}
			rel, relErr := filepath.Rel(srcDir, path)
			if relErr != nil {
				return relErr
			}
			dest := filepath.Join(destDir, rel)
			if mkErr := os.MkdirAll(filepath.Dir(dest), 0o755); mkErr != nil {
				return mkErr
			}
			content, readErr := os.ReadFile(path)
			if readErr != nil {
				return readErr
			}
			if writeErr := os.WriteFile(dest, content, 0o644); writeErr != nil {
				return writeErr
			}
			fmt.Printf("  + %s\n", rel)
			count++
			return nil
		})
		if err != nil {
			return err
		}
	} else {
		content, readErr := os.ReadFile(source)
		if readErr != nil {
			return fmt.Errorf("failed to read %s: %w", source, readErr)
		}
		dest := filepath.Join(destDir, "SKILL.md")
		if err := os.WriteFile(dest, content, 0o644); err != nil {
			return err
		}
		fmt.Printf("  + SKILL.md\n")
		count = 1
	}

	enableSkill(skillName, cfgPath, cfg)

	fmt.Printf("Skill %q installed from %s (%d files).\n", skillName, source, count)
	fmt.Printf("  location: %s\n", destDir)
	fmt.Printf("  enabled: true\n")
	return nil
}

func enableSkill(skillName, cfgPath string, cfg config.Config) {
	if cfg.Skills == nil {
		cfg.Skills = make(map[string]config.SkillConfig)
	}
	cfg.Skills[skillName] = config.SkillConfig{Enabled: true}
	_ = config.Save(cfgPath, cfg)
}

func stripExt(name string) string {
	ext := filepath.Ext(name)
	if ext != "" {
		return name[:len(name)-len(ext)]
	}
	return name
}
