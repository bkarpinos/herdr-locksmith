#!/bin/sh
set -eu

herdr_bin="${HERDR_BIN_PATH:-herdr}"
set -- plugin pane open --plugin herdr.locksmith --entrypoint palette

# Preserve the invoking action's focus. Popup processes are not layout panes, so
# they cannot discover this context for themselves after they start.
if [ -n "${HERDR_WORKSPACE_ID:-}" ]; then
  set -- "$@" --env "LOCKSMITH_WORKSPACE_ID=${HERDR_WORKSPACE_ID}"
fi
if [ -n "${HERDR_TAB_ID:-}" ]; then
  set -- "$@" --env "LOCKSMITH_TAB_ID=${HERDR_TAB_ID}"
fi
if [ -n "${HERDR_PANE_ID:-}" ]; then
  set -- "$@" --env "LOCKSMITH_PANE_ID=${HERDR_PANE_ID}"
fi

exec "$herdr_bin" "$@"
