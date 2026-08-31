#!/usr/bin/env bash
# Cross-platform release builder for whyrun.
# Produces static binaries + archives + SHA256 checksums under ./dist.
set -euo pipefail

VERSION="${1:-v1.0.0}"
COMMIT="${GIT_COMMIT:-$(git rev-parse --short HEAD 2>/dev/null || echo unknown)}"
BUILT_AT="$(date -u +%Y-%m-%dT%H:%M:%SZ)"
ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
DIST="${ROOT_DIR}/dist"
STAGE="$(mktemp -d)"
trap 'rm -rf "${STAGE}"' EXIT

TARGETS=(
  "linux amd64 tar.gz"
  "linux arm64 tar.gz"
  "darwin amd64 tar.gz"
  "darwin arm64 tar.gz"
  "windows amd64 zip"
  "windows arm64 zip"
)

LDFLAGS="-s -w -X main.version=${VERSION} -X main.commit=${COMMIT} -X main.buildAt=${BUILT_AT}"

rm -rf "${DIST}"
mkdir -p "${DIST}"

for target in "${TARGETS[@]}"; do
  read -r GOOS GOARCH FORMAT <<<"${target}"
  NAME="whyrun_${VERSION#v}_${GOOS}_${GOARCH}"
  OUTDIR="${STAGE}/${NAME}"
  mkdir -p "${OUTDIR}"
  BIN="whyrun"
  [[ "${GOOS}" == "windows" ]] && BIN="whyrun.exe"

  echo ">> building ${GOOS}/${GOARCH}"
  CGO_ENABLED=0 GOOS="${GOOS}" GOARCH="${GOARCH}" \
    go build -trimpath -ldflags "${LDFLAGS}" -o "${OUTDIR}/${BIN}" "${ROOT_DIR}"

  cp "${ROOT_DIR}/LICENSE" "${OUTDIR}/"
  cp "${ROOT_DIR}/README.md" "${OUTDIR}/" 2>/dev/null || true
  cp "${ROOT_DIR}/README.en.md" "${OUTDIR}/" 2>/dev/null || true

  if [[ "${FORMAT}" == "zip" ]]; then
    ( cd "${STAGE}" && zip -qr "${DIST}/${NAME}.zip" "${NAME}" )
  else
  ( cd "${STAGE}" && tar -czf "${DIST}/${NAME}.tar.gz" "${NAME}" )
  fi
done

echo ">> generating SHA256 checksums"
( cd "${DIST}" && sha256sum --tag * > SHA256SUMS.txt 2>/dev/null || sha256sum * > SHA256SUMS.txt )

echo ">> artifacts:"
ls -lh "${DIST}"
