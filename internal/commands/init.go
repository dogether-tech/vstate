package commands

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/dogether-tech/vstate/internal/config"
)

type InitOptions struct {
	Backend   string
	BaseDir   string
	Bucket    string
	Prefix    string
	Region    string
	Endpoint  string
	PathStyle bool
	Provider  string
	Mode      string
	Force     bool
}

func Init(opts InitOptions) error {
	cfgPath := filepath.Join(".", config.FileName)
	if !opts.Force {
		if _, err := os.Stat(cfgPath); err == nil {
			return fmt.Errorf("%s ja existe. use --force para sobrescrever", config.FileName)
		}
	}

	cfg := config.Default()
	cfg.Runtime.Provider = opts.Provider
	cfg.Runtime.Mode = opts.Mode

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
		return errors.New("backend invalido: use local ou s3")
	}

	if err := config.Save(cfgPath, cfg); err != nil {
		return err
	}

	if cfg.Storage.Backend == "local" {
		if err := bootstrapLocalState(cfg.Storage.Local.BaseDir); err != nil {
			return err
		}
	}

	fmt.Printf("vstate inicializado com sucesso (%s)\n", cfg.Storage.Backend)
	fmt.Printf("config: %s\n", cfgPath)
	return nil
}

func bootstrapLocalState(baseDir string) error {
	dirs := []string{
		filepath.Join(baseDir, "instructions"),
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
