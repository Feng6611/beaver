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
echo "=== home/list"; start "$B"; wait_for 'Installed'; sleep 15; shot home; keys Enter; sleep 1; shot list; keys / ; tmux send-keys -t t watch; keys Enter; shot filtered; keys Enter; sleep 5; shot why; keys q
sleep 1; shot quit
echo "=== batch remove"; start "$B remove --force"; wait_for 'watchexec|USED'; keys /; tmux send-keys -t t watch; keys Enter; keys Space Down Space; shot marked; keys r; wait_for 'Space to select'; shot checklist; keys Enter; drive
brew list --versions watch watchexec && exit 1
echo "=== undo"; start "$B undo last"; drive
brew list --versions watch watchexec
echo "=== npm upgrade"; start "$B list"; wait_for 'USED'; sleep 2; keys /; tmux send-keys -t t semver; keys Enter u; wait_for 'Space to select'; shot upg; keys Space Enter; drive
npm ls -g semver
"$B" undo --list
echo ALLDONE
