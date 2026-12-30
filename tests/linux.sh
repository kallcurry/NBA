set -eu
linux/usr/bin/courtside & pid=$!
trap 'kill "$pid" 2>/dev/null || true' EXIT
for attempt in {1..50}; do
  kill -0 "$pid"
  if xdotool search --onlyvisible --pid "$pid" --name 'Courtside · 场边' >/dev/null; then exit 0; fi
  sleep .5
done
exit 1
