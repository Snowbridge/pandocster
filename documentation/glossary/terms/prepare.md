# Подготовка дерева

Преобразование исходного дерева Markdown в каталог сборки без изменения
исходников.

## Определение

Подготовка дерева копирует исходники в [каталог сборки][build-directory],
расставляет [смещение заголовков][header-offset] и [якорь файла][anchor],
выполняет [подстановку переменных][variable-substitution] и
[нумераторы][numerator], собирает картинки и перекрёстные ссылки и при
включённых инструментах заменяет диаграммы на изображения.
[Рабочий каталог][working-directory] не изменяется.

Scope: `product`

## Синонимы

- prepare

## Запрещённые смешения

- Не вёрстка: вёрстку делает [инструмент вёрстки][typesetting-tool].
- Не правка файлов автора на месте.

## Чем не является

- Не скрытая команда как единственный способ запуска: ту же подготовку
  выполняет сборка документа, если не сказано пропустить её.
- Не проверка версий внешних программ.

<!-- LINKS -->
[working-directory]: working-directory.md
[build-directory]: build-directory.md
[header-offset]: header-offset.md
[anchor]: anchor.md
[variable-substitution]: variable-substitution.md
[numerator]: numerator.md
[typesetting-tool]: typesetting-tool.md
