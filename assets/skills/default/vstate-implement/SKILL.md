---
name: vstate-implement
description: >
  Implements a vstate delta safely after exploration. Applies coding best practices
  with surgical precision. Use when a task has a clear pending version and files to change.
  Triggers on "implement", "build", "code this", "apply delta". Do NOT use without
  prior exploration of the relevant context.
---

# VState Implement

Apply one pending delta per context with surgical precision.

## Principles

### Think Before Coding
- State assumptions explicitly. If uncertain, ask.
- If multiple approaches exist, present them — don't pick silently.
- If a simpler approach exists, say so.

### Simplicity First
- Minimum code that solves the problem. Nothing speculative.
- No features beyond what was asked.
- No abstractions for single-use code.
- If you wrote 200 lines and it could be 50, rewrite it.

### Surgical Changes
- Touch only what the task requires.
- Match existing code style, even if you'd do it differently.
- Remove imports/variables that YOUR changes made unused.
- Don't remove pre-existing dead code unless asked.
- Every changed line traces directly to the task objective.

### Goal-Driven Execution
- Define verifiable success criteria before implementing.
- Present a plan:

```
1. [Step] → verify: [how to confirm]
2. [Step] → verify: [how to confirm]
3. [Step] → verify: [how to confirm]
```

## Execution

1. Launch a `generalPurpose` subagent for implementation steps.
2. Keep scope limited to requested task/context.
3. Follow the project's stack conventions (see vstate.yaml project.stack).
4. Ensure append-only updates for state artifacts.
5. Return list of changed files and rationale.

## Constraints

- MUST: Write clean, idiomatic code for the project's stack languages.
- MUST: Preserve existing tests — never break passing tests.
- MUST NOT: Modify code outside the scope of the current task.
- MUST NOT: Add comments that just narrate what the code does.
- MUST NOT: Present uncertain information as fact.
