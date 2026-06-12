FROM golang:1.22 AS build
WORKDIR /src
COPY . .
RUN go build -o /out/simulator ./services/simulator

FROM gcr.io/distroless/base-debian12
WORKDIR /app
COPY --from=build /out/simulator /app/simulator
EXPOSE 8088
ENTRYPOINT ["/app/simulator"]

