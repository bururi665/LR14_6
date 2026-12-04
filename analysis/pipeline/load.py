"""Шаг 4. Импорт JSON Lines (результат Go-сборщика) в Polars."""
from pathlib import Path

import polars as pl


def load_jsonl(data_dir: str | Path) -> pl.DataFrame:
    files = sorted(Path(data_dir).glob("*.jsonl"))
    if not files:
        raise FileNotFoundError(f"в {data_dir} нет *.jsonl — сначала запустите Go-сборщик")
    frames = [pl.read_ndjson(f, infer_schema_length=None) for f in files if f.stat().st_size > 0]
    return pl.concat(frames, how="diagonal_relaxed")


def describe(df: pl.DataFrame) -> None:
    """Первые 5 строк, типы, число строк и пропуски."""
    print(df.head(5))
    print("\nстрок:", df.height, " колонок:", df.width)
    print("типы:", dict(df.schema))
    nulls = {c: n for c, n in zip(df.columns, df.null_count().row(0)) if n}
    print("пропуски:", nulls or "нет")
