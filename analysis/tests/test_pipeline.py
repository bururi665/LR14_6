from pipeline.aggregate import by_shop, by_sku
from pipeline.clean import clean
from tests.data import RAW


def test_clean_steps():
    df, report = clean(RAW)
    assert report["удалено с некорректной ценой"] == 2   # None и -5
    assert report["удалено дубликатов карточек"] == 1    # повтор a/kt-1
    assert df.height == 3
    assert set(df["sku"]) == {"KT-1", "TS-2"}
    assert (df["price"] > 0).all()


def test_aggregations():
    df, _ = clean(RAW)
    sku = by_sku(df).filter(__import__("polars").col("sku") == "KT-1").row(0, named=True)
    assert sku["min_price"] == 900 and sku["max_price"] == 1000 and sku["spread"] == 100 and sku["shops"] == 2
    assert by_shop(df)["observations"].sum() == 3
