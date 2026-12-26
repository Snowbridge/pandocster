---
name: edit-documentation
description: >-
  Edit pandocster product or playbook Markdown to the team's prose and markup standards.
  Use when creating or changing glossary, intent, architecture README, ADR, specifications, profile, or playbook docs.
disable-model-invocation: false
---

# Правка документации

## Когда применять

Когда создают или меняют Markdown слоёв `glossary`, `product-intent`,
`architecture`, `ADR`, `specifications` или `playbook`.

## С каких документов начать

1. Вход слоя из `AGENTS.md`
2. `playbook/standards/index.md`
3. `playbook/standards/markdown.md`
4. `playbook/standards/russian-prose.md`

Для спецификации дополнительно открой `playbook/standards/specifications.md`.

## Порядок

1. Правь только канонический документ факта.
2. Соблюдай стандарты по ссылкам выше, не копируй их текст в артефакт.
3. После правки выполни `documentation-ssot-check`.
4. После правки Markdown запусти линтер только на изменённых файлах.
   Рабочий каталог — тот, где рядом лежат корни `application` и `playbook`:

```text
markdownlint-cli2 --config .markdownlint-cli2.jsonc <изменённые файлы>
```

Конфиг: `../.markdownlint-cli2.jsonc` от корня `application`. Стандарт
Markdown скиллы и локальные инструкции агентов не покрывает.

## Как проверить результат

- Документ лежит по карте размещения.
- Ссылки открывают существующие цели и не ведут вниз по лестнице продукта.
- Нет второго определения того же факта в затронутых каталогах.
- `markdownlint-cli2` по конфигу проекта не оставил замечаний на изменённых
  файлах документации или плейбука.
