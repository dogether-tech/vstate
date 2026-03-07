---
name: vstate-plan
description: >
  Plans features and tasks with adaptive depth. Auto-sizes the planning ceremony
  based on complexity: skip for trivial tasks, full spec for complex features.
  Use when starting a new feature, planning a refactor, breaking down work into tasks,
  or when scope is ambiguous. Triggers on "plan", "specify", "design", "break down",
  "what should we do". Do NOT use for implementation (use vstate-implement) or
  exploration (use vstate-explore).
---

# VState Plan

Plan with precision. Right depth for the right scope. Zero unnecessary ceremony.

## Auto-Sizing

The complexity determines the depth, not a fixed pipeline.

| Scope    | What                     | Approach                                   |
|----------|--------------------------|--------------------------------------------|
| Small    | ≤3 files, one sentence   | Skip planning — go straight to implement   |
| Medium   | Clear feature, <10 tasks | Brief spec, inline design, implement       |
| Large    | Multi-component feature  | Full spec + task breakdown + dependencies  |
| Complex  | Ambiguity, new domain    | Spec + discuss gray areas + design + tasks |

## Planning Phases

```
SPECIFY → DESIGN (optional) → TASKS (optional) → hand off to EXECUTE
```

### Specify (always required)

Define WHAT needs to happen:
- Clear objective and success criteria
- Constraints and non-goals
- Requirement IDs for traceability (e.g., REQ-001)

### Design (for Large/Complex only)

Define HOW it will be built:
- Architecture decisions with rationale
- Component boundaries
- Data flow and interfaces
- If multiple approaches exist, present trade-offs

### Tasks (for Large/Complex only)

Break into atomic, verifiable units:

```
TASK-001: [description]
  files: [list of files to touch]
  depends: [task dependencies]
  verify: [how to confirm it's done]

TASK-002: [description]
  files: [list]
  depends: TASK-001
  verify: [check]
```

## Safety Valve

Even when Tasks phase is skipped, implementation ALWAYS starts by listing atomic steps inline.
If that listing reveals >5 steps or complex dependencies, STOP and create a formal task breakdown.

## Output

Hand off to vstate-implement with:
- Clear spec (what to build)
- Task list (if applicable)
- Success criteria per task
- Dependencies and ordering

## Constraints

- MUST: Always specify success criteria before handing off to implementation.
- MUST: Flag ambiguity — ask the user rather than guessing.
- MUST NOT: Implement anything during planning.
- MUST NOT: Over-plan trivial tasks — match ceremony to complexity.
