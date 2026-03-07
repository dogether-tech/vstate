# VState State Write Contract

## Objective

Define exactly how the agent must write state data with low ambiguity and low token usage.

## Mandatory files

- `.vstate/state/last`
- `.vstate/state/changes/<mirrored_path>.md`

## Write rules

1. Update only the current context entry in `.vstate/state/last`.
2. Append new entries to `.vstate/state/changes/*`. Never rewrite or delete old entries.
3. Use deterministic, compact text. Avoid verbose narratives.
4. Register only what changed in the current execution.

## `.vstate/state/last` line format

```text
<context_path> => <latest_applied_version>
```

Example:

```text
instructions/core.md => v2.4
```

## `.vstate/state/changes` entry format

```md
## vX.Y (applied)

- Objective:
- Files changed:
  - `path/to/file.ext`
- Expected behavior:
- Validation:
  - command or test evidence
- Notes:
```

## Strict constraints

- Never infer from old chat memory.
- Never depend on historical versions unless required to resolve the immediate delta.
- Always write state based on the **current state snapshot**.
