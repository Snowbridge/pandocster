# Размещение артефактов

| Слой / тип артефакта | Хранилище и путь / ссылка | Область покрытия | Внутренняя организация |
| --- | --- | --- | --- |
| `product-intent` | репозиторий `application`, `documentation/product-intent/` | весь слой | [README замысла][INTENT] |
| `architecture` | репозиторий `application`, `documentation/architecture/` | весь слой | [README архитектуры][ARCH] |
| `ADR` | репозиторий `application`, `documentation/ADR/` | весь слой | [журнал ADR][ADR] |
| `specifications` | репозиторий `application`, `documentation/specifications/` | весь слой | [README спецификаций][SPEC] |
| `application` | репозиторий `application`, весь код продукта | весь слой | [ADR-26122902][layout] |
| `glossary` | репозиторий `application`, `documentation/glossary/` | весь слой | [индекс глоссария][GLOSSARY] |
| `playbook` | репозиторий `playbook`, корень репозитория | весь слой | [README плейбука][PLAYBOOK] |

<!-- LINKS -->

[PRINCIPLE]: ../../../../playbook/principles/product-profile.md
[TOPOLOGY]: ../../../../playbook/workflow/repository-topology.md
[INTENT]: ../README.md
[ARCH]: ../../architecture/README.md
[ADR]: ../../ADR/README.md
[SPEC]: ../../specifications/README.md
[GLOSSARY]: ../../glossary/index.md
[PLAYBOOK]: ../../../../playbook/README.md
[layout]: ../../ADR/ADR-26122902-go-package-layout.md
