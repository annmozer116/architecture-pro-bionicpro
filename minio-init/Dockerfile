FROM minio/mc:latest

COPY policies /policies
COPY scripts /scripts
RUN chmod +x /scripts/init.sh

ENTRYPOINT ["/scripts/init.sh"]
