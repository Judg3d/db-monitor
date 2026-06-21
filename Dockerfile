FROM golang:1.26.4-trixie AS build

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY main.go ./
COPY internal/ internal/
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/db-monitor .

FROM gcr.io/distroless/static-debian13

WORKDIR /app
COPY --from=build /out/db-monitor /usr/local/bin/db-monitor
COPY templates/ templates/

HEALTHCHECK --interval=30s --timeout=5s --retries=2 CMD ["db-monitor", "--healthcheck"]

CMD ["db-monitor"]
