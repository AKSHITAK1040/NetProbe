FROM golang:1.22 AS build
WORKDIR /src
COPY . .
RUN go build -o /out/metrics-collector ./services/metrics-collector

FROM gcr.io/distroless/base-debian12
WORKDIR /app
COPY --from=build /out/metrics-collector /app/metrics-collector
EXPOSE 8080
ENTRYPOINT ["/app/metrics-collector"]

