# ===== BUILD STAGE =====
FROM golang:1.25-alpine AS builder

WORKDIR /app

RUN apk add --no-cache git

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o main ./main.go


# ===== RUNTIME STAGE =====
FROM alpine:latest

WORKDIR /app

RUN apk add --no-cache tzdata
ENV TZ=Asia/Jakarta

COPY --from=builder /app/main .
COPY --from=builder /app/config.toml .

EXPOSE 8080

CMD ["./main"]