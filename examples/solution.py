import sys
import time

print(sum([12, 18, 12]), flush=True)

if "slow" in sys.argv:
    time.sleep(10)
