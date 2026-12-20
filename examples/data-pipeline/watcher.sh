#!/bin/sh
# File watcher: waits for a file that never arrives, so the time limit stops it.
i=0
while [ ! -f /tmp/export.csv ]; do
    i=$((i + 5))
    echo "watcher: no export.csv yet (${i}s)"
    sleep 5
done
