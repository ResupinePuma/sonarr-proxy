#!/bin/sh -e
set -e


CERT_NAME="skyhook.sonarr.tv.crt"
CERT_SRC="./$CERT_NAME"
CERT_DST="/usr/local/share/ca-certificates/$CERT_NAME"
HOST_ENTRY="$SONARR_PROXY_ADDR skyhook.sonarr.tv"

cp "$CERT_SRC" "$CERT_DST"
update-ca-certificates

if grep -q "skyhook.sonarr.tv" /etc/hosts; then
  exit 0
else
  echo "$HOST_ENTRY" >> /etc/hosts
fi