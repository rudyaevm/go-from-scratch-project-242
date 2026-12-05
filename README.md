# Анализатор размера диска (Go)

[![hexlet-check](https://github.com/rudyaevm/go-from-scratch-project-242/actions/workflows/hexlet-check.yml/badge.svg)](https://github.com/rudyaevm/go-from-scratch-project-242/actions)

Консольная утилита, которая считает размер файла или директории с флагами рекурсивного обхода, человекочитаемого формата и учёта скрытых файлов.

Учебный проект Хекслета: https://ru.hexlet.io/programs/go-from-scratch


## Стек

- Go

## Установка

<!-- Опишите установку: клонирование, зависимости, переменные окружения -->

```bash
git clone https://github.com/rudyaevm/go-from-scratch-project-242.git
cd go-from-scratch-project-242
```

## Использование

Обычный подсчет размера:

```bash
./bin/hexlet-path-size testdata/
```

Человекочитаемый формат:

```bash
./bin/hexlet-path-size -H testdata/
```

Учет скрытых файлов:

```bash
./bin/hexlet-path-size -H -a testdata/
```

Рекурсивный подсчет всех файлов, включая скрытые:

```bash
./bin/hexlet-path-size -H -a -r testdata/
```

Просмотр справки:

```bash
./bin/hexlet-path-size -h
```

## Демонстрация работы

[Посмотреть запись Asciinema](https://github.com/rudyaevm/go-from-scratch-project-242/blob/main/demo.cast)
---

<details>
<summary>Автоматические тесты Хекслета</summary>

Тесты запускаются на каждый коммит. За запуск отвечает файл `.github/workflows/hexlet-check.yml` — не удаляйте и не переименовывайте ни его, ни репозиторий.

</details>

## О Хекслете

[Хекслет](https://ru.hexlet.io/) — школа программирования: авторские программы обучения с практикой, поддержкой наставников и реальными проектами, которые остаются в резюме. Этот репозиторий — один из таких проектов.
