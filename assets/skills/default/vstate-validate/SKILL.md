---
name: vstate-validate
description: >
  Validates vstate changes through commands, tests, and consistency checks.
  Use after implementing code or state updates. Triggers on "validate", "verify",
  "test", "check". Do NOT use before implementation is complete.
---

# VState Validate

Verify that code and state are consistent after implementation.

## Validation Checklist

1. **Build check** — code compiles without errors.
2. **Test check** — existing tests pass, new tests cover the change.
3. **Lint check** — no new linter warnings introduced.
4. **State check** — task/state records match the implemented delta.
5. **Boundary check** — changes don't leak outside the task scope.

## Execution

1. Launch a `shell` subagent for build/test/lint commands.
2. Confirm that state artifacts are append-only and consistent.
3. If tests fail, report with:
   - Exact error message
   - File and line reference
   - Suggested fix
4. If all checks pass, mark the task as validated in state.

## Interactive UAT (for user-facing features)

When the change affects user-facing behavior:
1. List the verification steps the user should perform.
2. Describe expected behavior for each step.
3. Ask the user to confirm or report issues.

## Constraints

- MUST: Run the full test suite, not just new tests.
- MUST: Verify on the project's target platforms when applicable.
- MUST NOT: Skip failures — every failure needs a resolution.
- MUST NOT: Modify code during validation — if fixes are needed, switch to vstate-implement.
