#!/usr/bin/with-contenv bashio
set -e

# Genera la configuración redirigiendo stdout al archivo
/usr/bin/otelcol-config > /etc/otelcol/config.yaml

# Arranca el colector
exec /usr/bin/otelcol --config /etc/otelcol/config.yaml