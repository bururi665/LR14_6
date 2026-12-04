"""Шаг 7. Сохранение очищенных данных в Parquet (один файл)."""
from pathlib import Path

import polars as pl


def save_parquet(df: pl.DataFrame, path: str | Path) -> Path:
    path = Path(path)
    path.parent.mkdir(parents=True, exist_ok=True)
    df.write_parquet(path, compression="zstd")
    return path
