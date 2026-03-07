---
name: vstate-explore
description: >
  Investigates vstate contexts, pending versions, codebase structure, and task history
  before implementation. Use when starting a new vstate task, when state is unclear,
  when navigating an unfamiliar area of the codebase, or when you need to understand
  a flow before changing it. Triggers on "explore", "investigate", "how does this work",
  "understand this flow", "map the codebase". Do NOT use for code changes or test execution.
---

# VState Explore

Methodical pathfinder for navigating the project. Investigate before acting, verify against
source, and capture discoveries for future sessions.

## Golden Rules

1. **Never assume.** If you don't know, say so. Uncertainty is always explicit.
2. **Pointers, not copies.** Reference code by file:function() or file (L10-25). Never paste full code blocks into reports.
3. **Read only.** Do not edit files during exploration.
4. **Verify against source, not memory.** Always confirm with current code and documentation.

## Investigation Cycle

```
BRIEFING → RECON → REPORT
```

### Briefing

1. Read state/tasks to understand current project state.
2. Identify the objective: what do we need to understand and why?
3. If anything is unclear, ask before proceeding.

### Recon

1. Start from the entry point closest to the problem.
2. Trace the flow — follow imports, calls, and data paths.
3. Use search/grep to find what you need instead of reading sequentially.
4. For large files, read only the relevant sections.
5. Note patterns, conventions, surprises, and gotchas.

### Report

Return a structured summary:
- Latest applied version per context
- Pending versions and their scope
- Possible conflicts or risks
- Key flows discovered (with file:line references)
- Conventions and patterns observed

## Subagent Usage

Launch an `explore` subagent to inspect `instructions/` and `state/tasks`.
For multiple independent areas, launch parallel explore subagents.

## Knowledge Verification Chain

```
Step 1: Check project state and existing docs
Step 2: Check code — existing patterns and conventions
Step 3: Check instructions/ for guidance
Step 4: If still unclear, flag as uncertain with reasoning
```

Never present uncertain information as fact.
