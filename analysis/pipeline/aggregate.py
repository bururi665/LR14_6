"""Шаг 6. Агрегации цен: SUM / AVG / MIN / MAX / COUNT."""
import polars as pl


def by_sku(df: pl.DataFrame) -> pl.DataFrame:
    return (
        df.group_by("sku")
        .agg(
            pl.col("name").first().alias("name"),
            pl.len().alias("observations"),
            pl.col("shop").n_unique().alias("shops"),
            pl.col("price").min().alias("min_price"),
            pl.col("price").mean().round(2).alias("avg_price"),
            pl.col("price").max().alias("max_price"),
        )
        .with_columns((pl.col("max_price") - pl.col("min_price")).round(2).alias("spread"))
        .sort("spread", descending=True)
    )


def by_shop(df: pl.DataFrame) -> pl.DataFrame:
    return (
        df.group_by("shop")
        .agg(
            pl.len().alias("observations"),
            pl.col("price").sum().round(2).alias("sum_price"),
            pl.col("price").mean().round(2).alias("avg_price"),
            pl.col("price").min().alias("min_price"),
            pl.col("price").max().alias("max_price"),
        )
        .sort("avg_price")
    )


def aggregations(df: pl.DataFrame) -> dict[str, pl.DataFrame]:
    return {"Цены по товарам (разброс между магазинами)": by_sku(df), "Цены по магазинам": by_shop(df)}
