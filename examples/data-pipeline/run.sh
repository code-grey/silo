#!/usr/bin/env bash
# Data pipeline: a cruncher, a loader and a watcher in three languages.
#   Go cruncher      2 cores, finishes cleanly at 45s  (green)
#   Python loader    out of memory at about 55s        (orange)
#   Shell watcher    time limit at 70s                 (yellow)
DIR="$(cd "$(dirname "$0")" && pwd)"
source "$DIR/../lib.sh"

build_go "$DIR/cruncher.go" cruncher
echo "data-pipeline: 3 containers, all finished within about 70 seconds."
start "go cruncher"   0   --cpus 2 --image alpine "$BIN"
start "python loader" 137 -m 64m --image python "$DIR/loader.py"
start "shell watcher" 124 -t 70s --image alpine "$DIR/watcher.sh"
finish
