package commands

import (
	"errors"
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
	}
}

func Doctor() error {
	return runDoctor(false)
}

func DoctorInstall() error {
	return runDoctor(true)
}

func runDoctor(autoInstall bool) error {
	deps := allDeps()

	if autoInstall {
		fmt.Println("vstate doctor install")
		fmt.Println("=====================")
	} else {
		fmt.Println("vstate doctor")
		fmt.Println("=============")
	}
	fmt.Println()

	missing := 0

	for i, dep := range deps {
		ver, err := detectVersion(dep.Binary, dep.VersionArg)
		if err == nil && ver != "" {
			fmt.Printf("  ✓ %s: %s\n", dep.Name, ver)
			continue
		}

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
				continue
			}
		}

		docURL := fmt.Sprintf("%s/%s", docsBaseURL, deps[i].DocFile)
		fmt.Printf("    ✗ Auto-install failed. See: %s\n", docURL)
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

		fmt.Printf("    → Installing: %s %s\n", inst.Command, strings.Join(inst.Args, " "))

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
