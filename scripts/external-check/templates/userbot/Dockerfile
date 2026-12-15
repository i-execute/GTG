FROM golang:1.27-alpine AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 GOWORK=off go build -trimpath -ldflags="-s -w" -o /out/userbot ./cmd/userbot
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 GOWORK=off go build -trimpath -ldflags="-s -w" -o /out/login ./cmd/login

FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app
COPY --from=builder /out/userbot /app/userbot
COPY --from=builder /out/login /app/login
EXPOSE 8081
ENTRYPOINT ["/app/userbot"]
