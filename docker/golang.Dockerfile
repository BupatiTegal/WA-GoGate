############################
# STEP 1 build executable binary
############################
FROM golang:1.26-alpine3.23 AS builder
RUN apk add --no-cache gcc musl-dev gcompat
WORKDIR /build

# Cache dependencies — only re-downloads when go.mod/go.sum change.
# third_party carries the vendored, patched whatsmeow that src/go.mod replaces.
COPY ./src/go.mod ./src/go.sum ./src/
COPY ./third_party ./third_party
RUN cd src && go mod download

# Copy source and build
COPY ./src ./src
RUN cd src && go build -ldflags="-w -s" -o /app/wa-gogate .

#############################
## STEP 2 build a smaller image
#############################
FROM alpine:3.23
RUN apk add --no-cache ffmpeg libwebp-tools poppler-utils tzdata su-exec

# BusyBox adduser rejects uid == gid when that gid already exists as a group; use distinct ids.
# Host bind mounts (if entrypoint cannot chown): chown -R 20001:20000 storages statics
ARG APP_UID=20001
ARG APP_GID=20000
RUN addgroup -g "${APP_GID}" wagate && \
	adduser -D -u "${APP_UID}" -G wagate -h /app wagateuser

ENV TZ=UTC
WORKDIR /app

# Copy compiled from builder.
COPY --from=builder /app/wa-gogate /app/wa-gogate
COPY docker/entrypoint.sh /entrypoint.sh
RUN chmod +x /entrypoint.sh && chown -R wagateuser:wagate /app

# Root only for entrypoint (ownership fix on volumes); process becomes wagateuser.
USER root
ENTRYPOINT ["/entrypoint.sh"]
CMD [ "rest" ]
