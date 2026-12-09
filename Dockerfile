# Stage 1: Build Angular frontend
FROM node:22-alpine AS web-builder
WORKDIR /app/web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

# Stage 2: Build Go backend
FROM golang:1.26-alpine AS api-builder
WORKDIR /app/api
COPY api/go.mod api/go.sum ./
RUN go mod download
COPY api/ ./
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /app/server ./cmd/server

# Stage 3: Final runtime image
FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app

COPY --from=api-builder /app/server /app/server
COPY --from=web-builder /app/web/dist/web/browser /app/static

RUN mkdir -p /app/data

ENV PORT=8080
ENV DB_PATH=/app/data/expense.db
ENV COOKIE_SECURE=true
ENV SESSION_TTL_HOURS=720
ENV STATIC_DIR=/app/static

EXPOSE 8080

CMD ["/app/server"]