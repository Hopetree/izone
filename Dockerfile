# syntax=docker/dockerfile:1

FROM node:22-alpine AS web-builder
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY web/ ./
RUN npm run build

FROM node:22-alpine AS admin-builder
WORKDIR /src/admin
COPY VERSION /src/VERSION
COPY admin/package.json admin/package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY admin/ ./
RUN npm run build

FROM golang:1.27-alpine AS go-builder
ARG GOPROXY=https://proxy.golang.org,direct
WORKDIR /src
COPY go.mod go.sum ./
RUN GOPROXY="${GOPROXY}" go mod download
COPY . .
COPY --from=web-builder /src/web/dist ./web/dist
COPY --from=admin-builder /src/admin/dist ./admin/dist
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/izone .

FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata \
    && adduser -D -H -u 10001 izone \
    && mkdir -p /app/data /app/media \
    && chown -R izone:izone /app
WORKDIR /app
COPY --from=go-builder /out/izone /app/izone
COPY media/ /app/media/
RUN chown -R izone:izone /app
USER izone
ENV IZONE_ADDR=:8000 \
    IZONE_DB_PATH=/app/data/izone.db \
    IZONE_MEDIA_DIR=/app/media
EXPOSE 8000
VOLUME ["/app/data", "/app/media"]
ENTRYPOINT ["/app/izone"]
