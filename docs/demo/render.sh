#!/bin/sh
# Render docs/images/launcher.png from the real binary and the fictional ssh_config.
# Everything runs in a container without network access or the host's ~/.ssh.
# Requires Go and Docker.
set -eu

cd "$(dirname "$0")/../.."
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

CGO_ENABLED=0 GOOS=linux go build -trimpath -o "$work/hosta" ./cmd/hosta
mkdir "$work/ssh" "$work/out"
cp docs/demo/ssh_config "$work/ssh/config"

docker run --rm --network none -e HOME=/home/demo \
  -v "$work/ssh:/home/demo/.ssh:ro" \
  -v "$work/hosta:/usr/local/bin/hosta:ro" \
  -v "$PWD/docs/demo/launcher.tape:/vhs/launcher.tape:ro" \
  -v "$work/out:/out" \
  ghcr.io/charmbracelet/vhs:v0.10.0 launcher.tape

cp "$work"/out/*.png docs/images/
