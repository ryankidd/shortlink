FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/shortlinkd ./cmd/shortlinkd

FROM alpine:3.20
COPY --from=build /out/shortlinkd /usr/local/bin/shortlinkd
EXPOSE 8080
ENTRYPOINT ["shortlinkd"]
