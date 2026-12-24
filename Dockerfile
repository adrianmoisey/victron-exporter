# Invoked from goreleaser (dockers_v2), which places prebuilt binaries under $TARGETPLATFORM/.
FROM alpine:3.25

ARG TARGETPLATFORM

RUN apk add --no-cache ca-certificates

COPY $TARGETPLATFORM/victron-exporter /usr/local/bin/victron-exporter

ENV LISTEN_ADDR=":9226"
EXPOSE 9226
USER 65534:65534

ENTRYPOINT ["/usr/local/bin/victron-exporter"]
