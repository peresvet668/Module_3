# Stage 1: Build
FROM public.ecr.aws/docker/library/golang:1.27-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/url-shortener ./cmd/url-shortener

# Stage 2: Run
FROM public.ecr.aws/docker/library/alpine:3.21

WORKDIR /app

RUN apk --no-cache add ca-certificates tzdata

COPY --from=builder /app/url-shortener .
COPY --from=builder /app/config ./config

EXPOSE 8082

CMD ["./url-shortener"]
