FROM golang:1.24-alpine AS builder

WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY . .
RUN go build -o /out/alertflow ./cmd/alertflow

FROM alpine:3.21

RUN adduser -D -H alertflow
USER alertflow
WORKDIR /app
COPY --from=builder /out/alertflow /app/alertflow

EXPOSE 8080
ENTRYPOINT ["/app/alertflow"]
