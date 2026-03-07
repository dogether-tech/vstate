---
name: vstate-review
description: >
  Reviews code changes and addresses PR feedback. Analyzes diffs, identifies issues,
  and applies fixes from review comments. Use when reviewing code, addressing PR comments,
  fixing review feedback, or preparing changes for review. Triggers on "review this",
  "address PR comments", "fix review feedback", "check this code". Do NOT use for
  initial implementation (use vstate-implement).
---

# VState Review

Review code changes and address feedback with precision.

## Code Review Process

### 1. Understand the Change
- Read the full diff to understand scope and intent.
- Check if the change has a related task/spec.
- Identify the files and modules affected.

### 2. Review Checklist

**Correctness**
- Does the code do what it claims?
- Are edge cases handled?
- Are error paths covered?

**Style**
- Does it match existing code conventions?
- Are names clear and descriptive?
- Is there unnecessary complexity?

**Safety**
- Are there security concerns (injection, auth bypass, secrets)?
- Are there performance concerns (N+1 queries, unbounded loops)?
- Are there concurrency issues (race conditions, deadlocks)?

**Tests**
- Are new behaviors covered by tests?
- Do existing tests still pass?

### 3. Apply Fixes

When addressing review comments:
1. List all comments requiring code changes.
2. For each comment, describe the fix before applying it.
3. Apply fixes surgically — only change what the comment requests.
4. Verify each fix doesn't break other functionality.

## PR Feedback Commands

If `gh` CLI is available and authenticated:
- List PR comments: `gh pr view --comments`
- Check PR status: `gh pr checks`
- View diff: `gh pr diff`

## Constraints

- MUST: Read the full diff before commenting.
- MUST: Verify fixes don't introduce regressions.
- MUST NOT: Make unrelated changes while addressing review comments.
- MUST NOT: Dismiss review feedback without explanation.
