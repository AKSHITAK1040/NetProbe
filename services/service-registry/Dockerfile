FROM golang:1.22 AS build
WORKDIR /src
COPY . .
RUN go build -o /out/service-registry ./services/service-registry

FROM gcr.io/distroless/base-debian12
WORKDIR /app
COPY --from=build /out/service-registry /app/service-registry
EXPOSE 8080 9090
ENTRYPOINT ["/app/service-registry"]

