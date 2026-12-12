FROM golang:1.27 AS build
# Add a work directory
WORKDIR /MALIS
# Cache and install dependencies
COPY ./backend/go.mod ./backend/go.sum ./
RUN go mod download
# Copy app files
COPY ./backend/ .

RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /malis-backend . \
 && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /entrypoint ./cmd/entrypoint

# Prepare the work directory owned by the unprivileged distroless user (65532)
RUN mkdir -p /out/app && cp -r /MALIS/migrations /out/app/migrations \
 && ln -s /logs /out/app/logs \
 && chown -R -h 65532:65532 /out/app

FROM gcr.io/distroless/static-debian13

COPY --from=build /malis-backend /malis-backend
COPY --from=build /entrypoint /entrypoint
COPY --from=build /out/app /app

# The backend resolves ./migrations, ./Rechnungen, ./Inventurausdrucke and a
# relative SERVER_LOGPATH against the working directory.
WORKDIR /app

# The container starts as root only so /entrypoint can fix ownership of the
# work/log directories (e.g. an existing ./backend-logs bind mount written by
# the old root image); it then drops to uid/gid 65532 and execs the backend.
ENTRYPOINT ["/entrypoint"]
