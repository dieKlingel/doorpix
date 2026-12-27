#!/bin/bash
set -e

for tpl in /etc/asterisk/*.template; do
  [ -e "$tpl" ] || continue
  envsubst < "$tpl" > "${tpl%.template}"
done

exec /usr/local/bin/entrypoint.sh "$@"
