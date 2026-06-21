# Downloads Cleaner

Downloads Cleaner — небольшой CLI-инструмент на Go, который сортирует файлы из папки Downloads по категориям: документы, изображения, архивы, видео, аудио, код, установщики и прочее.

Программа просматривает только файлы в корне выбранной папки, не заходит в подпапки, не трогает директории, скрытые файлы и временные файлы загрузок.

## Что делает программа

- По умолчанию обрабатывает `~/Downloads`.
- Раскладывает файлы по папкам внутри выбранной директории:
  - `Documents`
  - `Images`
  - `Archives`
  - `Videos`
  - `Audio`
  - `Code`
  - `Installers`
  - `Other`
- Переименовывает файлы, похожие на скриншоты, в формат `YYYY-MM-DD_HH-MM.ext`.
- Никогда не перезаписывает существующие файлы: при конфликте добавляет суффикс `_1`, `_2` и так далее.
- В конце печатает статистику: сколько файлов найдено, сколько проигнорировано, сколько перемещено, какие расширения встретились и сколько файлов попало в каждую категорию.

## Как запустить

Обычный запуск для папки по умолчанию `~/Downloads`:

```bash
go run .
```

Сначала рекомендуется запустить в режиме проверки без перемещения файлов:

```bash
go run . --dry-run
```

Запуск для конкретной папки с подробным выводом:

```bash
go run . --dir ~/Downloads --verbose
```

## Чем отличаются эти команды

```bash
go run .
```

Запускает программу для папки по умолчанию `~/Downloads` и реально перемещает файлы.

```bash
go run . --dry-run
```

Запускает программу для папки по умолчанию `~/Downloads`, но ничего не перемещает. Только показывает, что было бы сделано, и печатает итоговую статистику.

```bash
go run . --dir ~/Downloads --verbose
```

Запускает программу для явно указанной папки `~/Downloads`, реально перемещает файлы и дополнительно печатает подробности: почему файл попал в конкретную категорию, какие директории или временные файлы были пропущены, как переименованы скриншоты.

## Как собрать бинарник

```bash
go build -o downloads-cleaner
```

После сборки:

```bash
./downloads-cleaner --dry-run
./downloads-cleaner --dir ~/Downloads --verbose
```

## Пример вывода

Обычный режим:

```text
Moved: /Users/user/Downloads/report.pdf -> /Users/user/Downloads/Documents/report.pdf
Moved: /Users/user/Downloads/Screenshot (521).png -> /Users/user/Downloads/Images/2026-06-22_18-45.png

Summary:
Files in root: 5
Files to process: 4
Ignored files: 1
Skipped directories: 3
Moved files: 4
Renamed screenshots: 1
Errors: 0
Found formats:
  .pdf: 1
  .png: 1
  .zip: 2
Moved by category:
  Archives: 2
  Documents: 1
  Images: 1
```

Dry-run режим:

```text
Would move: /Users/user/Downloads/report.pdf -> /Users/user/Downloads/Documents/report.pdf
Would move: /Users/user/Downloads/Screenshot (521).png -> /Users/user/Downloads/Images/2026-06-22_18-45.png

Summary:
Files in root: 2
Files to process: 2
Ignored files: 0
Skipped directories: 0
Would move files: 2
Renamed screenshots: 1
Errors: 0
Found formats:
  .pdf: 1
  .png: 1
Would move by category:
  Documents: 1
  Images: 1
```

Verbose режим дополнительно объясняет, почему файл попал в конкретную категорию.

## Важно

Перед реальным запуском рекомендуется сначала выполнить:

```bash
go run . --dry-run
```

Так можно проверить, какие перемещения программа собирается сделать, не изменяя файлы.
