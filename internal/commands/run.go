package commands

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/dogether-tech/vstate/internal/config"
)

type RunOptions struct {
	TaskID  string
	Context string
	DryRun  bool
}

func Run(opts RunOptions) error {
	cfg, err := config.Load(config.FileName)
	if err != nil {
		return fmt.Errorf("falha ao ler %s: %w", config.FileName, err)
	}

	switch cfg.Storage.Backend {
	case "local":
		if err := ensureLocalReady(cfg.Storage.Local.BaseDir); err != nil {
			return err
		}
	case "s3":
		// Neste primeiro bootstrap, validamos apenas a configuracao.
		// A integracao real com S3 sera feita no provider de storage.
	default:
		return fmt.Errorf("backend nao suportado: %s", cfg.Storage.Backend)
	}

	prompt := buildPrompt(cfg, opts)

	fmt.Printf("provider: %s\n", cfg.Runtime.Provider)
	fmt.Printf("mode: %s\n", cfg.Runtime.Mode)
	fmt.Printf("task: %s\n", opts.TaskID)
	fmt.Printf("context: %s\n\n", opts.Context)

	if opts.DryRun {
		fmt.Println("dry-run ativo: nenhum agente foi acionado.")
		fmt.Println("")
	}

	fmt.Println("PROMPT GERADO:")
	fmt.Println("-------------")
	fmt.Println(prompt)
	fmt.Println("-------------")

	if cfg.Runtime.Provider == "cursor" && cfg.Runtime.Mode == "interactive" {
		fmt.Println("")
		fmt.Println("Dica: cole o prompt acima no chat do Cursor em modo Agent.")
	}

	return nil
}

func ensureLocalReady(baseDir string) error {
	required := []string{
		filepath.Join(baseDir, "instructions"),
		filepath.Join(baseDir, "state", "tasks"),
	}
	for _, p := range required {
		if _, err := os.Stat(p); err != nil {
			return fmt.Errorf("estrutura local ausente: %s (rode `vstate init`)", p)
		}
	}
	return nil
}

func buildPrompt(cfg config.Config, opts RunOptions) string {
	return fmt.Sprintf(
		`Voce e um Agente VState.
Projeto: %s
Task: %s
Contexto: %s

Regras:
1) Ler estado antes de executar.
2) Aplicar somente deltas de versao pendentes.
3) Nao apagar historico, apenas append.
4) Registrar resultado em state/tasks.
`,
		cfg.Project.Name,
		opts.TaskID,
		opts.Context,
	)
}
