# Config

Команда `config` без своих параметров печатает имя эффективного
конфига и больше ничего не делает.

Компонент опирается на [повторяемую подготовку публикации][setup]
и на [публикацию из дерева Markdown][publication]. Общие флаги
и коды возврата задаёт [Bootstrap][bootstrap]. Имя эффективного
конфига задаёт [ConfigStore][configstore]. Язык консольного вывода
задаёт [ADR-26122903][lang].

## Контракт

### Вход

Получает управление от [Bootstrap][bootstrap] после открытия
[Logger][logger] и чтения параметров в [ConfigStore][configstore].

Своих параметров команда не принимает. Общие флаги действуют
по правилам Bootstrap.

### Выход

Печатает на stdout одну строку на английском: имя эффективного
конфига. Если ConfigStore выбрал файл, печатает путь этого файла
так, как ConfigStore его хранит. Если файл не выбран, печатает
`built-in defaults`.

Завершает команду кодом `0`. Ошибки чтения параметров обрабатывает
Bootstrap до вызова команды.

## Алгоритм

1. Получает от ConfigStore имя эффективного конфига.
2. Печатает это имя одной строкой на stdout.
3. Возвращает код `0`.

## Ссылки

- [ADR-26122903][lang] — английский консольный вывод
- [ADR-26122602][cli] — дерево команд
- [Архитектура][architecture] — компонент ConfigCommand

<!-- LINKS -->

[setup]: ../../product-intent/capability/authoring-setup.md
[publication]: ../../product-intent/capability/markdown-publication.md
[bootstrap]: ../bootstrap.md
[configstore]: ../platform/configstore.md
[logger]: ../platform/logger.md
[lang]: ../../ADR/ADR-26122903-english-cli-console.md
[cli]: ../../ADR/ADR-26122602-cobra-pflag-cli.md
[architecture]: ../../architecture/README.md
