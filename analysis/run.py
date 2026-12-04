"""Запуск всего конвейера:  python run.py --data ../data --out ../output"""
import argparse
import sys
import time
from pathlib import Path

import duckdb

from pipeline import aggregate, clean, load, sql_report, storage, timing, viz


def main() -> None:
    # Консоль Windows по умолчанию не utf-8: без этого print() с кириллицей падает при перенаправлении.
    sys.stdout.reconfigure(encoding="utf-8")
    ap = argparse.ArgumentParser()
    ap.add_argument("--data", default="../data", help="каталог с *.jsonl от сборщика")
    ap.add_argument("--out", default="../output", help="каталог для parquet и графиков")
    args = ap.parse_args()
    out = Path(args.out)

    print("=== 4. Импорт ===")
    raw = load.load_jsonl(args.data)
    load.describe(raw)

    print("\n=== 5. Очистка ===")
    df, report = clean.clean(raw)
    for step, count in report.items():
        print(f"  {step}: {count}")
    print("  итого строк:", df.height)

    print("\n=== 6. Агрегация ===")
    for title, table in aggregate.aggregations(df).items():
        print(f"\n{title}")
        print(table)

    print("\n=== 7. Parquet ===")
    parquet = storage.save_parquet(df, out / "clean.parquet")
    print("  сохранено:", parquet, f"({parquet.stat().st_size} байт)")

    print("\n=== 8. DuckDB (SQL) против Polars ===")
    result = duckdb.connect().execute(sql_report.QUERY.format(path=parquet.as_posix())).pl()
    print(result)
    t_polars = timing.median_time(lambda: sql_report.polars_equivalent(df))
    t_duck = timing.median_time(lambda: duckdb.connect().execute(sql_report.QUERY.format(path=parquet.as_posix())).fetchall())
    print(f"  Polars (в памяти): {t_polars*1000:.2f} мс   DuckDB (из parquet): {t_duck*1000:.2f} мс")

    print("\n=== 9. Визуализация ===")
    for path in viz.make_charts(df, out):
        print("  график:", path)


if __name__ == "__main__":
    start = time.perf_counter()
    main()
    print(f"\nготово за {time.perf_counter() - start:.1f} с")
