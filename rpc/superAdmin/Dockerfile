FROM golang:latest AS builder

LABEL stage=gobuilder

ENV CGO_ENABLED 0
ENV GOOS linux
ENV GOPROXY https://goproxy.cn,direct

WORKDIR /build/gg-admin
RUN echo $GOPATH
COPY . .
COPY rpc/superAdmin/etc /app/etc
RUN go build -C rpc/superAdmin --ldflags="-s -w" -o /app/superAdmin superAdmin.go


FROM alpine:latest

RUN echo -e http://mirrors.ustc.edu.cn/alpine/v3.13/main/ > /etc/apk/repositories
RUN cat /etc/apk/repositories
RUN apk update --no-cache
RUN apk add --no-cache ca-certificates
RUN apk add --no-cache tzdata
ENV TZ Asia/Shanghai
ENV CONFIG_FILE etc/superAdmin-rpc.yaml

WORKDIR /app
COPY --from=builder /app/superAdmin /app/superAdmin
COPY --from=builder /app/etc /app/etc

EXPOSE 7020
CMD ["sh", "-c", "./superAdmin -f ${CONFIG_FILE}"]
