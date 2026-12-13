FROM golang:1.27-alpine AS builder
WORKDIR /go/src/github.com/moov-io/metro2
RUN apk add -U git make
RUN adduser -D -g '' --shell /bin/false moov
# Empty /tmp for the scratch image (Go spools large multipart uploads there)
RUN mkdir -p /emptydirs/tmp && chmod 1777 /emptydirs/tmp
COPY . .
RUN go mod download
ARG VERSION=dev
RUN make build VERSION=${VERSION}
USER moov

FROM scratch
LABEL maintainer="Moov <oss@moov.io>"

COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=builder /go/src/github.com/moov-io/metro2/bin/metro2 /bin/metro2
COPY --from=builder /etc/passwd /etc/passwd
COPY --from=builder /etc/group /etc/group
COPY --from=builder --chown=moov:moov /emptydirs/ /

USER moov
EXPOSE 8080
ENTRYPOINT ["/bin/metro2"]
CMD ["web"]
