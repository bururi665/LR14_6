"""Шаг 9. Графики: средняя цена по магазинам и динамика цены."""
from pathlib import Path

import matplotlib

matplotlib.use("Agg")
import matplotlib.pyplot as plt
import polars as pl


def make_charts(df: pl.DataFrame, out: Path) -> list[Path]:
    out.mkdir(parents=True, exist_ok=True)
    paths = []

    avg = df.group_by(["sku", "shop"]).agg(pl.col("price").mean().alias("avg")).sort(["sku", "shop"])
    pivot = avg.pivot(on="shop", index="sku", values="avg").sort("sku")
    shops = [c for c in pivot.columns if c != "sku"]
    fig, ax = plt.subplots(figsize=(11, 5))
    width = 0.8 / max(len(shops), 1)
    for i, shop in enumerate(shops):
        xs = [x + i * width for x in range(pivot.height)]
        ax.bar(xs, pivot[shop].fill_null(0), width=width, label=shop)
    ax.set_xticks([x + width * (len(shops) - 1) / 2 for x in range(pivot.height)])
    ax.set_xticklabels(pivot["sku"], rotation=45, ha="right")
    ax.set_ylabel("средняя цена, ₽")
    ax.set_title("Средняя цена товара по магазинам")
    ax.legend()
    fig.tight_layout()
    paths.append(out / "price_by_shop.png")
    fig.savefig(paths[-1], dpi=130)
    plt.close(fig)

    series = df.group_by(["shop", "snapshot"]).agg(pl.col("price").mean().alias("avg")).sort("snapshot")
    fig, ax = plt.subplots(figsize=(9, 5))
    for shop, part in series.group_by("shop", maintain_order=True):
        ax.plot(part["snapshot"], part["avg"], marker="o", label=shop[0])
    ax.set_title("Средняя цена корзины по снимкам")
    ax.set_ylabel("₽")
    ax.legend()
    fig.autofmt_xdate()
    fig.tight_layout()
    paths.append(out / "price_over_time.png")
    fig.savefig(paths[-1], dpi=130)
    plt.close(fig)
    return paths
