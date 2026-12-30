---
name: write-component-specification
description: >-
  Write or update a pandocster component specification and keep each
  component's behavior in its own document. Use when creating or changing
  any file under documentation/specifications/, including platform
  components, Bootstrap, and changes that span several components.
disable-model-invocation: false
---

# Спецификация компонента

## Когда применять

Когда создают или меняют спецификацию любого компонента до реализации,
особенно если изменение затрагивает несколько компонентов. Для команды
CLI дополнительно выполни `write-cli-specification`.

## С каких документов начать

1. `application/documentation/product-intent/product-profile/contracts.md`
2. `application/documentation/specifications/README.md`
3. `playbook/standards/specifications.md`, включая раздел
   «Границы спецификации»
4. Capability, на которую опирается контракт:
   `application/documentation/product-intent/capability/README.md`

## Порядок

1. Выполни `artifact-gate-check`: нужна capability.
2. Прочитай карту источников правды, спецификации затронутых компонентов
   и спецификации их соседей.
3. До записи разложи требования по компонентам. Для каждого действия
   назови исполнителя и документ-владелец. Если исполнитель неясен
   и его не задаёт архитектура, спроси пользователя.
4. Для каждого стыка определи, какой компонент предоставляет операцию.
   Состав её входа и выхода запиши в контракт этого компонента.
5. Размести новый документ по раскладке из README спецификаций и добавь
   тему в карту источников правды.
6. В контракт запиши данные: входы, выходы, обязательность и значения
   по умолчанию. Обработку, проверки и условия ошибок запиши в алгоритм.
7. Запиши алгоритм иерархическим нумерованным списком. Действие выполняет
   владелец документа. Не повторяй одно правило во вступлении, контракте
   и алгоритме.
8. Если ответственность переходит к другому компоненту, удали её описание
   у прежнего владельца и сверь все ссылки на него.
9. Сошлись вверх на capability, glossary и нужный ADR. На код не ссылайся.
10. Выполни `edit-documentation` и `documentation-ssot-check`.

## Как проверить результат

- Документ лежит по раскладке и назван в карте источников правды.
- Есть разделы, которые требует `playbook/standards/specifications.md`.
- Каждое действие в документе выполняет его владелец, кроме случаев,
  которые допускает раздел «Границы спецификации».
- Контракт не пересказывает шаги алгоритма.
- Есть ссылка вверх на capability, нет ссылки на код.
