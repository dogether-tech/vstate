package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/dogether-tech/vstate/internal/commands"
)

// Set at build time via -ldflags "-X main.version=..."
var version = "dev"

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "init":
		if err := runInit(os.Args[2:]); err != nil {
			exitWithError(err)
		}
	case "config":
		if err := runConfig(os.Args[2:]); err != nil {
			exitWithError(err)
		}
	case "clear":
		if err := runClear(os.Args[2:]); err != nil {
			exitWithError(err)
		}
	case "run":
		if err := runRun(os.Args[2:]); err != nil {
			exitWithError(err)
		}
	case "agent":
		if err := runAgent(os.Args[2:]); err != nil {
			exitWithError(err)
		}
	case "commit":
		if err := runCommit(os.Args[2:]); err != nil {
			exitWithError(err)
		}
	case "install":
		if err := runInstall(os.Args[2:]); err != nil {
			exitWithError(err)
		}
	case "list":
		if err := runList(os.Args[2:]); err != nil {
			exitWithError(err)
		}
	case "remove":
		if err := runRemove(os.Args[2:]); err != nil {
			exitWithError(err)
		}
	case "doctor":
		if err := runDoctor(os.Args[2:]); err != nil {
			exitWithError(err)
		}
	case "version", "--version", "-v":
		fmt.Printf("vstate %s\n", version)
	case "help", "--help", "-h":
		printUsage()
	default:
		exitWithError(fmt.Errorf("unknown command: %s", os.Args[1]))
	}
}

func runInit(args []string) error {
	fs := flag.NewFlagSet("init", flag.ContinueOnError)
	var opts commands.InitOptions
	fs.StringVar(&opts.Backend, "backend", "local", "Storage backend: local|s3")
	fs.StringVar(&opts.Target, "target", ".", "Target directory where the vstate project will be created")
	fs.StringVar(&opts.Target, "t", ".", "Shortcut for --target")
	fs.StringVar(&opts.BaseDir, "base-dir", ".vstate", "Base directory for local backend")
	fs.StringVar(&opts.Bucket, "bucket", "", "Bucket S3")
	fs.StringVar(&opts.Prefix, "prefix", "", "S3 prefix")
	fs.StringVar(&opts.Region, "region", "", "S3 region")
	fs.StringVar(&opts.Endpoint, "endpoint", "", "Optional S3 endpoint")
	fs.BoolVar(&opts.PathStyle, "path-style", false, "Force path-style for S3-compatible providers")
	fs.StringVar(&opts.Provider, "provider", "cursor", "Runtime provider: cursor")
	fs.StringVar(&opts.InstructionsDir, "instructions-dir", ".vstate/instructions", "Instructions directory")
	fs.StringVar(&opts.RulesDir, "rules-dir", ".vstate/scripts/rules", "Agent rules directory")
	fs.StringVar(&opts.SkillsDir, "skills-dir", ".vstate/scripts/skills", "Agent skills directory")
	fs.BoolVar(&opts.Force, "force", false, "Overwrite existing vstate.yaml")

	if err := fs.Parse(args); err != nil {
		return err
	}
	return commands.Init(opts)
}

func runRun(args []string) error {
	fs := flag.NewFlagSet("run", flag.ContinueOnError)
	var opts commands.RunOptions
	fs.StringVar(&opts.Target, "target", ".", "Target directory of the vstate project")
	fs.StringVar(&opts.Target, "t", ".", "Shortcut for --target")
	fs.StringVar(&opts.TaskID, "task", "", "Task ID (optional, e.g., TAREFA-001)")
	fs.StringVar(&opts.Context, "context", "", "Target context (optional, e.g., core)")
	fs.BoolVar(&opts.DryRun, "dry-run", false, "Do not execute, only print the plan")

	if err := fs.Parse(args); err != nil {
		return err
	}
	return commands.Run(opts)
}

func runClear(args []string) error {
	if len(args) == 0 || args[0] != "project" {
		return errors.New("usage: vstate clear project [--target <dir>]")
	}
	fs := flag.NewFlagSet("clear project", flag.ContinueOnError)
	target := fs.String("target", ".", "Target directory of the vstate project")
	fs.StringVar(target, "t", ".", "Shortcut for --target")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	return commands.ClearProject(*target)
}

func runConfig(args []string) error {
	if len(args) == 0 {
		return errors.New("usage: vstate config update")
	}
	switch args[0] {
	case "update":
		return commands.ConfigUpdate(version)
	default:
		return fmt.Errorf("unknown config subcommand: %s (available: update)", args[0])
	}
}

func runCommit(args []string) error {
	fs := flag.NewFlagSet("commit", flag.ContinueOnError)
	dryRun := fs.Bool("dry-run", false, "Only show the proposed message without committing")
	if err := fs.Parse(args); err != nil {
		return err
	}
	return commands.Commit(*dryRun)
}

