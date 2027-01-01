FROM golang:1.26.2-alpine AS build
WORKDIR /app
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
RUN CGO_ENABLED=0 go build -trimpath -o /sentinel ./cmd/api

FROM alpine:3.23
RUN adduser -D -H -u 10001 sentinel
COPY --from=build /sentinel /usr/local/bin/sentinel
COPY database/migrations /migrations
ENV MIGRATIONS_DIR=/migrations
USER sentinel
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/sentinel"]
