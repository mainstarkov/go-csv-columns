# CSV Columns

**[Попробовать демо](https://mainstarkov.github.io/portfolio/play/?project=go-csv-columns)**

Выбирает нужные столбцы из CSV и ставит их в указанном порядке. Подходит, когда из выгрузки нужно оставить только пару полей.

[Открыть демо](https://mainstarkov.github.io/go-csv-columns/)

## Возможности

- Ищет колонки по именам в строке заголовков.
- Пишет новый CSV в стандартный вывод, поэтому его можно сохранить перенаправлением.
- Сообщает об отсутствующих или повторяющихся заголовках.

## Скачать и запустить

**Требования.** Go 1.22+. Достаточно стандартной библиотеки.

Скачайте [ZIP исходников](https://github.com/mainstarkov/go-csv-columns/archive/refs/heads/main.zip) и откройте папку `go-csv-columns-main` **или** клонируйте репозиторий:

```sh
git clone https://github.com/mainstarkov/go-csv-columns.git
cd go-csv-columns
```

Выполните в этой папке:

```sh
go run . example.csv name city
```

Команды выполняются в терминале. Проект не запускает HTTP-сервер.

## Проверить работу

Из примера получатся строки `name,city` и `Ada,London`. Чтобы сохранить вывод, добавьте `> selection.csv`.

## Как устроено

`main.go` разбирает аргументы и обрабатывает CSV. `example.csv` содержит входные данные.
