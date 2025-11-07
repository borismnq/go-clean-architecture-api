FROM golang:1.23-alpine as build
WORKDIR /go/src/app
COPY . .
RUN go mod download
RUN go build -ldflags="-s -w" -gcflags="all=-trimpath=$(go env GOMODCACHE)" -trimpath -o app ./src

FROM alpine:3.20
WORKDIR /usr/local/bin
COPY --from=build /go/src/app/app ./app
CMD ["app"]
