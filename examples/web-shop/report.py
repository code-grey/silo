"""Sales report: does its work, then finishes cleanly after about 20 seconds."""
import random
import time

random.seed(7)
total = 0
for day in range(1, 11):
    sales = [random.randint(10, 500) for _ in range(50_000)]
    total += sum(sales)
    print(f"report: day {day}/10 processed, running total {total}", flush=True)
    time.sleep(2)

print("report: finished", flush=True)
