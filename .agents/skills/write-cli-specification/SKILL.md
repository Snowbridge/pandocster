---
name: write-cli-specification
description: >-
  Write or update a textual CLI command or subcommand contract in pandocster
  specifications. Use when specifying CLI behavior before implementation.
disable-model-invocation: false
---

# Спецификация CLI

## Когда применять

Когда описывают или меняют контракт команды или субкоманды CLI до реализации.

## С каких документов начать

1. `application/documentation/product-intent/product-profile/contracts.md`
2. `application/documentation/specifications/README.md`
3. `playbook/standards/specifications.md`
4. Capability, на которую опирается контракт:
   `application/documentation/product-intent/capability/README.md`
5. Канон границы слоёв: `playbook/principles/ssot.md`. Флаги команды,
   шаги и коды возврата пиши в спецификацию, даже если модель их
   не перечисляет.

## Порядок

1. Выполни `artifact-gate-check`: нужна capability. Разложи поведение
   по компонентам и оформи документ по `write-component-specification`.
2. Прочитай README спецификаций и карту источников правды.
3. Контракт одной команды или субкоманды положи отдельным текстовым документом
   в `application/documentation/specifications/`.
4. Общие правила нескольких команд не копируй в спеку команды: вынеси в
   соседний документ слоя и сошлись.
5. Добавь тему в карту источников правды README.
6. Сошлись вверх на capability, glossary и нужный ADR. На код не ссылайся.

Код пишут только после того, как спецификация покрывает поведение и лежит в
основной ветке из
`application/documentation/product-intent/product-profile/git-flow.md`.
Пока каталог пуст, первая спецификация задаёт раскладку и шаблон вида контракта.
Состав документа — `playbook/standards/specifications.md`. Виды контрактов —
`contracts.md`.

## Как проверить результат

- Документ лежит в `specifications/` и назван в карте источников правды.
- Есть разделы, которые требует `standards/specifications.md`.
- Есть ссылка вверх на capability.
- Нет ссылки на код.
- Выполнен `documentation-ssot-check` и `edit-documentation`.
