"""Data loader: holds more and more rows until the memory limit kills it (about 55s)."""
import time

rows = []
for second in range(0, 40, 2):
    print(f"loader: waiting for upstream data ({second}s)", flush=True)
    time.sleep(2)

while True:
    rows.append(bytearray(4 * 1024 * 1024))
    print(f"loader: {len(rows) * 4} MB of rows held in memory", flush=True)
    time.sleep(1)
