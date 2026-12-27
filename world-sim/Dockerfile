# Stage 1: build a static binary.
FROM golang:1.27.5-alpine AS build
WORKDIR /src

# Copy only the module files first: this layer (and the downloaded modules)
# stays cached until go.mod or go.sum change, not on every code edit.
COPY go.mod go.sum ./
RUN go mod download

COPY . .
# CGO_ENABLED=0 gives a fully static binary that needs no libc, so it can run
# on scratch. -trimpath drops local paths; -s -w strips debug symbols.
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /world-sim .

# Stage 2: an empty image holding only the binary.
FROM scratch
COPY --from=build /world-sim /world-sim
# 65534 is the conventional "nobody" user; scratch has no /etc/passwd,
# so it is given numerically.
USER 65534:65534
ENTRYPOINT ["/world-sim"]
