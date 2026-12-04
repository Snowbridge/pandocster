# Capability

Устойчивая способность продукта закрывать один класс проблем стейкхолдера, а не отдельная функция или команда.

## Определение

[Capability][capability] описывает, что продукт умеет для [стейкхолдера][stakeholder] устойчиво, при смене реализации.
Граница — класс проблем и исход, а не перечень команд, экранов или эндпоинтов.

Scope: `process`

## Синонимы

- способность

## Запрещённые смешения

- Не команда CLI и не флаг.
- Не [ключевой сценарий][key-scenario]: сценарий живёт внутри capability.
- Не прикладной контракт команды: контракт лежит ниже по лестнице документов.

## Чем не является

- Не [бизнес-цель][business-goal] и не [бизнес-драйвер][business-driver].
- Не [архитектурное решение][architecture-decision].

<!-- LINKS -->
[capability]: capability.md
[stakeholder]: stakeholder.md
[key-scenario]: key-scenario.md
[business-goal]: business-goal.md
[business-driver]: business-driver.md
[architecture-decision]: architecture-decision.md
