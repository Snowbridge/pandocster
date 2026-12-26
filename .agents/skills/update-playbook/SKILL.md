---
name: update-playbook
description: >-
  Change pandocster product playbook rules, workflows, standards, or methodology glossary.
  Use when the team changes how it works, not when filling a product-profile slot.
disable-model-invocation: false
---

# Правка плейбука

## Когда применять

Когда меняют правила работы, workflow, стандарт или термин методологии.
Заполнение слота профиля — скилл `update-product-profile`.

## С каких документов начать

1. `playbook/README.md`
2. Индекс нужного раздела: `principles/`, `workflow/`, `standards/`,
   `glossary/`, `templates/`
3. `playbook/workflow/generic-git-flow.md`
4. `application/documentation/product-intent/product-profile/ownership.md`

## Порядок

1. Открой только документ правила, которое меняется, и его индекс.
2. Если меняется стандарт — прочитай `playbook/workflow/standards.md`.
3. Если появляется новый слот — сначала опиши его в плейбуке, значение пиши
   в профиль отдельным скиллом.
4. Не копируй правило плейбука в профиль, README продукта или `.agents/`.
5. Если в `ownership.md` нет нужной строки владельца — спроси, не назначай
   владельца сам.

## Как проверить результат

- Изменён канонический файл плейбука, индекс раздела указывает на него.
- Профиль не получил текст правила.
- Выполнен `documentation-ssot-check` и `edit-documentation`.
