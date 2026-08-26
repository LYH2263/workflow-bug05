FROM golang:1.22-bookworm AS build
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 go build -o /workflowd ./cmd/workflowd

FROM gcr.io/distroless/static-debian12
COPY --from=build /workflowd /workflowd
EXPOSE 8233
ENTRYPOINT ["/workflowd"]
