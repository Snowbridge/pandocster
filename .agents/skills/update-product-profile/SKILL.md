---
name: update-product-profile
description: >-
  Record or change a pandocster product-profile slot. Use when filling "не задано",
  changing placement, git-flow, tracker, roles, delivery, contracts, notation, or thresholds.
disable-model-invocation: false
---

# Правка профиля

## Когда применять

Когда нужно записать или изменить значение слота профиля.

## С каких документов начать

1. `application/documentation/product-intent/product-profile/index.md`
2. Файл семейства по вопросу из индекса
3. `playbook/workflow/product-profile.md`

## Порядок

1. Открой индекс и файл семейства по вопросу.
2. Замени «не задано» или запиши новое значение в этот файл.
3. Если меняется размещение слоя — обнови `artifacts.md` и таблицу путей
   в `AGENTS.md`.
4. Если меняется имя файла или подпись вопроса — обнови индекс в том же
   изменении.
5. Не копируй решение профиля в README, спецификацию или `.agents/`, кроме
   навигационной таблицы путей в `AGENTS.md`.
6. Обоснование пиши в ADR или замысел, не в профиль.
7. Кто апрувит профиль — в `ownership.md`. Порядок записи — в
   `playbook/workflow/product-profile.md`.

## Как проверить результат

- Значение лежит в файле семейства, индекс остаётся маршрутизатором.
- Индекс ведёт на существующий файл.
- При смене размещения `artifacts.md` и карта агента совпадают с диском.
- Выполнен `documentation-ssot-check` по каталогу профиля.
