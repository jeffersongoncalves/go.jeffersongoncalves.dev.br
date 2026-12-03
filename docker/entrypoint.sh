#!/bin/sh
# No arguments: migrate, start a queue worker beside the server, then serve.
# Kronn runs one container per app, so the worker lives here; it restarts if it exits.
# Anything else runs as an app command, such as `queue:work` in a dedicated container.
set -e
if [ "$#" -eq 0 ]; then
  ./app migrate --force
  ( while true; do ./app queue:work || true; sleep 5; done ) &
  exec ./app
fi
# No HTTP server here, so the image's healthcheck must not wait for /up.
touch /tmp/no-http
exec ./app "$@"
