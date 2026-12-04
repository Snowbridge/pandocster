# AGENTS.md

Инструкции для агентов, которые меняют этот репозиторий.
Пользовательский обзор — в [README.md](README.md).
Поведение команд и дерева Markdown — в спецификациях, не в этом файле.

## Что это

`pandocster` (версия в [pyproject.toml](pyproject.toml)) — CLI вокруг
[pandoc](https://pandoc.org/). Зачем продукт устроен так — в
[замысле](documentation/product-intent/README.md). Контракт команд — в
[спецификациях](documentation/specifications/README.md).

Точка входа: `pandocster = cli.entrypoint:main`.
Python ≥ 3.10. Зависимости: `click`, `pyyaml`.
Внешние инструменты не вшиваются: пороги версий — в
[ADR-26120404](documentation/ADR/ADR-26120404-external-toolchain.md).

## Язык

Отвечай пользователю по-русски, пока он явно не попросит другой язык.
Идентификаторы, команды, пути и сообщения CLI оставляй как в коде.
Комментарии в существующем коде не переписывай «для единообразия».
Документы в `documentation/` пиши по-русски.

## Куда класть правду

Лестница и каталоги — в [documentation/README.md](documentation/README.md).

| Вопрос | Куда |
| --- | --- |
| Что означает слово | `documentation/glossary/` |
| Зачем продукт | `documentation/product-intent/` |
| Как устроена система | `documentation/architecture/` |
| Почему выбрали так | `documentation/ADR/` |
| Что делает команда | `documentation/specifications/` |
| Как это исполнено | `src/` |

Код не обгоняет спецификацию. Спецификация не обгоняет capability.
Значимый выбор, который дорого откатить, — отдельный ADR.
Факт, который уже записан в источнике правды, второй раз не переписывается:
ставится ссылка.

## Слои кода

CLI и бизнес-логика разделены. Не клади логику в обработчики Click.
Почему так — в
[ADR-26120403](documentation/ADR/ADR-26120403-click-cli-service-split.md).

| Слой | Где | Ответственность |
| --- | --- | --- |
| CLI | `src/cli/<command>.py` | аргументы, опции, `echo`, `SystemExit` |
| Команды | `src/service/commands/<command>.py` | подготовка дерева, вызов pandoc, ошибки |
| Конфиг | `src/config/` | схема (`schema.py`) и разбор YAML (`load.py`) |
| Общее | `src/service/` | обход `.md`, subprocess, лог `--log` |
| Фильтры | `src/pandoc-filters/*.lua` | маркеры, якоря, пустые абзацы, разрывы страниц |

Новая команда — два файла с одним смыслом имени:
`src/cli/<name>.py` и `src/service/commands/<name>.py`.
CLI-модуль импортируется из `src/cli/entrypoint.py`, иначе команда не
зарегистрируется. `prepare` скрыта (`hidden=True`); не показывай её в
`--help`, если задача этого не требует.

Пакет `src/pandocster/` почти пустой. Рабочий код живёт в `cli`, `config`,
`service` и `pandoc-filters`, которые setuptools находит из `src/`.
Не переноси их под `pandocster` без отдельной задачи на смену импортов и
`[project.scripts]`.

Контракт маркеров и порядка фильтров —
[ADR-26120405](documentation/ADR/ADR-26120405-lua-marker-contract.md)
и [фильтры](documentation/specifications/platform/filters.md).
Менять Python и Lua врозь нельзя.

Внешние процессы запускай только через `Runner` из
`src/service/subprocess_runner.py`. Почему на Windows так —
[ADR-26120406](documentation/ADR/ADR-26120406-windows-subprocess.md).
В тестах подменяй runner, не вызывай pandoc, `dot` и `mmdc` по-настоящему.

## Документ-пример

`docs/` — исходники, которые сама утилита умеет собирать, а не документация
продукта. Правила дерева для автора публикации —
[договор дерева](documentation/specifications/platform/markdown-tree.md).

Не «улучшай» статьи в `docs/article/` попутно с правкой CLI.
Шаблоны, которые `init` кладёт в чужой проект, лежат в
`src/pandocster/init_templates/`. Их состав фиксирует
[спека init](documentation/specifications/cli/init/index.md).

## Как менять код

- Одна функция — одна ответственность. Повтор второй раз выноси в функцию,
  не копируй блок.
- Сигнатуры публичных функций типизируй. `from __future__ import annotations`
  уже принят в модулях.
- Длина строки — 88. Линтер — только Ruff (`E`, `F`, `I`). Не добавляй
  flake8, black, isort.
- Формат Markdown в репозитории — CommonMark, без нарушений markdownlint:
  пустая строка вокруг заголовков и списков, один завершающий перевод строки.
  Для `documentation/` длина строки — 120, ссылки reference-style.
- Не ослабляй проверки версий pandoc и Lua и не меняй смысл `_index.md`,
  якорей и `999-reflinks.md` без теста, который фиксирует новое поведение,
  и без правки спецификации в том же изменении.
- `init` не должен затирать непустой каталог без `--force`.
  `--agents` — отдельный режим: он пишет только `AGENTS.md` и скилл и может
  работать в непустом каталоге. Это не обход `--force`.
- `config create` не должен затирать существующий файл без `--force`.

## Проверки

Окружение: `.venv`. Установка: `pip install -e ".[dev]"`.

Перед завершением задачи, которая трогает Python:

```bash
ruff check src tests
ruff format --check src tests
mypy src
pytest
```

`pytest` уже включает `--strict-markers` и `--cov=src`
([pyproject.toml](pyproject.toml), секция `[tool.pytest.ini_options]`).
Тесты лежат в `tests/test_<область>.py`. Общие фикстуры — в
`tests/conftest.py` (`write_file`). Внешние CLI мокай через `Runner` или
`monkeypatch`.

Перед завершением правки Markdown в `documentation/`:

```bash
npx markdownlint-cli2
```

Pre-commit (`.pre-commit-config.yaml`): `ruff`, `ruff-format`, `mypy`,
`check-added-large-files`, `end-of-file-fixer`, `trailing-whitespace`.

## Чего не делать

- Не коммить `.venv/`, `build/`, `dist/`, кэши, `.coverage`, локальный
  `pandocster.yaml`.
- Не вызывать pandoc из CLI-слоя напрямую.
- Не менять порядок фильтров и формат маркеров `@header-offset` / `@anchor`
  в одном месте: Python пишет маркеры, Lua их читает.
- Не переименовывай `999-reflinks.md`: сборка сортирует файлы по имени, и
  этот файл должен идти последним. Это контракт
  [договора дерева](documentation/specifications/platform/markdown-tree.md).
- Не добавляй зависимость без причины. Диаграммы остаются внешними CLI.
- Не копируй в этот файл правила подготовки, конфига и флагов. Они живут в
  спецификациях.
