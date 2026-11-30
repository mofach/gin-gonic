FROM golang:1.27-alpine AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /app ./cmd/api

FROM alpine:latest
RUN apk --no-cache add ca-certificates tzdata \
    && addgroup -S app && adduser -S app -G app

WORKDIR /app
COPY --from=build /app /app/api
RUN mkdir -p /app/storage/uploads && chown -R app:app /app

USER app
EXPOSE 8080
CMD ["/app/api"]
