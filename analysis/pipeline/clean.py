"""Шаг 5. Очистка цен конкурентов."""
import polars as pl

ISO_UTC = "%Y-%m-%dT%H:%M:%SZ"


def clean(df: pl.DataFrame) -> tuple[pl.DataFrame, dict[str, int]]:
    report: dict[str, int] = {"исходно строк": df.height}

    # 1. типы
    df = df.with_columns(
        pl.col("price").cast(pl.Float64, strict=False),
        pl.col("collected_at").str.to_datetime(ISO_UTC, strict=False),
        pl.col("name").str.strip_chars(),
        pl.col("sku").str.strip_chars().str.to_uppercase(),
    )

    # 2. цена обязана быть положительным числом: пропуски и мусор (<= 0) удаляем
    before = df.height
    df = df.filter(pl.col("price").is_not_null() & (pl.col("price") > 0))
    report["удалено с некорректной ценой"] = before - df.height

    # 3. дубли карточек в одном снимке (магазин + артикул + момент сбора)
    before = df.height
    df = df.unique(subset=["shop", "sku", "collected_at"], keep="first", maintain_order=True)
    report["удалено дубликатов карточек"] = before - df.height

    # 4. снимки одного опроса разнесены на доли секунды — округляем время сбора до 10 секунд
    df = df.with_columns(pl.col("collected_at").dt.truncate("10s").alias("snapshot"))
    return df.sort(["sku", "shop", "collected_at"]), report
