#!/usr/bin/env bash
# Renders every captured TUI frame to a PNG file with freeze.
# Usage: scripts/render-tui-images.sh {capture dir} {output dir}
set -euo pipefail

usage() {
  cat <<'EOF'
Usage: scripts/render-tui-images.sh {capture dir} {output dir}

Renders each .ansi file in the capture dir to a PNG file of the same name in
the output dir. Each image holds 100 by 30 cells. A file named light-* or
*-light-* gets the github theme and a white background.

The script needs freeze on PATH or at ~/go/bin/freeze.

Known gap: the default freeze font draws some glyphs of the one-line faces as
boxes. Check those faces in Terminal.

To capture the frames first:
  CCL_CAPTURE_DIR="$PWD/captures" CCL_CAPTURE_PREFIX=after \
    go test ./src/tui -run TestCaptureFrames
EOF
}

fail() {
  echo "render-tui-images: $1" >&2
  exit 1
}

if [ "${1:-}" = "--help" ] || [ "${1:-}" = "-h" ]; then
  usage
  exit 0
fi
if [ "$#" -ne 2 ]; then
  usage >&2
  exit 2
fi

in="$1"
out="$2"
# A leading hyphen would read as a flag.
case "$in" in -*) in="./$in" ;; esac
case "$out" in -*) out="./$out" ;; esac

[ -d "$in" ] || fail "found no folder at $in"

freeze="$(command -v freeze || true)"
if [ -z "$freeze" ] && [ -x "$HOME/go/bin/freeze" ]; then
  freeze="$HOME/go/bin/freeze"
fi
[ -n "$freeze" ] || fail "found no freeze on PATH or at ~/go/bin/freeze"

shopt -s nullglob
captures=("$in"/*.ansi)
[ "${#captures[@]}" -gt 0 ] || fail "found no .ansi file in $in"

mkdir -p "$out"

# render makes one image. It runs in a background job.
render() {
  local capture="$1" name image log
  name="${capture##*/}"
  name="${name%.ansi}"
  image="$out/$name.png"
  local flags=(--width 900 --height 560)
  case "$name" in
    light-* | *-light-*) flags+=(--theme github --background '#ffffff') ;;
  esac
  rm -f "$image"
  # freeze reads stdin when it has no terminal, so give it an empty one.
  if ! log="$("$freeze" "$capture" "${flags[@]}" --output "$image" </dev/null 2>&1)"; then
    printf '%s\n' "$log" >&2
    fail "freeze failed on $capture"
  fi
  if [ ! -s "$image" ]; then
    printf '%s\n' "$log" >&2
    fail "freeze wrote no image for $capture"
  fi
  echo "wrote $image"
}

# One freeze run takes about a second, so several run at once.
jobs_at_once="$(getconf _NPROCESSORS_ONLN 2>/dev/null || echo 4)"
pids=()
status=0

# finish waits for the running jobs and records any failure.
finish() {
  local pid
  for pid in "${pids[@]}"; do
    wait "$pid" || status=1
  done
  pids=()
}

for capture in "${captures[@]}"; do
  render "$capture" &
  pids+=("$!")
  if [ "${#pids[@]}" -ge "$jobs_at_once" ]; then
    finish
    [ "$status" -eq 0 ] || exit 1
  fi
done
if [ "${#pids[@]}" -gt 0 ]; then
  finish
fi
exit "$status"
