# Log Processor

Многопоточный обработчик логов веб-сервера на Go.

## Требования
- Go 1.21+

## Запуск
```bash
go run main.go processor.go testdata/logs.csv
```

## Проверка race detector
```bash
go run -race main.go processor.go testdata/logs.csv
```

## Тесты
```bash
go test ./...
```

## Что делает программа
- Читает CSV-логи.
- Обрабатывает записи через worker pool.
- Фильтрует ошибки 4xx/5xx.
- Считает статистику.
- Выводит топ IP-адресов.