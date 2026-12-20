#!/usr/bin/env bash
# Starts all three examples together: 9 containers, finished within about 2 minutes.
DIR="$(cd "$(dirname "$0")" && pwd)"

pids=()
for example in web-shop data-pipeline chaos-lab; do
    bash "$DIR/$example/run.sh" &
    pids+=($!)
done

failed=0
for pid in "${pids[@]}"; do
    wait "$pid" || failed=1
done
[ "$failed" = 0 ] && echo "All examples ended as expected." || echo "Something ended unexpectedly, see FAIL above."
exit $failed
