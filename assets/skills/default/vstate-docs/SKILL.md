---
name: vstate-docs
description: >
  Writes, reviews, and edits documentation with consistent structure, tone, and
  technical accuracy. Use when creating docs, reviewing markdown files, writing READMEs,
  updating docs/ directories. Triggers on "write docs", "document this", "update README",
  "review documentation", "create a guide". Do NOT use for code comments or inline docs.
---

# VState Docs

Write and maintain documentation that is accurate, clear, and useful.

## Process

### 1. Understand the Goal
- Clarify if this is new content or editing existing content.
- Identify the target audience (developers, users, contributors).

### 2. Investigate
- Read the relevant code to ensure documentation matches implementation.
- Check existing docs for consistency in style and terminology.
- Verify all links point to valid targets.

### 3. Write or Edit
- **Structure**: Use clear headings, short paragraphs, and code examples.
- **Tone**: Active voice, direct, no jargon without explanation.
- **Accuracy**: Every statement must be verifiable against the code.
- **Examples**: Include concrete input/output examples for complex features.

### 4. Verify
- Re-read for clarity and correctness.
- Ensure code examples are syntactically valid.
- Check that all referenced files and commands exist.

## Style Rules

- Use sentence case for headings.
- Use backticks for file names, commands, and code references.
- Use tables for structured comparisons.
- Keep lines under 100 characters when possible.
- One concept per section — don't mix topics.

## Constraints

- MUST: Match the project's existing documentation style.
- MUST: Verify all code examples compile/run.
- MUST NOT: Document features that don't exist yet.
- MUST NOT: Add redundant information already covered elsewhere.
