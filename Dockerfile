FROM golang:1.27-alpine AS build
WORKDIR /src
# Only apps/beacon is copied, so other projects in this repo never reach the image.
COPY apps/beacon/go.mod apps/beacon/go.sum ./
RUN go mod download
COPY apps/beacon ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /beacon-api ./cmd/api

FROM alpine:3
COPY --from=build /beacon-api /beacon-api
USER nobody
EXPOSE 8080
ENTRYPOINT ["/beacon-api"]
