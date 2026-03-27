#!/usr/bin/env bash
set -euo pipefail

DOMAIN="skyhook.sonarr.tv"
OUT_DIR="${1:-./certs}"

mkdir -p "$OUT_DIR"

openssl req \
  -x509 \
  -nodes \
  -newkey rsa:2048 \
  -sha256 \
  -days 3650 \
  -keyout "$OUT_DIR/$DOMAIN.key" \
  -out "$OUT_DIR/$DOMAIN.crt" \
  -subj "/CN=$DOMAIN" \
  -addext "subjectAltName=DNS:$DOMAIN"

echo "CRT: $OUT_DIR/$DOMAIN.crt"
echo "KEY: $OUT_DIR/$DOMAIN.key"