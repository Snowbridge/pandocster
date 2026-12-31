---
name: playbook-orient
description: >-
  Orient a pandocster task on the playbook ladder without scanning the workspace.
  Use when the task type is unclear, or at the start of work that changes
  documentation, profile, playbook, specifications, architecture, ADR, glossary, or product code.
disable-model-invocation: false
---

# Ориентация по плейбуку

## Когда применять

Когда неясен слой изменения или задача затрагивает несколько слоёв.

## С каких документов начать

1. `AGENTS.md`
2. `playbook/workflow/change-flow.md` — только раздел по типу задачи

Весь плейбук не перечитывай.

## Порядок

1. Определи тип задачи по `change-flow.md`. Если меняются флаги, шаги,
   проверки или коды возврата уже названных в модели компонентов,
   слой-источник — `specifications`. Архитектуру открой, чтобы назвать
   владельца и стык. Канон границы — `playbook/principles/ssot.md`.
2. Открой вход нужного слоя из карты.
3. Если задача пишет артефакт — выполни `artifact-gate-check`.
4. Для нового файла возьми шаблон из `playbook/templates/index.md`.
5. Значение слота читай в каталоге профиля, не в индексе.
6. Передай работу узкому скиллу: профиль, термин, capability, ADR,
   архитектура, спецификация компонента или CLI, код, плейбук, правка
   Markdown или задача в трекере (`work-tracker-task`).

## Как проверить результат

- Открыты только документы, которые назвала карта или узкий скилл.
- Выбран один слой-источник правды.
- Для записи назван шлюз и узкий скилл.
