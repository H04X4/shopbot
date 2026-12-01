# One image recipe for every Go service:
#   docker build --build-arg SERVICE=order -t shop-order backend/
FROM golang:1.26-alpine AS build
ARG SERVICE
WORKDIR /src
ENV CGO_ENABLED=0 GOWORK=off

# Download dependencies first to cache them between builds.
# go.* — some services have no go.sum (no third-party dependencies).
COPY pkg/go.* ./pkg/
COPY services/${SERVICE}/go.* ./services/${SERVICE}/
RUN cd services/${SERVICE} && go mod download

COPY pkg ./pkg
COPY services/${SERVICE} ./services/${SERVICE}
RUN cd services/${SERVICE} && go build -trimpath -ldflags="-s -w" -o /out/app ./cmd/${SERVICE}
# writable data dir (e.g. uploaded photos), owned by the runtime user
RUN mkdir -p /out/data/media

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/app /app
COPY --from=build --chown=nonroot:nonroot /out/data /data
USER nonroot:nonroot
ENTRYPOINT ["/app"]
