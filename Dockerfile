FROM golang:1.25-bookworm AS build
WORKDIR /src
COPY api/go.* ./
RUN go mod download
COPY api/ ./
RUN CGO_ENABLED=0 go build -trimpath -o /out/api .
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/api /api
COPY web/ /web/
ENV WEB_DIR=/web
ENTRYPOINT ["/api"]
