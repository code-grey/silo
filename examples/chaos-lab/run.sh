#!/usr/bin/env bash
# Chaos lab: three things going wrong in three languages.
#   Go spawner      process limit at about 25s        (teal)
#   Node crasher    kills itself with a signal at 40s (pink)
#   Ruby missing    image does not exist, at 60s      (purple)
DIR="$(cd "$(dirname "$0")" && pwd)"
source "$DIR/../lib.sh"

build_go "$DIR/spawner.go" spawner
echo "chaos-lab: 2 containers now, and a setup failure at 60 seconds."
# --init lets the crasher's signal behave as it would outside a container.
start "go spawner"   "1|2" --pids 20 -t 60s --image alpine "$BIN"
start "node crasher" 137   --init --image node "$DIR/crasher.js"
sleep 60
start "ruby missing image" 1 --image nosuchimage "$DIR/missing.rb"
finish
