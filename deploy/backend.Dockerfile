FROM golang:1.26-bookworm AS compile
WORKDIR /src
COPY goapp/go.mod goapp/go.sum ./
RUN go mod download
COPY goapp/ ./
RUN mkdir /out && for cmd in api reports edge migrate; do go build -trimpath -o "/out/$cmd" "./cmd/$cmd"; done
FROM debian:bookworm-slim
COPY --from=compile /out/ /usr/local/bin/
RUN useradd --system --uid 10001 --no-create-home rental
USER 10001
ENTRYPOINT ["/usr/local/bin/api"]
