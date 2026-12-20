#!/usr/bin/env bash
# Web shop: a server, a report job and a payment worker in three languages.
#   Python report   finishes cleanly at 20s  (green)
#   Ruby payments   error exit at 35s        (blue)
#   Node server     runs until you kill it   (red; time limit at 120s)
DIR="$(cd "$(dirname "$0")" && pwd)"
source "$DIR/../lib.sh"

echo "web-shop: 3 containers. Kill the Node server from mon (x) or the web page."
start "node server"   "137|124" -m 128m -t 120s --image node "$DIR/server.js"
start "python report" 0         -m 64m --image python "$DIR/report.py"
start "ruby payments" 3         --image ruby "$DIR/worker.rb"
finish
