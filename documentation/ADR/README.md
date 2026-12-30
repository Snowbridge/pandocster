# ADR

Журнал [архитектурных решений]. Одно решение — один файл. Имя файла не
меняется при смене статуса.

| Файл | Решение |
| ---- | ------- |
| [ADR-26120405] | Маркеры подготовки читают Lua-фильтры |
| [ADR-26120407] | Нумераторы размечаются скобками `{{ }}` |
| [ADR-26122601] | Код pandocster пишут на Go |
| [ADR-26122602] | CLI строят на Cobra и pflag |
| [ADR-26122603] | YAML читает viper, склейку ведёт ConfigStore |
| [ADR-26122604] | Консольный UI реализуют на pterm |
| [ADR-26122605] | Журнал выполнения пишут на log/slog |
| [ADR-26122901] | Markdown разбирают через goldmark v2 |
| [ADR-26122902] | Код Go раскладывают по компонентам модели |
| [ADR-26122903] | CLI печатает консольный вывод на английском |
| [ADR-26123001] | Флаг с умолчанием pflag не задают в YAML |

<!-- LINKS -->
[архитектурных решений]: ../glossary/terms/architecture-decision.md
[ADR-26120405]: ADR-26120405-lua-marker-contract.md
[ADR-26120407]: ADR-26120407-numerator-brace-marker.md
[ADR-26122601]: ADR-26122601-go-implementation-language.md
[ADR-26122602]: ADR-26122602-cobra-pflag-cli.md
[ADR-26122603]: ADR-26122603-viper-yaml-config.md
[ADR-26122604]: ADR-26122604-pterm-console-ui.md
[ADR-26122605]: ADR-26122605-slog-runtime-logging.md
[ADR-26122901]: ADR-26122901-goldmark-markdown-parser.md
[ADR-26122902]: ADR-26122902-go-package-layout.md
[ADR-26122903]: ADR-26122903-english-cli-console.md
[ADR-26123001]: ADR-26123001-pflag-defaults-skip-yaml.md
