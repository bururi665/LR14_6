# Лабораторная работа №14 — Сбор и анализ данных: Go → Polars → DuckDB

**Студент:** Ву Тьен Минь
**Группа:** 221331
**Вариант:** 6 — цены товаров в магазинах

---

## Описание

Сборщик на Go параллельно опрашивает источник (HTML-страницы магазинов), складывает записи в JSON Lines пачками, а конвейер на
Python очищает данные в Polars, сохраняет в Parquet, строит отчёт в DuckDB и рисует графики.
Поля записи: артикул, название, цена, магазин. Для работы без интернета есть локальный мок-источник (`collector/cmd/mockserver`,
порт 8099) с «грязными» данными: дубли, пропуски, нечисловые значения.

## Стек технологий

- **Сбор:** Go (горутины, каналы, graceful shutdown)
- **Анализ:** Python, Polars, DuckDB, Parquet (pyarrow), Matplotlib
- **Тесты:** `go test`, pytest

## Архитектура

```
mockserver → collector (Go) → data/*.jsonl → Polars (загрузка, очистка, агрегаты)
           → clean.parquet → DuckDB (SQL) → графики (Matplotlib)
```

## Выполненные задания

| № | Задание | Статус | Где |
|---|---|---|---|
| 1 | Сборщик на Go, параллельный опрос, JSON Lines | ✅ | `collector/collector.go`, `collector/source.go` |
| 2 | Буфер-канал и пакетная запись (N записей или T секунд) | ✅ | `collector/collector.go` |
| 3 | Graceful shutdown по SIGINT/SIGTERM | ✅ | `collector/main.go` |
| 4 | Загрузка в Polars, типы, пропуски | ✅ | `analysis/pipeline/load.py` |
| 5 | Очистка: дубликаты, пропуски, типы | ✅ | `analysis/pipeline/clean.py` |
| 6 | Агрегаты SUM/AVG/MIN/MAX/COUNT | ✅ | `analysis/pipeline/aggregate.py` |
| 7 | Сохранение в Parquet | ✅ | `analysis/pipeline/storage.py` |
| 8 | SQL в DuckDB и сравнение времени с Polars | ✅ | `analysis/pipeline/sql_report.py`, `timing.py` |
| 9 | Два графика: price_by_shop.png, price_over_time.png | ✅ | `analysis/pipeline/viz.py` |
| 10 | README с архитектурой и запуском | ✅ | `README.md` |

## Установка и запуск

Нужны Go 1.22+ и Python 3.10+.

```bash
git clone https://github.com/bururi665/LR14_6.git
cd LR14_6
pip install -r analysis/requirements.txt
python run_demo.py
```

`run_demo.py` собирает Go-программы, запускает мок-источник, 20 секунд собирает данные и запускает конвейер.
Результаты — в `data/` и `output/`.

По шагам:

```bash
cd collector && go run ./cmd/mockserver                                        # терминал 1
cd collector && go run . -duration 20s -interval 8s -out ../data -flush 2s     # терминал 2
cd analysis && python run.py --data ../data --out ../output
```

## Структура проекта

```
collector/       # Go: сборщик, разбор источника, мок-сервер
analysis/        # Python: pipeline/ (load, clean, aggregate, storage, sql_report, timing, viz), run.py, tests/
run_demo.py      # запуск всего конвейера одной командой
```

## Тесты

```bash
cd collector && go test ./... && cd ..
cd analysis && pytest
```

**Результат:** Go: 7 тестов, Python: 7 тестов — все прошли
