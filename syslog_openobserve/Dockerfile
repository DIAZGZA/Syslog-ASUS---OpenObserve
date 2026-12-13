FROM fluent/fluent-bit:3.2.10 AS fluentbit

FROM debian:bookworm-slim

RUN apt-get update && apt-get install -y --no-install-recommends \
    jq \
    ca-certificates \
    libcurl4 \
    libssl3 \
    libsasl2-2 \
    libyaml-0-2 \
    && rm -rf /var/lib/apt/lists/*

COPY --from=fluentbit /fluent-bit /fluent-bit
COPY parsers.conf /fluent-bit/etc/parsers.conf
COPY run.sh /run.sh
RUN chmod a+x /run.sh

CMD ["/run.sh"]

