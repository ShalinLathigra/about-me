## Create a first builder image
#FROM golang:1.26 AS builder
#WORKDIR /src
#
## Copies go dependencies in to environment
#COPY go.mod go.sum* ./
#RUN go mod download
#
## Build a binary
#COPY . .
#RUN CGO_ENABLED=0 GOOS=linux go build -o /out/app .
#
## Copy output to a tiny image for actually running later
#FROM gcr.io/distroless/static-debian12:nonroot
#COPY --from=builder /out/app /app
#EXPOSE 8080
#ENTRYPOINT ["/app"]

# Testing Builds, everything stays in the main container
FROM golang:1.26 AS builder
WORKDIR /src

# Copies go dependencies in to environment
COPY go.mod go.sum* ./
RUN go mod download

# Build a binary
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /app .
EXPOSE 8080
ENTRYPOINT ["/app"]
