"""Шаг 8 (часть). Замер времени: Polars против DuckDB на одном и том же запросе."""
import statistics
import time
from typing import Callable


def median_time(fn: Callable[[], object], repeats: int = 15) -> float:
    fn()  # прогрев (кэш файла, JIT-подобные эффекты)
    samples = []
    for _ in range(repeats):
        start = time.perf_counter()
        fn()
        samples.append(time.perf_counter() - start)
    return statistics.median(samples)
