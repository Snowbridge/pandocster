---
name: write-capability
description: >-
  Create or update a pandocster capability document from the playbook template.
  Use when adding a capability or changing product intent boundaries and key scenarios.
disable-model-invocation: false
---

# Запись capability

## Когда применять

Когда добавляют capability или меняют границы замысла и ключевые сценарии.

## С каких документов начать

1. `application/documentation/product-intent/README.md`
2. `application/documentation/product-intent/capability/README.md`
3. `application/documentation/product-intent/motivation/`
4. `playbook/templates/capability.md`

## Порядок

1. Выполни `artifact-gate-check`.
2. Проверь, что цели, драйверы и стейкхолдеры уже есть в `motivation/`.
3. Скопируй шаблон в
   `application/documentation/product-intent/capability/<slug>.md`.
4. Опиши класс проблем и исход стейкхолдера, не команды CLI и не формат файла.
5. Сошлись вверх на glossary, goals, drivers, stakeholders.
6. Не ссылайся на архитектуру, спецификации и код и не резервируй под
   них разделы.
7. Добавь строку в каталог capability.

Порядок слоёв — `playbook/workflow/change-flow.md`. Ссылки —
`playbook/principles/upward-references.md`.

## Как проверить результат

- Файл лежит в каталоге capability, строка есть в `capability/README.md`.
- Документ не описывает команды CLI и не ссылается вниз по лестнице.
- Ссылки открывают существующие статьи глоссария и документы мотивации.
- Выполнен `documentation-ssot-check` и `edit-documentation`.
