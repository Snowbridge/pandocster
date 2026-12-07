# build

Контракт команды `build`.

## Назначение

Готовит дерево и передаёт его [инструменту вёрстки][typesetting-tool]. С флагом `--prepared` подготовка пропускается, и
верстается уже лежащий каталог сборки.

## Синтаксис

```text
pandocster build [options] SRC [BUILD]
```

`BUILD` по умолчанию `./build`. Оба пути раскрываются и приводятся к абсолютным.

## Опции и аргументы

| Имя | Обязательность | Описание |
| --- | -------------- | -------- |
| `SRC` | да | Исходный каталог. При `--prepared` остаётся обязательным и не должен совпадать с `BUILD` |
| `BUILD` | нет | Каталог сборки, по умолчанию `./build`. При `--prepared` из него читаются Markdown и `resources` |
| `-t`, `--to` | да | Формат pandoc из закрытого списка ниже |
| `-f`, `--file-name` | нет | Имя результата без суффикса. Нет флага — имя текущего рабочего каталога |
| `-p`, `--preserve-build` | нет | Не удалять каталог сборки после успешной вёрстки |
| `--prepared` | нет | Не готовить дерево. Текст справки флага: `treat src as an already-prepared build directory` |
| `--log` | нет | Скрытый журнал, см. [общий контракт][cli] |

Форматы `--to`:

```text
ansi asciidoc asciidoc_legacy asciidoctor bbcode bbcode_fluxbb bbcode_hubzilla
bbcode_phpbb bbcode_steam bbcode_xenforo beamer biblatex bibtex chunkedhtml
commonmark commonmark_x context csljson djot docbook docbook4 docbook5 docx
dokuwiki dzslides epub epub2 epub3 fb2 gfm haddock html html4 html5 icml ipynb
jats jats_archiving jats_articleauthoring jats_publishing jira json latex man
markdown markdown_github markdown_mmd markdown_phpextra markdown_strict markua
mediawiki ms muse native odt opendocument opml org pdf plain pptx revealjs rst
rtf s5 slideous slidy tei texinfo textile typst vimdoc xml xwiki zimwiki
```

## Коды завершения

Общие коды — в [общем контракте][cli]. Успех печатает `Built document at:` и путь файла.

Ошибка сборки, в том числе ошибка подготовки, печатается на stderr. Прочее исключение внутри команды печатается как
`Unexpected error during build: …`. Не найден исполняемый файл вёрстки — ошибка сборки. Текст начинается с `Could not
find the pandoc executable`.

## Поток выполнения

Шаги — в [flow.md](flow.md).

## Инварианты

- Файл результата лежит в текущем рабочем каталоге, а не в каталоге сборки.
- Суффикс результата совпадает со строкой `--to`, а не с «удобным» расширением формата.
- Без `--preserve-build` успешная сборка удаляет каталог сборки.

## Трассировка вверх

- [Публикация из дерева Markdown][cap-publication]: `cap.markdown-publication`
- [ADR-26120402][prepares]
- [ADR-26120404][toolchain]
- NFR: [фильтры][filters], [конфигурация][config]

<!-- LINKS -->
[typesetting-tool]: ../../../glossary/terms/typesetting-tool.md
[cli]: ../index.md
[cap-publication]: ../../../product-intent/capability/markdown-publication.md
[prepares]: ../../../ADR/ADR-26120402-pandoc-renders-python-prepares.md
[toolchain]: ../../../ADR/ADR-26120404-external-toolchain.md
[filters]: ../../platform/filters.md
[config]: ../../platform/config.md
