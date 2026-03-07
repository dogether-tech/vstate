<!-- .cursor: EXECUTE -->

# !!!DO NOT CHANGE THIS FILE!!!

# Bootstrap - Change Control by State

## Concept

Bootstrap defines **how to register and respect what has already been applied** in the project.
Every change must be versioned and mirrored in state so that:

1. **Nothing is applied twice** - always read state before execution.
2. **History is traceable** - each change is recorded in a consistent changelog format.
3. **Instructions are additive** - new patterns (`v1.1`, `v1.2`) extend history and never rewrite past versions.

---

## IA Status (state checkpoint)

| Field | Value | Description |
|-------|--------|-------------|
| **path** | `.vstate/state/last` | Single state file that points to the latest applied version by context. |

**Rule:** Before applying any pattern, the agent **must** read `.vstate/state/last` and mirrored files under `.vstate/state/changes` to detect the **latest applied version** and apply **only pending versions**.

---

## Mirror in state/changes

For every code or instruction change, create a **mirrored changelog** under `.vstate/state/changes` using the same path tree:

| Where you change | Where you register |
|------------------|--------------------|
| `code/backend/core/logs` | `.vstate/state/changes/code/backend/core/logs.md` |

Files in `.vstate/state/changes` describe **what was done**, not the final source code.
This allows audits without relying only on git diff.

---

## Instruction versioning

- Instructions are organized in versioned patterns: `v1`, `v1.1`, `v1.2`, `v1.2.1`.
- **Always additive:** new patterns add or extend behavior and never invalidate previous versions.
- Conceptual example:

```text
v1:
    Create Logs class with standard output.
    Methods: info, warning, error.

v1.1:
    Add debug method in Logs class.

v1.1.1:
    Remove invalid debug method variant.
v1.2:
    Add debugDuck method.
```

Only execute patterns whose version is **not already present** in `.vstate/state/last` or corresponding `.vstate/state/changes` records.
