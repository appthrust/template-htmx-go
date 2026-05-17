FROM golang:1.23-alpine AS build
WORKDIR /src
COPY . .
RUN go mod tidy
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/app .

FROM gcr.io/distroless/static-debian12
WORKDIR /
COPY --from=build /out/app /app
EXPOSE 8080
ENTRYPOINT ["/app"]
