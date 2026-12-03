#!/bin/sh
# No arguments: migrate, then serve. Anything else runs as an app command,
# such as `queue:work` for the worker container.
set -e
if [ "$#" -eq 0 ]; then
  ./app migrate --force
  exec ./app
fi
# No HTTP server here, so the image's healthcheck must not wait for /up.
touch /tmp/no-http
exec ./app "$@"
