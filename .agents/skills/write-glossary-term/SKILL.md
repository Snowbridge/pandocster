---
name: write-glossary-term
description: >-
  Add or update a pandocster product glossary term or a playbook methodology term.
  Use when a document uses a word without a definition, or when a term's meaning changes.
disable-model-invocation: false
---

# Запись термина

## Когда применять

Когда слово используется без определения, несёт два смысла или меняет значение.

## С каких документов начать

1. `playbook/workflow/glossary.md`
2. Индекс нужного словаря:
   - продукт: `application/documentation/glossary/index.md`
   - методология: `playbook/glossary/index.md`
3. `playbook/templates/glossary-term.md`

## Порядок

1. Открой индекс нужного словаря и проверь, что леммы ещё нет.
2. Скопируй шаблон. Для термина плейбука удали раздел «В ограниченных
   контекстах».
3. Первое предложение статьи совпадает с краткой сутью в индексе.
4. Добавь строку в индекс в том же изменении.
5. В документах, где слово уже есть, замени локальное определение
   ссылкой на статью.

Два словаря не смешивай. Термин заводят до того, как слово становится каноном
в замысле, архитектуре или спецификации. Размещение статьи — по `artifacts.md`
и `playbook/workflow/glossary.md`.

## Как проверить результат

- Статья лежит в `terms/` нужного словаря.
- Индекс содержит лемму, и краткая суть совпадает с первым предложением статьи.
- В затронутых документах нет второго определения того же слова.
- Выполнен `documentation-ssot-check` и `edit-documentation`.
