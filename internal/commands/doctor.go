package commands

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"

	"github.com/dogether-tech/vstate/internal/llm"
	"github.com/dogether-tech/vstate/internal/ui"
)

const docsBaseURL = "https://github.com/dogether-tech/vstate/blob/main/docs"

type dependency struct {
	Name       string
	Binary     string
	VersionArg string
	DocFile    string
	Installers []installer
	PostCheck  func(autoInstall bool) error
	AgentOnly  bool
}

type installer struct {
	OS      string // "darwin", "linux", or "" for any
	Command string
	Args    []string
}

func allDeps() []dependency {
	return []dependency{
		{
			Name:       "Git",
			Binary:     "git",
			VersionArg: "--version",
			DocFile:    "install-git.md",
			Installers: []installer{
				{OS: "darwin", Command: "brew", Args: []string{"install", "git"}},
				{OS: "linux", Command: "sudo", Args: []string{"apt", "install", "-y", "git"}},
			},
		},
		{
			Name:       "Cursor",
			Binary:     "cursor",
			VersionArg: "--version",
			DocFile:    "install-cursor.md",
			Installers: []installer{
				{OS: "darwin", Command: "brew", Args: []string{"install", "--cask", "cursor"}},
			},
		},
		{
			Name:       "Ollama",
			Binary:     "ollama",
			VersionArg: "--version",
			DocFile:    "install-ollama.md",
			Installers: []installer{
				{OS: "darwin", Command: "brew", Args: []string{"install", "ollama"}},
				{OS: "linux", Command: "bash", Args: []string{"-c", "curl -fsSL https://ollama.com/install.sh | sudo sh"}},
			},
			PostCheck: ollamaPostCheck,
			AgentOnly: true,
		},
	}
}

func Doctor(includeAgent bool) error {
	return runDoctor(false, includeAgent)
}

func DoctorInstall(includeAgent bool) error {
	return runDoctor(true, includeAgent)
}

func runDoctor(autoInstall, includeAgent bool) error {
	deps := allDeps()

	if autoInstall {
		fmt.Println("vstate doctor install")
		fmt.Println("=====================")
	} else {
		fmt.Println("vstate doctor")
		fmt.Println("=============")
	}

	var coreDeps, agentDeps []dependency
	for _, d := range deps {
		if d.AgentOnly {
			agentDeps = append(agentDeps, d)
		} else {
			coreDeps = append(coreDeps, d)
		}
	}

	fmt.Println()
	fmt.Println("Core:")
	missing := checkDeps(coreDeps, autoInstall)

	fmt.Println()
	fmt.Println("Agent (local LLM):")
	if includeAgent {
		missing += checkDeps(agentDeps, autoInstall)
	} else {
		for _, dep := range agentDeps {
			ver, err := detectVersion(dep.Binary, dep.VersionArg)
			if err == nil && ver != "" {
				fmt.Printf("  ✓ %s: %s\n", dep.Name, ver)
				if dep.PostCheck != nil {
					dep.PostCheck(false)
				}
			} else {
				fmt.Printf("  - %s: not installed (optional)\n", dep.Name)
			}
		}
		if autoInstall {
			fmt.Println()
			fmt.Println("  To install agent dependencies, use: vstate doctor install --agent")
		} else {
			fmt.Println()
			fmt.Println("  To install agent dependencies, run: vstate doctor install --agent")
		}
	}

	fmt.Println()
	if missing == 0 {
		fmt.Println("All dependencies are installed. vstate is ready.")
		return nil
	}

	msg := fmt.Sprintf("%d dependency(ies) missing. Install them and run 'vstate doctor' again.", missing)
	fmt.Println(msg)
	return errors.New(msg)
}

