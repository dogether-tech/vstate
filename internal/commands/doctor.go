package commands

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

const docsBaseURL = "https://github.com/dogether-tech/vstate/blob/main/docs"

type dependency struct {
	Name       string
	Binary     string
	VersionArg string
	DocFile    string
	Installers []installer
}

type installer struct {
	OS      string // "darwin", "linux", or "" for any
	Command string
	Args    []string
}

func Doctor() error {
	deps := []dependency{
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
	}

	fmt.Println("vstate doctor")
	fmt.Println("=============")
	fmt.Println()

	allOK := true

	for _, dep := range deps {
		ver, err := detectVersion(dep.Binary, dep.VersionArg)
		if err == nil && ver != "" {
			fmt.Printf("  ✓ %s: %s\n", dep.Name, ver)
			continue
		}

		fmt.Printf("  ✗ %s: not found\n", dep.Name)
		allOK = false

		if tryInstall(dep) {
			ver2, err2 := detectVersion(dep.Binary, dep.VersionArg)
			if err2 == nil && ver2 != "" {
				fmt.Printf("    ✓ Installed successfully: %s\n", ver2)
				continue
			}
		}

		docURL := fmt.Sprintf("%s/%s", docsBaseURL, dep.DocFile)
		fmt.Printf("    → Could not auto-install. See: %s\n", docURL)
	}

	fmt.Println()
	if allOK {
		fmt.Println("All dependencies are installed. vstate is ready.")
	} else {
		fmt.Println("Some dependencies are missing. Install them and run 'vstate doctor' again.")
	}

	return nil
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

	ver := strings.TrimSpace(string(out))
	if idx := strings.IndexByte(ver, '\n'); idx > 0 {
		ver = ver[:idx]
	}
	return ver, nil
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

		fmt.Printf("    → Trying: %s %s\n", inst.Command, strings.Join(inst.Args, " "))

		cmd := exec.Command(inst.Command, inst.Args...)
		cmd.Stdin = os.Stdin
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		if err := cmd.Run(); err == nil {
			return true
		}
	}

	return false
}
