FROM golang:1.22 AS build
WORKDIR /src
COPY . .
RUN go build -o /out/health-check ./services/health-check

FROM gcr.io/distroless/base-debian12
WORKDIR /app
COPY --from=build /out/health-check /app/health-check
EXPOSE 8080
ENTRYPOINT ["/app/health-check"]

