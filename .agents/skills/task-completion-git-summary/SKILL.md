---
name: task-completion-git-summary
description: >-
  MANDATORY at task completion when files were modified: append ## Changed
  repositories with draft commit message per git repo. Also when user asks
  where/for commit message (где commit message). Do NOT commit unless explicitly
  asked. Enforced by rule task-completion-git-summary.mdc.
disable-model-invocation: false
---

# Task completion: changed repos and commit messages

## When to apply

At the **end of the same response** if the task **modified files** in one or
more git repos.

Also when the user asks for a commit message, «где commit message», «commit
message», or similar — **show draft only**, do not run `git commit`.

Skip if:

- read-only / Ask mode / plan-only, no edits in this turn;
- no file changes in this turn.

## Steps

1. Find affected repo roots (`git rev-parse --show-toplevel` from changed
  paths).
2. Per repo: `git status --short` (unstaged, staged, untracked).
3. Omit repos with no changes.
4. Per changed repo: skim `git diff` + `git diff --cached`; draft commit
  message; **do not commit** unless asked.

## Chat output format

Append a section:

Wrap the commit-message block in a ` ```text ` code fence (not `md`) so the
literal `-` bullets and bold markers survive copy-paste intact and are not
consumed by the chat's markdown renderer:

````markdown
## Changed repositories

### `<repo name or path>`

```text
**short title**
- change bullet
- ...
```
````

Rules:

- one `###` per repo;
- one commit-message block inside, fenced as ` ```text `;
- fence language **must** be `text` — never `md`, ```` `, or bare; this keeps
  the literal formatting on copy-paste unchanged;
- 1–5 `-` bullets (not numbered);
- title: bold, one line;
- message language: always Russian unless explicitly requested otherwise;
- include section even for a single repo.

## Commit message template

Use this structure verbatim:

```text
**short title**
One to five change bullets
```

Bullets use `-`, not numbers.

## Example

````markdown
## Changed repositories

### `application/product-factory/front`

```text
**Fix classifier-linked currency edit**
- Lock charCode/numCode on edit when classifier-linked
- PUT sends only title and enactedDt — fixes HTTP 409
```
````

## Notes

- Draft only — no `git commit` without explicit request.
- Multi-repo workspace: list each repo separately.
- Mention version bumps (`package.json`, etc.) if part of the task.

## Relationship to user rule `committing-changes-with-git`

- **This skill + `task-completion-git-summary.mdc`** — draft commit message in
  chat (`## Changed repositories` section); run `git status` / `git diff` for
  accuracy; **do not commit** unless the user explicitly asks.
- **User rule `committing-changes-with-git`** — actual `git add` / `git commit`
  / HEREDOC when the user requests a commit.
- When both apply: use **this skill's format** for the message shown in chat;
  use the user rule's HEREDOC workflow only at commit time.

## Anti-patterns (forbidden)

- Finishing an implementation response with file changes and **no** `## Changed
  repositories` section.
- Running `git commit` because the working tree is dirty, without explicit
  commit request from the user.
- Treating «где commit message?» / «дай commit message» as a request to commit —
  it is a request to **show the draft**.
- Relying on the skill name in `workspace-index.mdc` without reading this
  SKILL.md (project skills are not auto-injected into agent context).
- Committing first and showing the message only after the user complains.
- Fencing the commit-message block as ` ```md ` or bare ` ``` ` instead of
  ` ```text `, or writing it as plain chat text: the renderer eats the `-`
  markers and the user copies a bare list instead of the intended formatting.
