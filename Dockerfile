FROM node:22-alpine AS assets
WORKDIR /src
RUN corepack enable
COPY package.json pnpm-lock.yaml pnpm-workspace.yaml ./
RUN pnpm install --frozen-lockfile
COPY vite.config.ts tsconfig.json ./
COPY resources ./resources
RUN pnpm run build

FROM golang:1.27-alpine AS binary
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/app .

FROM alpine:3.22
RUN apk add --no-cache ca-certificates tzdata && adduser -D -H app
WORKDIR /app
COPY --from=binary /out/app ./app
COPY public ./public
COPY --from=assets /src/public/build ./public/build
RUN mkdir -p storage/logs && chown -R app:app storage
USER app
ENV APP_ENV=production APP_DEBUG=false SERVER_HOST=0.0.0.0 SERVER_PORT=8000 \
    DATABASE_URL=sqlite:storage/database.sqlite SESSION_DRIVER=cookie CACHE_STORE=memory QUEUE_CONNECTION=sync
EXPOSE 8000
HEALTHCHECK --interval=30s --timeout=3s --start-period=60s --start-interval=2s CMD wget -qO- http://127.0.0.1:8000/up || exit 1
# The catalogue is a mirror: migrate, then the sync-projects tick refills it on boot.
CMD ["sh", "-c", "./app migrate --force && exec ./app"]
