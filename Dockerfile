# syntax=docker/dockerfile:1
FROM golang:1.26.8 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/hydroledger-server ./cmd/server \
 && CGO_ENABLED=0 go build -o /out/citysim ./cmd/citysim \
 && CGO_ENABLED=0 go build -o /out/sim3d ./cmd/sim3d

# Live virtual-city demo (docker build --target citysim). It embeds its own API
# on a virtual clock, so it does not use the separate api service.
FROM gcr.io/distroless/static-debian12:nonroot AS citysim
COPY --from=build /out/citysim /citysim
EXPOSE 8090
USER nonroot:nonroot
ENTRYPOINT ["/citysim"]
CMD ["serve", "-addr", "0.0.0.0:8090"]

# Standalone 3D Platform Simulator (Unity/Satellite-style 3D Twin).
FROM gcr.io/distroless/static-debian12:nonroot AS sim3d
COPY --from=build /out/sim3d /sim3d
EXPOSE 8091
USER nonroot:nonroot
ENTRYPOINT ["/sim3d"]
CMD ["-addr", "0.0.0.0:8091"]

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/hydroledger-server /hydroledger-server
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/hydroledger-server"]
