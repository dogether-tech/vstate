# vstate

Go CLI/framework to apply the **Versioned State** protocol with humans and LLM agents.

## Install

```bash
/bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/dogether-tech/vstate/main/install.sh)"
```

This detects your OS and architecture, downloads the latest release binary, and installs it to `/usr/local/bin`.

To update an existing installation to the latest release:

```bash
/bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/dogether-tech/vstate/main/update.sh)"
```

Or, if vstate is already installed:

```bash
vstate config update
```

To verify that all dependencies are installed:

```bash
vstate doctor
```

To automatically install missing dependencies:

```bash
vstate doctor install
```

## Quick commands

```bash
# Initialize in the current directory (local backend)
vstate init

# Clear an initialized vstate project
vstate clear project

# Initialize in another target directory
vstate init --target ../my-project
# shortcut
vstate init -t ../my-project

# Run with explicit task/context
vstate run --task TAREFA-001 --context core

# Run for another target project directory
vstate run --target ../my-project --task TAREFA-001 --context core
# shortcut
vstate run -t ../my-project --task TAREFA-001 --context core

# Run without task/context (autodiscovery via vstate.yaml)
vstate run

# Generate a commit message from staged changes and commit
vstate commit

# Preview the generated message without committing
vstate commit --dry-run
```

When `vstate init` runs, it creates:

- `vstate.yaml` at project root
- `instructions/` at project root
- `.vstate/scripts/rules/` with base vstate rules
- `.vstate/scripts/skills/` with base skills
- `.vstate/state/*` for local state storage

If the project is already initialized, `vstate init` returns an error and suggests:

```bash
vstate clear project --target <directory>
```

## Configuration file

`init` creates `vstate.yaml` (without leading dot) at project root.

Example:

```yaml
version: 1
project:
  name: my-project
runtime:
  provider: cursor
  model: auto
paths:
  instructions_dir: instructions
  rules_dir: .vstate/scripts/rules
  skills_dir: .vstate/scripts/skills
storage:
  backend: local
  local:
    base_dir: .vstate
  s3:
    bucket: ""
    prefix: ""
    region: ""
    endpoint: ""
    path_style: false
bootstrap:
  rules_location: .vstate/scripts/rules
  rules_read_order:
    - .vstate/scripts/rules/00_index.mdc
  execution_guardrails:
    - Apply only pending versions for the requested context.
    - Keep history append-only in state/task artifacts.
    - Validate changes with reproducible commands.
```

## Model selection

Set `runtime.model` in `vstate.yaml` to choose which model the Cursor agent uses:

- `auto` (default) — lets Cursor pick the model automatically.
- Any model name supported by `cursor agent --model`, e.g. `claude-4-sonnet`, `gpt-5`, `gemini-3-pro`.

Run `cursor agent --list-models` to see all available models.

## Storage backends

- `local` (default): creates structure under `.vstate/`
- `s3`: config is supported in `vstate.yaml` (read/write integration is the next step)

## Skills created by init

`init` creates base skills in `.vstate/scripts/skills/`:

- `vstate-explore`: state/context exploration with `explore` subagent
- `vstate-implement`: delta implementation with `generalPurpose` subagent
- `vstate-validate`: validation with `shell` subagent

## Rules templates

- Rule templates are versioned in `assets/rules/` (English and technology-agnostic).
- During `init`, they are copied to `paths.rules_dir` (default: `.vstate/scripts/rules`).
- Rule read order and guardrails are stored in `bootstrap.*` inside `vstate.yaml`.

## Runtime contexts

- Protocol context markdown files are stored in `assets/contexts/general/`.
- They are not copied during `init`.
- They are injected into the execution prompt only when `vstate run` executes.
- `run` also injects `vstate.yaml` bootstrap data (paths + guardrails).
- `--task` and `--context` are optional; when omitted, the agent follows `vstate.yaml`.
- `run` executes `cursor agent` directly with an auto-built prompt.

## Releasing

There are two release workflows:

### Dry Release (validate without publishing)

1. Open **Actions** → **Dry Release** → **Run workflow**.
2. In **"Use workflow from"**, select the branch that contains the code.
3. In **"Version bump type"**, choose `patch`, `minor`, or `major`.
4. Click **Run workflow**.

This runs all tests (`go test`, `go vet`, `doctor`), builds all binaries, and reports a summary — but **does not create a tag or publish a release**. Use it to validate before publishing.

### Complete Release (test + publish)

1. Open **Actions** → **Complete Release** → **Run workflow**.
2. In **"Use workflow from"**, select the branch that contains the code.
3. In **"Version bump type"**, choose `patch`, `minor`, or `major`.
4. Click **Run workflow**.

This first runs all tests. Only if tests pass, it computes the next version, creates the tag, builds binaries, and publishes a GitHub Release.

### Version bump rules

| Bump    | Before   | After    |
|---------|----------|----------|
| `patch` | `1.2.3`  | `1.2.4`  |
| `minor` | `1.2.3`  | `1.3.0`  |
| `major` | `1.2.3`  | `2.0.0`  |

If no previous tag exists, the first release starts at `0.0.1` (patch), `0.1.0` (minor), or `1.0.0` (major).
