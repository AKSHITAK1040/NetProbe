FROM golang:1.22 AS build
WORKDIR /src
COPY . .
RUN go build -o /out/alert-manager ./services/alert-manager

FROM gcr.io/distroless/base-debian12
WORKDIR /app
COPY --from=build /out/alert-manager /app/alert-manager
EXPOSE 8080
ENTRYPOINT ["/app/alert-manager"]