func runInstall(args []string) error {
	if len(args) < 2 {
		return errors.New("usage: vstate install skill <name-or-path> | vstate install rule <name-or-path>")
	}
	kind := args[0]
	source := args[1]
	fs := flag.NewFlagSet("install", flag.ContinueOnError)
	target := fs.String("target", ".", "Target directory of the vstate project")
	fs.StringVar(target, "t", ".", "Shortcut for --target")
	if err := fs.Parse(args[2:]); err != nil {
		return err
	}
	switch kind {
	case "skill":
		return commands.InstallSkill(source, *target)
	case "rule":
		return commands.InstallRule(source, *target)
	default:
		return fmt.Errorf("unknown install type: %s (available: skill, rule)", kind)
	}
}

func runList(args []string) error {
	if len(args) == 0 {
		return errors.New("usage: vstate list skill|rule [--installed] [--target <dir>]")
	}
	kind := args[0]
	fs := flag.NewFlagSet("list", flag.ContinueOnError)
	target := fs.String("target", ".", "Target directory of the vstate project")
	fs.StringVar(target, "t", ".", "Shortcut for --target")
	installed := fs.Bool("installed", false, "Show only installed items")
	fs.BoolVar(installed, "i", false, "Shortcut for --installed")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	switch kind {
	case "skill", "skills":
		return commands.ListSkills(*target, *installed)
	case "rule", "rules":
		return commands.ListRules(*target, *installed)
	default:
		return fmt.Errorf("unknown list type: %s (available: skill, rule)", kind)
	}
}

func runRemove(args []string) error {
	if len(args) < 2 {
		return errors.New("usage: vstate remove skill <name> | vstate remove rule <name>")
	}
	kind := args[0]
	name := args[1]
	fs := flag.NewFlagSet("remove", flag.ContinueOnError)
	target := fs.String("target", ".", "Target directory of the vstate project")
	fs.StringVar(target, "t", ".", "Shortcut for --target")
	if err := fs.Parse(args[2:]); err != nil {
		return err
	}
	switch kind {
	case "skill":
		return commands.RemoveSkill(name, *target)
	case "rule":
		return commands.RemoveRule(name, *target)
	default:
		return fmt.Errorf("unknown remove type: %s (available: skill, rule)", kind)
	}
}

func runAgent(args []string) error {
	fs := flag.NewFlagSet("agent", flag.ContinueOnError)
	var opts commands.AgentOptions
	fs.StringVar(&opts.Files, "files", "", "Comma-separated file paths to include as context")
	fs.BoolVar(&opts.Git, "git", false, "Use git-changed files as context")
	fs.BoolVar(&opts.Instructions, "instructions", false, "Use vstate instruction files as context")
	fs.StringVar(&opts.Model, "model", "", "LLM model name (default: deepseek-r1:32b)")
	fs.StringVar(&opts.Endpoint, "endpoint", "", "LLM endpoint URL (default: http://localhost:11434)")
	fs.BoolVar(&opts.DryRun, "dry-run", false, "Show prompt without executing")
	fs.BoolVar(&opts.Yes, "yes", false, "Skip confirmation prompt")
	fs.BoolVar(&opts.Yes, "y", false, "Shortcut for --yes")

	if err := fs.Parse(args); err != nil {
		return err
	}

	userRequest := strings.Join(fs.Args(), " ")
	return commands.Agent(opts, userRequest)
}

func runDoctor(args []string) error {
	includeAgent := false
	install := false
	for _, a := range args {
		switch a {
		case "install":
			install = true
		case "--agent":
			includeAgent = true
		}
	}
	if install {
		return commands.DoctorInstall(includeAgent)
	}
	return commands.Doctor(includeAgent)
}

func printUsage() {
	fmt.Println(`  _`)
	fmt.Println(` | | vstate[]`)
	fmt.Println(`_| |  `)
	fmt.Println(``)
	fmt.Printf("[vstate] Versioned State Protocol  %s\n", version)
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  vstate init [flags]              Initialize a new vstate project")
	fmt.Println("  vstate run [flags]               Run the agent with vstate protocol")
	fmt.Println("  vstate agent [flags] \"<prompt>\"   Run local LLM agent (SEARCH/REPLACE)")
	fmt.Println("  vstate commit [--dry-run]        Generate commit message from staged changes")
	fmt.Println("  vstate clear project [flags]     Clear an initialized project")
	fmt.Println()
	fmt.Println("Skills & Rules:")
	fmt.Println("  vstate install skill <name|path> Install a skill from catalog or path")
	fmt.Println("  vstate install rule <name|path>  Install a rule from catalog or path")
	fmt.Println("  vstate list skill [-i]           List available skills")
	fmt.Println("  vstate list rule [-i]            List available rules")
	fmt.Println("  vstate remove skill <name>       Remove an installed skill")
	fmt.Println("  vstate remove rule <name>        Remove an installed rule")
	fmt.Println()
	fmt.Println("Maintenance:")
	fmt.Println("  vstate config update             Update vstate to the latest version")
	fmt.Println("  vstate doctor                    Check dependencies")
	fmt.Println("  vstate doctor install             Auto-install core dependencies")
	fmt.Println("  vstate doctor install --agent     Also install agent deps (Ollama + model)")
	fmt.Println("  vstate version                   Show version")
}

func exitWithError(err error) {
	fmt.Fprintf(os.Stderr, "error: %v\n", err)
	os.Exit(1)
}
