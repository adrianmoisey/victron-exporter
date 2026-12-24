#!/usr/bin/env bash

# This script will install the asdf plugins and tool versions required for this project.
# Requires asdf v0.16 or later.

set -euo pipefail
IFS=$'\n\t'

cd "$(dirname "$0")/.."

plugin_list=$(asdf plugin list 2>/dev/null || echo "")

for plugin in golang goreleaser golangci-lint pre-commit; do
  if ! grep -qx "${plugin}" <<<"${plugin_list}"; then
    echo "# Installing plugin ${plugin}"
    asdf plugin add "${plugin}"
  fi
done

echo "# Installing tool versions from .tool-versions"
asdf install
