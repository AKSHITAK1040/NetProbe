FROM golang:1.22 AS build
WORKDIR /src
COPY . .
RUN go build -o /out/dashboard ./services/dashboard

FROM gcr.io/distroless/base-debian12
WORKDIR /app
COPY --from=build /out/dashboard /app/dashboard
EXPOSE 8080
ENTRYPOINT ["/app/dashboard"]

