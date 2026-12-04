"""Демо без интернета: мок-источник -> Go-сборщик -> Python-конвейер.

Запуск из каталога lr14:  python run_demo.py
Работает на Windows и Linux/macOS: бинарники собираются во временную папку.
"""
import subprocess
import sys
import tempfile
import time
from pathlib import Path

ROOT = Path(__file__).resolve().parent
EXE = ".exe" if sys.platform == "win32" else ""


def main() -> int:
    collector_dir = ROOT / "collector"
    with tempfile.TemporaryDirectory() as tmp:
        mock_bin = Path(tmp) / f"mockserver{EXE}"
        coll_bin = Path(tmp) / f"collector{EXE}"
        subprocess.run(["go", "build", "-o", str(mock_bin), "./cmd/mockserver"], cwd=collector_dir, check=True)
        subprocess.run(["go", "build", "-o", str(coll_bin), "."], cwd=collector_dir, check=True)

        mock = subprocess.Popen([str(mock_bin)], cwd=collector_dir)
        try:
            time.sleep(1)
            # 3 опроса с интервалом 8 с -> в данных будут повторы, которые убирает очистка
            subprocess.run(
                [str(coll_bin), "-duration", "20s", "-interval", "8s",
                 "-out", str(ROOT / "data"), "-flush", "2s"],
                cwd=collector_dir, check=True,
            )
        finally:
            mock.terminate()
            mock.wait(timeout=10)

    subprocess.run(
        [sys.executable, "run.py", "--data", str(ROOT / "data"), "--out", str(ROOT / "output")],
        cwd=ROOT / "analysis", check=True,
    )
    return 0


if __name__ == "__main__":
    sys.exit(main())
