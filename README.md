# vstate

Go CLI/framework to apply the **Versioned State** protocol with humans and LLM agents.

## Quick commands

```bash
# Initialize in the current directory (local backend)
go run ./cmd/vstate init

# Clear an initialized vstate project
go run ./cmd/vstate clear project

# Initialize in another target directory
go run ./cmd/vstate init --target ../my-project
# shortcut
go run ./cmd/vstate init -t ../my-project

# Run with explicit task/context
go run ./cmd/vstate run --task TAREFA-001 --context core

# Run for another target project directory
go run ./cmd/vstate run --target ../my-project --task TAREFA-001 --context core
# shortcut
go run ./cmd/vstate run -t ../my-project --task TAREFA-001 --context core

# Run without task/context (autodiscovery via vstate.yaml)
go run ./cmd/vstate run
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

The release workflow always builds from branch **main**. Ensure **main** on GitHub contains the CLI (`cmd/vstate`, `go.mod`, etc.) before running a release.

**Before your first release** (if the code is on another branch, e.g. `feature/first`):

```bash
git checkout main
git pull origin main
git merge feature/first
git push origin main
```

Then run a release (option 1 or 2 below).

---

To create a new release, choose a version (e.g. `1.0.0`). The tag and GitHub Action will build binaries and publish a GitHub Release.

**Option 1 – from the repo (interactive script):**

```bash
./scripts/release.sh
```

You’ll be prompted for the version; the script creates the `v<version>` tag and pushes it. The [Release workflow](.github/workflows/release.yml) runs on tag push and publishes the release with binaries.

**Option 2 – from GitHub:**

1. Open **Actions** → **Release** → **Run workflow**.
2. Enter the version (e.g. `1.0.0`) in **Version to release**.
3. **Branch to build from** is optional: it defaults to `feature/first` so the release works before code is on main; switch to `main` after merging.
4. Run the workflow.
