# Pandocster agents

Count paths from the `application` repo root. The playbook is the sibling
`../playbook/`. The Markdown lint config is `../.markdownlint-cli2.jsonc`.
Use `/` separators. Do not use machine-absolute paths.

Product canon and work rules live in the playbook and profile, not in
`.agents/`. Slot values live in the profile family file, not in the index.

If a path is known, open that document. Do not scan directories, inspect Git,
or reread the whole playbook. If a path fails, open the placement map, then
search only for the missing document.

## Investigation scope

Until the user explicitly says otherwise:

- Work only on the current branch. Do not inspect other branches.
- Do not search outside this workspace for anything related to the product.
  The workspace roots are `application` and `../playbook/`.
  Reading and writing the tracker named in `tracking.md` is in scope
  when the task is about a board or tracker record.
- Do not open neighboring or archived chats. Do not use information from
  other dialogs.

| Question | Document |
| --- | --- |
| Where an artifact lives | `documentation/product-intent/product-profile/artifacts.md` |
| Profile slot value | `documentation/product-intent/product-profile/index.md` |
| Where initiatives are tracked | `documentation/product-intent/product-profile/tracking.md` |
| Work rules | `../playbook/README.md` |
| Layer change order | `../playbook/workflow/change-flow.md` |
| Git-flow | `../playbook/workflow/generic-git-flow.md` |
| Templates | `../playbook/templates/index.md` |
| Standards | `../playbook/standards/index.md` |
| Product docs | `documentation/README.md` |
| Product glossary | `documentation/glossary/index.md` |
| Intent | `documentation/product-intent/README.md` |
| Architecture | `documentation/architecture/README.md` |
| ADR | `documentation/ADR/README.md` |
| Specifications | `documentation/specifications/README.md` |
| Algorithm and component contract | `documentation/specifications/README.md` |
| Layer SSOT boundary | `../playbook/principles/ssot.md` |
| Code | `README.md` |
| Markdown lint | `../.markdownlint-cli2.jsonc` |

A skill path `application/...` is relative to this repo root without that
prefix. A skill path `playbook/...` is `../playbook/...`.

## Write gates

Canon: `../playbook/principles/spec-first.md` and
`../playbook/workflow/change-flow.md`. Check with skill `artifact-gate-check`.

Unless the user allows a bypass, do not write into a closed layer. Reading
and planning are allowed.

- Gate A: code in `application`, except `documentation/` and the root README.
  Pass only if `documentation/specifications/` already covers the behavior
  and the code change does not silently alter that contract.
- Gate B: new or substantial edits under `documentation/specifications/`.
  Pass only if the spec links to a capability in `documentation/product-intent/`.
  A new capability rests on `motivation/`. Missing flags, algorithm steps,
  or return codes in the architecture model do not fail this gate.
- Gate C: a choice among alternatives that intent, specs, and ADR do not
  already ground. Do not decide alone. A significant choice is a new ADR
  from `../playbook/templates/adr.md`.

If a gate fails, name the gate, what was checked, and what is missing, then
wait. Outside the gates: edits to `.agents/`, typos, and a glossary article
for an already accepted term when the task is about that.

## Documentation

SSOT: `../playbook/principles/ssot.md`. One fact lives in one document;
elsewhere put a link.

Links: `../playbook/principles/upward-references.md`. Product docs link to
the same layer or up: `product-intent` → `architecture` and `ADR` →
`specifications` → code. After a documentation edit, run
`documentation-ssot-check` in the touched directories only. Relative links
must open existing targets.

Reply to the user in Russian unless asked otherwise. Keep identifiers,
commands, paths, and CLI messages as in the artifacts. Product docs are
Russian, per `../playbook/standards/russian-prose.md`.

## Skills

Typical work uses `.agents/skills/<name>/SKILL.md`:

| Task | Skill |
| --- | --- |
| Unclear task type | `playbook-orient` |
| Board or tracker task | `work-tracker-task` |
| Gate check before write | `artifact-gate-check` |
| Profile | `update-product-profile` |
| Term | `write-glossary-term` |
| Capability | `write-capability` |
| ADR | `write-adr` |
| Architecture model | `update-architecture` |
| Component specification | `write-component-specification` |
| CLI contract | `write-cli-specification` |
| Code | `implement-application` |
| Playbook | `update-playbook` |
| Documentation Markdown | `edit-documentation` |
| Duplicate meaning and links | `documentation-ssot-check` |
