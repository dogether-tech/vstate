package config

import (
	"errors"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

const FileName = "vstate.yaml"

type Config struct {
	Version   int                    `yaml:"version"`
	Project   ProjectConfig          `yaml:"project"`
	Runtime   RuntimeConfig          `yaml:"runtime"`
	Paths     PathsConfig            `yaml:"paths"`
	Storage   StorageConfig          `yaml:"storage"`
	Skills    map[string]SkillConfig `yaml:"skills,omitempty"`
	Bootstrap BootstrapConfig        `yaml:"bootstrap"`
}

type SkillConfig struct {
	Enabled bool `yaml:"enabled"`
}

type ProjectConfig struct {
	Name  string                       `yaml:"name"`
	Stack map[string]map[string]string `yaml:"stack,omitempty"`
}

type RuntimeConfig struct {
	Provider string `yaml:"provider"`
	Model    string `yaml:"model"`
}

type PathsConfig struct {
	InstructionsDir string `yaml:"instructions_dir"`
	RulesDir        string `yaml:"rules_dir"`
	SkillsDir       string `yaml:"skills_dir"`
}

type StorageConfig struct {
	Backend string      `yaml:"backend"`
	Local   LocalConfig `yaml:"local"`
	S3      S3Config    `yaml:"s3"`
}

type LocalConfig struct {
	BaseDir string `yaml:"base_dir"`
}

type S3Config struct {
	Bucket    string `yaml:"bucket"`
	Prefix    string `yaml:"prefix"`
	Region    string `yaml:"region"`
	Endpoint  string `yaml:"endpoint"`
	PathStyle bool   `yaml:"path_style"`
}

type BootstrapConfig struct {
	RulesLocation       string   `yaml:"rules_location"`
	RulesReadOrder      []string `yaml:"rules_read_order"`
	ExecutionGuardrails []string `yaml:"execution_guardrails"`
}

func Default() Config {
	return Config{
		Version: 1,
		Project: ProjectConfig{
			Name: filepath.Base(mustGetwd()),
			Stack: map[string]map[string]string{
				"backend": {"language": "go", "path": "."},
			},
		},
		Runtime: RuntimeConfig{
			Provider: "cursor",
			Model:    "auto",
		},
		Paths: PathsConfig{
			InstructionsDir: ".vstate/instructions",
			RulesDir:        ".vstate/scripts/rules",
			SkillsDir:       ".vstate/scripts/skills",
		},
		Storage: StorageConfig{
			Backend: "local",
			Local: LocalConfig{
				BaseDir: ".vstate",
			},
		},
		Skills: map[string]SkillConfig{
			"vstate-explore":          {Enabled: true},
			"vstate-implement":        {Enabled: true},
			"vstate-validate":         {Enabled: true},
			"vstate-plan":             {Enabled: true},
			"vstate-docs":             {Enabled: true},
			"vstate-review":           {Enabled: true},
			"codenavi":                {Enabled: false},
			"coding-guidelines":       {Enabled: false},
			"confluence-assistant":    {Enabled: false},
			"docs-writer":             {Enabled: false},
			"gh-address-comments":     {Enabled: false},
			"jira-assistant":          {Enabled: false},
			"nestjs-modular-monolith": {Enabled: false},
			"react-native-expert":     {Enabled: false},
			"shopify-developer":       {Enabled: false},
			"tlc-spec-driven":         {Enabled: false},
		},
		Bootstrap: BootstrapConfig{
			RulesLocation:  ".vstate/scripts/rules",
			RulesReadOrder: []string{},
			ExecutionGuardrails: []string{
				"Apply only pending versions for the requested context.",
				"Keep history append-only in state/task artifacts.",
				"Validate changes with reproducible commands.",
			},
		},
	}
}

func Load(path string) (Config, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}

	cfg := Default()
	if err := yaml.Unmarshal(raw, &cfg); err != nil {
		return Config{}, err
	}

	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

func Save(path string, cfg Config) error {
	if err := cfg.Validate(); err != nil {
		return err
	}
	out, err := yaml.Marshal(cfg)
	if err != nil {
		return err
	}
	return os.WriteFile(path, out, 0o644)
}

func (c Config) Validate() error {
	if c.Version <= 0 {
		return errors.New("version must be greater than zero")
	}
	if c.Runtime.Provider == "" {
		return errors.New("runtime.provider cannot be empty")
	}
	if c.Runtime.Provider != "cursor" {
		return errors.New("invalid runtime.provider: use cursor")
	}
	if c.Runtime.Model == "" {
		return errors.New("runtime.model cannot be empty (use 'auto' for default)")
	}
	if c.Paths.InstructionsDir == "" {
		return errors.New("paths.instructions_dir cannot be empty")
	}
	if c.Paths.RulesDir == "" {
		return errors.New("paths.rules_dir cannot be empty")
	}
	if c.Paths.SkillsDir == "" {
		return errors.New("paths.skills_dir cannot be empty")
	}
	if c.Bootstrap.RulesLocation == "" {
		return errors.New("bootstrap.rules_location cannot be empty")
	}
	if len(c.Bootstrap.ExecutionGuardrails) == 0 {
		return errors.New("bootstrap.execution_guardrails cannot be empty")
	}

	switch c.Storage.Backend {
	case "local":
		if c.Storage.Local.BaseDir == "" {
			return errors.New("storage.local.base_dir cannot be empty")
		}
	case "s3":
		if c.Storage.S3.Bucket == "" {
			return errors.New("storage.s3.bucket cannot be empty")
		}
		if c.Storage.S3.Region == "" {
			return errors.New("storage.s3.region cannot be empty")
		}
	default:
		return errors.New("invalid storage.backend: use local or s3")
	}

	return nil
}

func (c Config) IsSkillEnabled(name string) bool {
	if c.Skills == nil {
		return true
	}
	sc, exists := c.Skills[name]
	if !exists {
		return true
	}
	return sc.Enabled
}

func mustGetwd() string {
	wd, err := os.Getwd()
	if err != nil {
		return "project"
	}
	return wd
}
