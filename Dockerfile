FROM node:24-bookworm-slim AS frontend
WORKDIR /src
COPY package.json package-lock.json ./
RUN --mount=type=cache,target=/root/.npm npm ci --no-audit --no-fund
COPY tsconfig.json vite.config.ts ./
COPY resources/ resources/
COPY public/ public/
RUN npm run build

FROM golang:1.27-alpine AS backend
WORKDIR /src
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY . .
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -mod=readonly -trimpath -ldflags="-s -w" -o /out/keyfolio .

FROM alpine:3.23
RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -g 1000 keyfolio \
    && adduser -D -u 1000 -G keyfolio keyfolio \
    && mkdir -p /app/storage/app/private /app/storage/app/public /app/storage/framework /app/storage/logs \
    && chown -R keyfolio:keyfolio /app/storage \
    && chmod 700 /app/storage
WORKDIR /app
COPY --from=backend /out/keyfolio /usr/local/bin/keyfolio
COPY --from=frontend /src/public/ public/
ENV APP_ENV=production APP_DEBUG=false SERVER_HOST=0.0.0.0 SERVER_PORT=8000 \
    DATABASE_URL=sqlite:storage/database.sqlite
USER keyfolio
EXPOSE 8000
ENTRYPOINT ["keyfolio"]
CMD ["serve"]
