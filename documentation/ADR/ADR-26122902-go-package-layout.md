# ADR-26122902: Код Go раскладывают по компонентам модели

## Статус

✅ **Принято**

## Контекст

[ADR-26122601][go] выбирает Go. Архитектурная модель уже делит
приложение на платформу, CLI, Bootstrap и домен. Исходного кода Go ещё
нет, поэтому раскладку пакетов нужно закрепить до первой реализации.

Плейбук требует группировать код по назначению: каталоги должны сразу
показывать части приложения. Один прикладной компонент модели несёт
одну ответственность. Библиотеки Cobra, viper, pterm и `log/slog`
закрыты фасадами соответствующих компонентов.

Путь модуля совпадает с репозиторием продукта:
`https://github.com/Snowbridge/pandocster`.

## Решение

Модуль Go называют `github.com/Snowbridge/pandocster`. Исполняемый
файл собирают из `cmd/pandocster`. Функция `main` передаёт argv в
Bootstrap и больше ничего не делает.

Прикладной код кладут в `internal/`. Один `ApplicationComponent`
модели получает один пакет. Каталоги повторяют папки модели:
`platform`, `cli`, `bootstrap` и `domain`.

Имена пакетов пишут строчными английскими словами. Имя пакета
совпадает с именем компонента после приведения к нижнему регистру.
Исключения:

- пакет команды `init` называют `initcmd`;
- `NumeratorGenerator` и `NumeratorNamedValuesReplacer` живут в одном
  пакете `numerator`, потому что делят словарь маркеров и общий код;
- `PreparationPipelineExecutor` кладут в пакет `pipeline`;
- версию утилиты возвращает пакет `internal/version`: это не
  компонент модели, пакет только отдаёт зашитую строку версии.

Раскладка пакетов:

```text
cmd/pandocster
internal/version
internal/bootstrap
internal/platform/configstore
internal/platform/consoleui
internal/platform/logger
internal/platform/clirunner
internal/cli/build
internal/cli/initcmd
internal/cli/config
internal/cli/check
internal/domain/markdownwalker
internal/domain/preparation/pipeline
internal/domain/preparation/processors/crosslinks
internal/domain/preparation/processors/variables
internal/domain/preparation/processors/numerator
internal/domain/preparation/processors/mermaid
internal/domain/preparation/processors/graphviz
internal/domain/preparation/processors/clidiagram
internal/domain/preparation/processors/headeroffset
internal/domain/pandocfilters
internal/domain/cmdline
internal/domain/layout
```

Каждый обработчик подготовки сам вызывает goldmark. Общий пакет
разбора Markdown на этом шаге не вводят.

Зависимости пакетов повторяют связи модели. Bootstrap один читает
argv. ConfigStore один отдаёт эффективные параметры. ConsoleUI один
вызывает pterm. Logger один выбирает обработчики журнала. CliRunner
один запускает процессы. CommandLineBuilder собирает командную строку
и не запускает процесс. Команды CLI вызывают домен и не разбирают
argv. Конвейер подготовки знает порядок шагов и MarkdownWalker.
Обработчик шага видит один файл.

Lua-фильтры и инструкции агента хранят как встраиваемые файлы пакетов
`pandocfilters` и `initcmd`. Отдельные Go-пакеты для них не заводят.

## Аргументация

Раскладка по компонентам модели сохраняет границы ответственности и
делает дерево каталогов картой системы.

| Альтернатива | Почему не выбрана |
| ------------ | ----------------- |
| Один пакет на папку модели | Смешивает разные компоненты в одном пакете. |
| Плоский список пакетов в `internal/` | Каталоги перестают повторять папки модели. |
| Отдельный пакет на каждый нумератор | Дублирует общий код маркеров нумератора. |
| Общий пакет разбора Markdown | Пока достаточно вызова goldmark внутри обработчика. |

## Последствия

### Позитивные

- По каталогу видно, какой компонент модели реализует пакет.
- Фасады платформы остаются единственными точками вызова библиотек.
- Нумераторы делят общий код без второго пакета с тем же словарём.

### Негативные

- Пакетов больше, чем у плоской раскладки.
- Перенос компонента в модели потребует переноса пакета.

### Компромиссы

- Общий пакет Markdown откладывают, пока обработчикам хватает своего
  вызова goldmark.
- Публичный Go API вне `internal/` это решение не вводит.

## Ссылки

- [ADR-26122601][go] — язык реализации
- [ADR-26122602][cli] — Bootstrap и разбор argv
- [ADR-26122603][config] — фасад ConfigStore
- [ADR-26122604][ui] — фасад ConsoleUI
- [ADR-26122605][log] — фасад Logger
- [ADR-26122901][markdown] — разбор Markdown через goldmark
- [Архитектура][architecture] — компоненты приложения

<!-- LINKS -->

[go]: ADR-26122601-go-implementation-language.md
[cli]: ADR-26122602-cobra-pflag-cli.md
[config]: ADR-26122603-viper-yaml-config.md
[ui]: ADR-26122604-pterm-console-ui.md
[log]: ADR-26122605-slog-runtime-logging.md
[markdown]: ADR-26122901-goldmark-markdown-parser.md
[architecture]: ../architecture/README.md
