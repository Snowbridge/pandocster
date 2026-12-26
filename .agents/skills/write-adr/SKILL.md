---
name: write-adr
description: >-
  Create or update a pandocster ADR from the playbook template. Use when recording
  an architecture decision, proposing a replacement, or editing an accepted ADR.
disable-model-invocation: false
---

# Запись ADR

## Когда применять

Когда фиксируют архитектурное решение, предлагают замену или правят
принятый ADR.

## С каких документов начать

1. `application/documentation/ADR/README.md`
2. `playbook/principles/leveraging-adrs.md`
3. `playbook/workflow/adr-git-flow.md`
4. `playbook/templates/adr.md`

## Порядок

1. Выполни `artifact-gate-check` для шлюза C.
2. Посмотри текущие файлы `ADR-*.md` и возьми следующий свободный номер за
   сегодня: `ADR-YYMMDDNN`. Если по файлам максимум не установить, открой
   историю репозитория `application`. Номер считают только по этим файлам и
   этой истории. Упоминание `ADR-YYMMDDNN` в `playbook/` или в другом слое
   номер не занимает. Если файла нет и в истории его не было, номер свободен.
   Первый ADR за день — `01`. Бронь действует только если номер заранее
   записан в MR.
3. Скопируй шаблон в `application/documentation/ADR/ADR-YYMMDDNN-slug.md`.
4. Заполни статус, контекст и решение. Для принятого ADR секция решения
   обязательна.
5. Ссылайся только вверх: замысел, архитектура, другие ADR.
6. Имя файла при смене статуса не меняй.

Частичная правка сохраняет идентификатор, имя файла и статус.
Полная замена — новый ADR; старый файл удаляют только после принятия нового.

`artifacts.md` называет внутренней организацией журнал
`application/documentation/ADR/README.md`.
`playbook/principles/leveraging-adrs.md` говорит, что отдельный артефакт
журнала не создают и таблицу версий вручную не ведут. Если задача требует
обновить README журнала, остановись и спроси, какой документ считать
внутренней организацией слоя.

## Как проверить результат

- Имя файла соответствует `leveraging-adrs.md`.
- В ADR нет ссылок на спецификации и код.
- Выполнен `documentation-ssot-check` и `edit-documentation`.
