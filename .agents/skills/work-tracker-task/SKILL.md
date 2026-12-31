---
name: work-tracker-task
description: >-
  Create, formulate, read, update, comment, decompose, or close a pandocster
  tracker request or board task. Use when the user mentions the board, tracker,
  GitHub Issues, реквест, user story, or asks to formulate a task on the board.
disable-model-invocation: false
---

# Задача на борде

## Когда применять

Когда пользователь поручает что-либо сделать с задачей в трекере: сформулировать,
создать, прочитать, изменить, прокомментировать, декомпозировать или закрыть
реквест, user story или другую задачу на борде.

## С каких документов начать

Открой эти пути. Не грепай плейбук и профиль и не читай индекс профиля,
чтобы «найти борду».

1. `application/documentation/product-intent/product-profile/tracking.md` —
   трекер и единица учёта
2. `playbook/glossary/terms/product-tracker.md`
3. `playbook/glossary/terms/request.md`
4. По виду записи:
   - реквест или инициатива: `playbook/workflow/discovery-flow.md`,
     `playbook/workflow/dor.md`
   - user story или декомпозиция: `playbook/workflow/delivery-flow.md`,
     `playbook/workflow/dor.md`
   - правка после старта реализации: `playbook/workflow/implementation-deltas.md`
5. Визы — только если шаг их требует:
   `application/documentation/product-intent/product-profile/initiative.md`
6. Роли — только если шаг называет роль:
   `application/documentation/product-intent/product-profile/roles.md`

Значения слотов бери из `tracking.md`, не копируй их сюда и не ищи заново.

## Порядок

1. Прочитай `tracking.md` и открой названный там трекер. Работа с этим
   трекером входит в задачу, даже если он вне git-воркспейса.
2. Определи вид записи по словам пользователя и статьям выше:
   - реквест — контейнер инициативы;
   - user story — декомпозиция реквеста на реализацию;
   - другая задача трекера эту декомпозицию не заменяет.
   Реквест не user story. User story не ключевой сценарий и не постановка
   в `specifications`. Если вид неясен — спроси.
3. Для GitHub Issues используй инструменты `user-github`. Перед вызовом
   прочитай схему инструмента. Репозиторий возьми из ссылки в `tracking.md`.
   Типы записей сними через `list_issue_types`. Поля — через
   `list_issue_fields`, если они понадобятся.
4. Единицу учёта инициативы ставь типом из `tracking.md`. Для user story и
   иной задачи тип не выдумывай: возьми тип, который назвал пользователь,
   иначе спроси.
5. Сформулируй текст по канону вида записи. Не выдумывай результаты Discovery,
   ожидаемый исход и признаки успеха, если их ещё нет. Кнопка, API или CLI —
   гипотеза решения, не постановка.
6. Если пользователь просил положить задачу на борду — создай или обнови
   запись в трекере. Если просил только текст — покажи черновик.
7. User story к реквесту привязывай иерархией трекера, если пользователь не
   сказал иначе. Из git на тикет не ссылайся.
8. После старта реализации исходный текст требований не переписывай.
   Отличие плана от факта фиксируй по `implementation-deltas.md`.
9. Git-артефакты не меняй, пока пользователь этого не поручил.

## Как проверить результат

- Открыты только документы из списка выше и живая запись трекера.
- Трекер и единица учёта совпадают с `tracking.md`.
- Вид записи назван: реквест, user story или другая задача.
- Текст не подменяет замысел, спецификацию и код.
- Ссылка на созданную или изменённую запись возвращена пользователю.
