"""Шаг 8. Запрос DuckDB к Parquet: фильтрация + группировка + сортировка."""
import polars as pl

QUERY = """
SELECT sku,
       COUNT(DISTINCT shop)         AS shops,
       ROUND(MIN(price), 2)         AS min_price,
       ROUND(MAX(price), 2)         AS max_price,
       ROUND(MAX(price) - MIN(price), 2) AS spread
FROM '{path}'
WHERE price >= 2000
GROUP BY sku
ORDER BY spread DESC, sku
LIMIT 10
"""


def polars_equivalent(df: pl.DataFrame) -> pl.DataFrame:
    return (
        df.filter(pl.col("price") >= 2000)
        .group_by("sku")
        .agg(
            pl.col("shop").n_unique().alias("shops"),
            pl.col("price").min().round(2).alias("min_price"),
            pl.col("price").max().round(2).alias("max_price"),
            (pl.col("price").max() - pl.col("price").min()).round(2).alias("spread"),
        )
        .sort(["spread", "sku"], descending=[True, False])
        .head(10)
    )
