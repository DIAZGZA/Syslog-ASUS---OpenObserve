#!/bin/sh
set -e

mkdir -p /etc/otelcol
mkdir -p /share/otelcol

/usr/bin/otelcol-config > /etc/otelcol/config.yaml

exec /usr/bin/otelcol --config /etc/otelcol/config.yaml
