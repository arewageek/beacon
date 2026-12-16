FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /beacon-api ./cmd/api

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /beacon-api /beacon-api
EXPOSE 8080
ENTRYPOINT ["/beacon-api"]
