# --- build stage ---
FROM golang:1.24.0-alpine AS build
WORKDIR /app
RUN apk add --no-cache git ca-certificates
COPY go.mod go.sum ./
RUN go mod download
COPY . .
# отключаем cgo и включаем статику для маленького образа
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o /bin/app ./cmd

# --- run stage (distroless или scratch). Возьмем distroless ---
FROM gcr.io/distroless/base-debian12
WORKDIR /app
COPY --from=build /bin/app /app/app
# Не запускать от root
USER 65532:65532
ENV GIN_MODE=release
ENV TZ=Europe/Moscow
EXPOSE 8080
ENTRYPOINT ["/app/app"]