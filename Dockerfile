FROM golang:1.20-alpine AS build
WORKDIR /src
COPY . .
RUN go build -o /bin/countries-api ./cmd/server

FROM alpine:3.18
COPY --from=build /bin/countries-api /bin/countries-api
EXPOSE 8000
ENTRYPOINT ["/bin/countries-api"]
