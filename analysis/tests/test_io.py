"""Загрузка, Parquet, DuckDB-отчёт, замер времени и графики."""
import json

import duckdb
import polars as pl
import pytest

from pipeline.clean import clean
from pipeline.load import load_jsonl
from pipeline.sql_report import QUERY, polars_equivalent
from pipeline.storage import save_parquet
from pipeline.timing import median_time
from pipeline.viz import make_charts
from tests.data import RAW


def write_jsonl(path, rows):
    path.write_text("\n".join(json.dumps(r, ensure_ascii=False) for r in rows) + "\n", encoding="utf-8")


def test_load_skips_empty_files_and_merges_schemas(tmp_path):
    write_jsonl(tmp_path / "a.jsonl", [{"shop": "a", "sku": "x", "name": "n", "price": 10, "collected_at": "t"}])
    # во втором файле цена null — схема другая, concat всё равно должен пройти
    write_jsonl(tmp_path / "b.jsonl", [{"shop": "b", "sku": "x", "name": "n", "price": None, "collected_at": "t"}])
    (tmp_path / "empty.jsonl").write_text("", encoding="utf-8")
    df = load_jsonl(tmp_path)
    assert df.height == 2 and df["price"].null_count() == 1


def test_load_without_files(tmp_path):
    with pytest.raises(FileNotFoundError):
        load_jsonl(tmp_path)


def test_parquet_roundtrip_and_duckdb_matches_polars(tmp_path):
    df, _ = clean(RAW)
    path = save_parquet(df, tmp_path / "out" / "clean.parquet")
    assert pl.read_parquet(path).equals(df)
    sql = duckdb.sql(QUERY.format(path=path.as_posix())).pl()
    expected = polars_equivalent(df)
    assert sql["sku"].to_list() == expected["sku"].to_list()
    assert sql["spread"].to_list() == expected["spread"].to_list()


def test_median_time_counts_calls():
    calls = []
    assert median_time(lambda: calls.append(1), repeats=5) >= 0
    assert len(calls) == 6  # прогрев + 5 замеров


def test_charts_written(tmp_path):
    df, _ = clean(RAW)
    paths = make_charts(df, tmp_path)
    assert [p.name for p in paths] == ["price_by_shop.png", "price_over_time.png"]
    assert all(p.stat().st_size > 0 for p in paths)
