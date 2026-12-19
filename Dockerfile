FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/devido ./cmd/devido && mkdir /out/data

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/devido /devido
COPY --from=build --chown=65532:65532 /out/data /data
ENV DEVIDO_ADDR=0.0.0.0:8080 DEVIDO_DB=/data/devido.db
VOLUME /data
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/devido"]
