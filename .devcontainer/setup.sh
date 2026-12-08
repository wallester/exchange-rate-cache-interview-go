#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "${BASH_SOURCE[0]}")/.."

for tool in go make cc; do
  if ! command -v "$tool" >/dev/null 2>&1; then
    printf 'Required tool is missing: %s\n' "$tool" >&2
    exit 1
  fi
done

export CGO_ENABLED=1
go version

# Editor tools are not guaranteed to be present in the base image.
# Use a writable user directory, also exposed through remoteEnv.PATH.
tool_bin="${INTERVIEW_TOOLS_BIN:-${HOME}/.local/share/cache-interview/bin}"
mkdir -p "$tool_bin"
export PATH="${tool_bin}:${PATH}"

if [ ! -x "$tool_bin/gopls" ]; then
  printf '\nInstalling gopls v0.22.0...\n'
  GOBIN="$tool_bin" go install golang.org/x/tools/gopls@v0.22.0
fi
if [ ! -x "$tool_bin/dlv" ]; then
  printf '\nInstalling Delve v1.26.1...\n'
  GOBIN="$tool_bin" go install github.com/go-delve/delve/cmd/dlv@v1.26.1
fi

gopls version
dlv version
make check

printf '\nThe environment is ready. Open README.md to read the exercise.\n'
printf 'Run make test for all tests. Some tests are expected to fail on the starter.\n'
