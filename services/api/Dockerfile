FROM golang:1.22 AS build
WORKDIR /src
COPY . .
RUN go build -o /out/api ./services/api

FROM gcr.io/distroless/base-debian12
WORKDIR /app
COPY --from=build /out/api /app/api
EXPOSE 8080
ENTRYPOINT ["/app/api"]

