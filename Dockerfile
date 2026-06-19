FROM golang:1.22-alpine AS build
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /pulse ./cmd/pulse

FROM gcr.io/distroless/static-debian12
COPY --from=build /pulse /pulse
COPY config.json /config.json
EXPOSE 8080 8081
ENTRYPOINT ["/pulse", "-config", "/config.json"]
