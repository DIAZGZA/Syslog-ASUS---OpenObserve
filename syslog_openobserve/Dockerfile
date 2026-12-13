FROM fluent/fluent-bit:3.2.10-debug

RUN apt-get update && apt-get install -y --no-install-recommends jq && rm -rf /var/lib/apt/lists/*

COPY parsers.conf /fluent-bit/etc/parsers.conf
COPY run.sh /run.sh
RUN chmod a+x /run.sh

CMD ["/run.sh"]


