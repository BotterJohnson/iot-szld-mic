#!/usr/bin/env sh
set -eu
if [ "$#" -eq 0 ]; then set -- contracts; fi
exec "${PYTHON:-python3}" -B "$(dirname "$0")/generate.py" "$@"
