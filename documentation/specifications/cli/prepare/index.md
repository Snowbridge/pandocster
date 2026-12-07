# prepare

Контракт скрытой команды `prepare`.

## Назначение

Готовит [каталог сборки][build-directory] из дерева Markdown и на этом останавливается. Вёрстку не вызывает.

Команда скрыта и в `--help` не показывается.

## Синтаксис

```text
pandocster prepare [options] SRC [BUILD]
```

`BUILD` по умолчанию `./build`. Оба пути раскрываются (`~` и `.`) и приводятся к абсолютным.

## Опции и аргументы

| Имя | Обязательность | Описание |
| --- | -------------- | -------- |
| `SRC` | да | Исходный каталог |
| `BUILD` | нет | Каталог сборки, по умолчанию `./build` |
| `-V`, `--variable` | нет | Повторяемая. См. [дополнение карты `variables`][variables-cli] |
| `--log` | нет | Скрытый журнал, см. [общий контракт][cli] |

## Коды завершения

Общие коды — в [общем контракте][cli]. Успех дополнительно печатает `Prepared build directory at:` и абсолютный путь
каталога сборки.

Ошибка подготовки печатается на stderr. Прочее исключение внутри команды печатается как `Unexpected error during
prepare: …`.

## Поток выполнения

Шаги — в [flow.md](flow.md).

## Инварианты

- Исходный каталог не изменяется.
- Команда не вызывает pandoc.

## Трассировка вверх

- [Публикация из дерева Markdown][cap-publication]: `cap.markdown-publication`
- [ADR-26120402][prepares]
- [ADR-26120403][click-split]

<!-- LINKS -->
[build-directory]: ../../../glossary/terms/build-directory.md
[variables-cli]: ../../platform/config.md#дополнение-с-командной-строки
[cli]: ../index.md
[cap-publication]: ../../../product-intent/capability/markdown-publication.md
[prepares]: ../../../ADR/ADR-26120402-pandoc-renders-python-prepares.md
[click-split]: ../../../ADR/ADR-26120403-click-cli-service-split.md
