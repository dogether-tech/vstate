# VState Operational Workflow

## Short Flow (for the agent)

1. Read `.vstate/state/last` and, if it exists, the mirrored record under `.vstate/state/changes` for the target path.
2. Identify the latest applied version for the context.
3. Apply **only** patterns with a higher version than the recorded one.
4. Update `.vstate/state/last`.
5. Create or update the corresponding mirrored changelog in `.vstate/state/changes`.

## Minimal context enforcement

- Do **not** traverse old versions by default.
- Use only the current state snapshot as the starting point.
- Read older history only when strictly required to resolve the current delta.
- This rule is mandatory to reduce context usage and improve determinism.

## Logs and reasoning

- All reasoning and execution flow should be logged in `.vstate/logs/`.
- Use one log file per interaction.
- Keep entries organized by version.
- Save logs in Markdown format.

## Files to read in strict order

Read only the files below, in this exact order:

1. `vstate.yaml`
2. Context-specific instruction files from `paths.instructions_dir`.
