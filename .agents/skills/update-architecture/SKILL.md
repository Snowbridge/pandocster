---
name: update-architecture
description: >-
  Update the pandocster ArchiMate architecture model. Use when changing system
  structure, components, relationships, or architecture-level motivation.
disable-model-invocation: false
---

# Правка архитектуры

## Когда применять

Когда меняют устройство системы: компоненты, связи или мотивацию на уровне
архитектуры.

## С каких документов начать

1. `application/documentation/architecture/README.md`
2. `application/documentation/product-intent/product-profile/notation.md`
3. Файл модели, названный в README архитектуры
4. `application/documentation/product-intent/README.md` — если меняется смысл

## Порядок

1. Выполни `artifact-gate-check`.
2. Прочитай README архитектуры и слот нотации.
3. Правь модель в файле, который называет README. Не заводи вторую модель.
4. Почему выбран вариант — фиксируй скиллом `write-adr`, не в каталоге
   архитектуры.
5. Не копируй замысел, контракт, алгоритм, флаги CLI и коды возврата
   в модели. Канон границы — `playbook/principles/ssot.md`.

Порядок слоёв — `playbook/workflow/change-flow.md`.

## Как проверить результат

- README архитектуры по-прежнему указывает на существующий файл модели.
- Нотация совпадает с `notation.md`.
- Спорный выбор закрыт ADR или явно отложен.
- Выполнен `documentation-ssot-check`.
