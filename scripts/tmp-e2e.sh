#!/bin/bash
# TEMPORARY pre-release check; removed before merge.
set -uo pipefail
B=$PWD/bin/beaver
shot() { echo "----- $1"; tmux capture-pane -pt t | sed '/^$/d'; }
start() { tmux kill-server 2>/dev/null; sleep 0.5; tmux new-session -d -s t -x 150 -y 45 "$*; echo EXIT=\$?; sleep 100"; }
wait_for() { for _ in $(seq 60); do tmux capture-pane -pt t | grep -qE "$1" && return 0; sleep 1; done; shot "TIMEOUT waiting for $1"; exit 1; }
keys() { for k in "$@"; do tmux send-keys -t t "$k"; sleep 0.4; done; }
# Answer whatever confirmation is on screen until the program exits.
drive() {
  for _ in $(seq 90); do
    s=$(tmux capture-pane -pt t)
    case "$s" in
      *EXIT=*) shot "finished"; return 0;;
      *"Type full unit ID"*) shot high; id=$(echo "$s" | grep -A1 "Type full unit ID" | tail -1 | sed 's/ *$//'); tmux send-keys -t t -l "$id"; keys Enter;;
      *"Scroll to the end"*) keys Space;;
      *"Enter Confirm"*) shot confirm; keys Enter;;
      *) sleep 1;;
    esac
  done
  shot "TIMEOUT driving"; exit 1
}
export NVM_DIR=$HOME/.nvm; . "$NVM_DIR/nvm.sh"; nvm use 22; which node npm; npm ls -g semver
echo "=== npm upgrade"; start "$B list"; wait_for 'USED'; sleep 2; keys /; tmux send-keys -t t semver; keys Enter u; wait_for 'Space to select|No available|No verified'; shot upg; keys Space Enter; drive
npm ls -g semver
echo "=== undo upgrade"; start "$B undo last"; drive; npm ls -g semver
"$B" undo --list
echo ALLDONE
