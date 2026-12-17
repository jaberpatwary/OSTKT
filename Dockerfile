FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS build

WORKDIR /src
RUN apk add --no-cache ca-certificates git
COPY go.mod go.sum ./
RUN go mod download
COPY main.go ./
COPY internal ./internal
ARG TARGETOS
ARG TARGETARCH
RUN CGO_ENABLED=0 GOOS=${TARGETOS:-linux} GOARCH=${TARGETARCH:-amd64} go build -trimpath -ldflags="-s -w" -o /out/auto-ticket-system .

FROM --platform=$BUILDPLATFORM node:22-alpine AS ui-build
WORKDIR /src
COPY package.json package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY tailwind.config.cjs ./
COPY static ./static
COPY scripts ./scripts
RUN npm run build:ui

FROM alpine:3.25
RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S app \
    && adduser -S -D -H -u 10001 -G app app \
    && mkdir -p /app/static /data/attachments \
    && chown -R app:app /app /data
WORKDIR /app
COPY --from=build --chown=app:app /out/auto-ticket-system /app/auto-ticket-system
COPY --chown=app:app static/ /app/static/
COPY --from=ui-build --chown=app:app /src/static/tailwind.generated.css /app/static/tailwind.generated.css
COPY --from=ui-build --chown=app:app /src/static/fonts/ /app/static/fonts/
ENV PORT=8080 \
    EXCEL_PATH=/data/employees.xlsx \
    ATTACHMENT_DIR=/data/attachments \
    APP_TIMEZONE=Asia/Dhaka \
    GIN_MODE=release
USER app
EXPOSE 8080
ENTRYPOINT ["/app/auto-ticket-system"]
