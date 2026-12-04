FROM golang:1.25-alpine AS builder

WORKDIR /app
ENV GOTOOLCHAIN=auto

COPY go.mod go.sum ./
RUN go mod download

COPY *.go ./
RUN CGO_ENABLED=0 GOOS=linux go build -o /lead-enrichment .

FROM alpine:3.21
RUN apk add --no-cache ca-certificates

WORKDIR /app
COPY --from=builder /lead-enrichment /app/lead-enrichment

ENV PORT=8080
ENV BIND_ADDR=0.0.0.0
EXPOSE 8080

CMD ["/app/lead-enrichment"]
