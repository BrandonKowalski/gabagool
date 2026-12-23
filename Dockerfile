FROM golang:1.26-bookworm AS go

FROM golang:1.24-bullseye

RUN rm -rf /usr/local/go
COPY --from=go /usr/local/go /usr/local/go

RUN printf 'deb http://archive.debian.org/debian bullseye main\ndeb http://archive.debian.org/debian bullseye-updates main\ndeb http://archive.debian.org/debian-security bullseye-security main\n' > /etc/apt/sources.list \
    && apt-get -o Acquire::Check-Valid-Until=false update \
    && apt-get install -y \
    libsdl2-dev \
    libsdl2-ttf-dev \
    libsdl2-image-dev \
    libsdl2-gfx-dev

WORKDIR /build

COPY go.mod go.sum* ./

RUN go mod download

COPY . .
RUN go build -buildvcs=false -trimpath -ldflags="-s -w" -o /build/gabagool-test ./examples/testapp

CMD ["/bin/bash"]