func checkDeps(deps []dependency, autoInstall bool) int {
	missing := 0
	for _, dep := range deps {
		ver, err := detectVersion(dep.Binary, dep.VersionArg)
		if err == nil && ver != "" {
			fmt.Printf("  ✓ %s: %s\n", dep.Name, ver)
		} else {
			fmt.Printf("  ✗ %s: not found\n", dep.Name)
			missing++

			if !autoInstall {
				docURL := fmt.Sprintf("%s/%s", docsBaseURL, dep.DocFile)
				fmt.Printf("    → Install manually or run 'vstate doctor install'\n")
				fmt.Printf("    → Guide: %s\n", docURL)
				continue
			}

			if tryInstall(dep) {
				ver2, err2 := detectVersion(dep.Binary, dep.VersionArg)
				if err2 == nil && ver2 != "" {
					fmt.Printf("    ✓ Installed successfully: %s\n", ver2)
					missing--
				} else {
					docURL := fmt.Sprintf("%s/%s", docsBaseURL, dep.DocFile)
					fmt.Printf("    ✗ Auto-install failed. See: %s\n", docURL)
					continue
				}
			} else {
				docURL := fmt.Sprintf("%s/%s", docsBaseURL, dep.DocFile)
				fmt.Printf("    ✗ Auto-install failed. See: %s\n", docURL)
				continue
			}
		}

		if dep.PostCheck != nil {
			if postErr := dep.PostCheck(autoInstall); postErr != nil {
				missing++
			}
		}
	}
	return missing
}

func detectVersion(binary, versionArg string) (string, error) {
	path, err := exec.LookPath(binary)
	if err != nil {
		return "", err
	}

	out, err := exec.Command(path, versionArg).CombinedOutput()
	if err != nil {
		return "", err
	}

	ver := cleanVersionOutput(string(out))
	if ver == "" {
		return "", fmt.Errorf("empty version output")
	}
	return ver, nil
}

func cleanVersionOutput(raw string) string {
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		lower := strings.ToLower(line)
		if strings.HasPrefix(lower, "warning") {
			continue
		}
		return line
	}
	return strings.TrimSpace(raw)
}

func tryInstall(dep dependency) bool {
	osName := runtime.GOOS

	for _, inst := range dep.Installers {
		if inst.OS != "" && inst.OS != osName {
			continue
		}

		if _, err := exec.LookPath(inst.Command); err != nil {
			continue
		}

		label := fmt.Sprintf("Installing %s...", dep.Name)
		installErr := ui.RunWithSpinner(label, func() error {
			cmd := exec.Command(inst.Command, inst.Args...)
			cmd.Stdin = os.Stdin
			return cmd.Run()
		})

		if installErr == nil {
			return true
		}

		if !needsSudo(inst) {
			sudoLabel := fmt.Sprintf("Installing %s (with sudo)...", dep.Name)
			sudoErr := ui.RunWithSpinner(sudoLabel, func() error {
				sudoArgs := append([]string{inst.Command}, inst.Args...)
				cmd := exec.Command("sudo", sudoArgs...)
				cmd.Stdin = os.Stdin
				return cmd.Run()
			})
			if sudoErr == nil {
				return true
			}
		}
	}

	return false
}

func needsSudo(inst installer) bool {
	return inst.Command == "sudo" || (len(inst.Args) > 0 && inst.Args[0] == "sudo")
}

func ollamaPostCheck(autoInstall bool) error {
	model := defaultModel
	client := llm.NewClient("", model)

	hasModel, err := client.HasModel(model)
	if err != nil {
		if !client.IsReachable() {
			if !autoInstall {
				fmt.Printf("    ✗ Ollama is not running. Start with: ollama serve\n")
				return fmt.Errorf("ollama not running")
			}
			if startErr := startOllama(); startErr != nil {
				fmt.Printf("    ✗ Could not start Ollama: %v\n", startErr)
				return startErr
			}
			hasModel, err = client.HasModel(model)
			if err != nil {
				fmt.Printf("    ✗ Could not check model: %v\n", err)
				return err
			}
		} else {
			fmt.Printf("    ✗ Could not check model: %v\n", err)
			return err
		}
	}

	if hasModel {
		fmt.Printf("  ✓ Model: %s\n", model)
		return nil
	}

	if !autoInstall {
		fmt.Printf("    ✗ Model %s not found. Pull with: ollama pull %s\n", model, model)
		return fmt.Errorf("model not found")
	}

	if pullErr := pullModel(model); pullErr != nil {
		fmt.Printf("    ✗ Failed to pull model %s: %v\n", model, pullErr)
		return pullErr
	}

	fmt.Printf("  ✓ Model: %s\n", model)
	return nil
}
