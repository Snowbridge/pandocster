---
name: implement-application
description: >-
  Implement or change pandocster application code against an existing specification.
  Use when writing product code, tests, or CLI behavior after the contract exists.
disable-model-invocation: false
---

# Реализация кода

## Когда применять

Когда пишут или меняют код продукта, тесты или поведение CLI.

## С каких документов начать

1. `application/README.md`
2. `application/documentation/specifications/README.md`
3. Спецификация нужной команды
4. `application/documentation/product-intent/product-profile/thresholds.md`
5. `playbook/principles/spec-first.md`

## Порядок

1. Выполни `artifact-gate-check` для шлюза A.
2. Если раскладка каталогов кода не задана в `artifacts.md` — спроси,
   не выбирай её сам.
3. Реализуй только поведение, которое уже покрыто спецификацией.
4. Если код требует иного контракта — сначала скилл `write-component-specification`, для команды CLI — `write-cli-specification`.
5. Порог покрытия читай в `thresholds.md`.
6. Имена и нотацию кода читай в `playbook/standards/naming-and-notation.md`.

## Как проверить результат

- Код соответствует спецификации, спецификация не подогнана под код.
- Есть тесты на изменённое поведение.
- Покрытие не ниже порога из профиля, когда тесты уже можно измерить.
- Нет новой раскладки каталогов без решения в профиле.
