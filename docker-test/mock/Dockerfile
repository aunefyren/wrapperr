FROM golang:1.27-alpine AS builder
WORKDIR /src
COPY go.mod ./
COPY *.go ./
RUN CGO_ENABLED=0 go build -o /mock .

FROM alpine:3.25
# wget is used by the compose healthcheck
COPY --from=builder /mock /mock
USER 65534:65534
EXPOSE 8080
ENTRYPOINT ["/mock"]
