# VState Minimal Context Policy

## Core rule

The agent must prioritize **current state** over historical reconstruction.

## Non-negotiable behavior

1. Start from `.vstate/state/last` as the authoritative checkpoint.
2. Read only the mirrored `.vstate/state/changes` file for the target context when needed.
3. Do not scan older versions unless they are strictly required to compute the pending delta.
4. Ignore unrelated historical entries to minimize token usage.

## Why this policy exists

- Reduce context window pressure.
- Prevent regressions caused by over-reading old history.
- Keep execution deterministic and reproducible.

## Decision policy

- If `state/last` provides the latest version, proceed from that version only.
- If conflict exists between `state/last` and mirrored changes, stop and request clarification.
- If no conflict exists, apply only the next pending versions.

## Agent prompt guideline

Use this instruction in execution prompts:

```text
Use minimal context mode: read current state first and avoid loading historical versions unless strictly required for the current delta.
```
