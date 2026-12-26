FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
ARG VERSION=dev
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=${VERSION}" -o /out/knotwork ./cmd/knotwork

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/knotwork /usr/local/bin/knotwork
USER nonroot:nonroot
EXPOSE 8776
ENTRYPOINT ["/usr/local/bin/knotwork"]
# The panel needs a token here: -e KNOTWORK_TOKEN=...
CMD ["serve", "-addr", "0.0.0.0:8776", "-listen-any"]
