<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/brand/qedran/svg/vertical-dark.svg">
    <img src="docs/brand/qedran/svg/vertical-light.svg" width="224" alt="QEDRAN — Quod Erat Demonstrandum.">
  </picture>
</p>

<h1 align="center">Designed for AI. Verified by mathematics.</h1>

[English](README.md) · [Руководство по языку](rattle/docs/GUIDE.md) · [Результаты проверок](VERIFICATION.md) · [Фирменный стиль](BRAND.md)

Qedran — независимый исследовательский язык системного программирования для работы с ИИ-агентами. Проект основан на [Rattle от Anthropic](UPSTREAM.md). У проекта нет официальной связи с Anthropic.

Агент может предложить программу и формальное описание её поведения. [AnTT](antt/README.md) проверяет доказательство конкретного свойства при заданных допущениях. Например, [доказательство для функции max](rattle/tests/programs/separate/a/proofs/Lib.antt#L21-L22) охватывает все пары байтов. Корректность всего компилятора остаётся открытым вопросом.

## Начало работы

Сначала прочитайте [инструкцию по сборке](BUILD.md) и [ограничения проверок](VERIFICATION.md). В исходном дереве нет готового компилятора. Если у вас уже есть проверенный исполняемый файл по пути `rattle/build/rattle`, запустите `./bin/qedran --help`. Команда `./bin/rattle` ведёт к тому же файлу. Для сценариев с прежним именем `bin/rattler` обновите путь.

Исходные пакеты, журналы и статьи могут содержать прежнее имя Rattler Lang. [План перехода](docs/MIGRATION.md) сохраняет происхождение файлов и контрольные суммы. Лицензия [Apache-2.0](LICENSE), сведения об авторах в [NOTICE](NOTICE).
