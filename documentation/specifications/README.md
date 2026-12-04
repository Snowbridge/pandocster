# Спецификации

Прикладной контракт pandocster. Замысел продукта и выбор реализации здесь не пересказываются: на них стоят ссылки.

Внутренняя раскладка:

- `cli/index.md` — общие флаги, код завершения, версия;
- `cli/<command>/index.md` — контракт одной команды;
- `cli/<command>/flow.md` — шаги, если их больше, чем вмещает контракт команды;
- `platform/` — правила, общие для нескольких команд.

## Карта источников правды

| Тема | Источник |
| ---- | -------- |
| Общие флаги, код завершения, версия | [cli/index.md](cli/index.md) |
| Команда `init` | [cli/init/index.md](cli/init/index.md) |
| Команда `check` | [cli/check/index.md](cli/check/index.md) |
| Команда `prepare` | [cli/prepare/index.md](cli/prepare/index.md) |
| Шаги подготовки | [cli/prepare/flow.md](cli/prepare/flow.md) |
| Команда `build` | [cli/build/index.md](cli/build/index.md) |
| Шаги сборки | [cli/build/flow.md](cli/build/flow.md) |
| Команда `config` | [cli/config/index.md](cli/config/index.md) |
| Файл конфигурации | [platform/config.md](platform/config.md) |
| Договор дерева Markdown | [platform/markdown-tree.md](platform/markdown-tree.md) |
| Lua-фильтры | [platform/filters.md](platform/filters.md) |
| Журнал `--log` | [platform/logging.md](platform/logging.md) |
