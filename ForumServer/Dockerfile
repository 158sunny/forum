from golang:alpine as builder

env go111module=on \
    goproxy=http://goproxy.cn,direct\
    cgo_enabled=0\
    goss=linux\
    goarch=amd64

workdir /build

copy . .

run go mod download

run go build -o webApp .

from scratch
copy ./static /static
copy ./templates /templates


copy config.yaml /conf/config.yaml

copy --from=builder /build/webApp /

entrypoint ["/webApp","--config","conf/config.yaml"]

