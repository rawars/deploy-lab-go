FROM golang:1.23.12-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY api ./api
COPY cmd ./cmd
RUN go test -v ./...
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /server ./cmd/server

FROM scratch
COPY --from=build /server /server
USER 65532:65532
ENV PORT=3000
EXPOSE 3000
ENTRYPOINT ["/server"]
