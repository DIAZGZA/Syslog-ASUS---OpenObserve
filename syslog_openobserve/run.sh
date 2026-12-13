#!/bin/sh
set -e

CONFIG_PATH=/data/options.json

PARSER=$(jq --raw-output '.parser' $CONFIG_PATH)
PORT=$(jq --raw-output '.port' $CONFIG_PATH)
MODE=$(jq --raw-output '.mode' $CONFIG_PATH)
OO_HOST=$(jq --raw-output '.openobserve_host' $CONFIG_PATH)
OO_PORT=$(jq --raw-output '.openobserve_port' $CONFIG_PATH)
STREAM_NAME=$(jq --raw-output '.nombre_stream' $CONFIG_PATH)
HTTP_USER=$(jq --raw-output '.http_user' $CONFIG_PATH)
HTTP_PASSWD=$(jq --raw-output '.http_passwd' $CONFIG_PATH)

cat <<EOF > /fluent-bit/etc/fluent-bit.conf
[SERVICE]
    Flush         5
    Log_Level     info
    Parsers_File  /fluent-bit/etc/parsers.conf

[INPUT]
    Name          syslog
    Parser        ${PARSER}
    Listen        0.0.0.0
    Port          ${PORT}
    Mode          ${MODE}

[OUTPUT]
    Name          http
    Match         *
    Host          ${OO_HOST}
    Port          ${OO_PORT}
    URI           /api/default/${STREAM_NAME}/_json
    Format        json
    Json_date_key _timestamp
    Json_date_format iso8601
    HTTP_User     ${HTTP_USER}
    HTTP_Passwd   ${HTTP_PASSWD}
EOF

exec /fluent-bit/bin/fluent-bit -c /fluent-bit/etc/fluent-bit.conf
