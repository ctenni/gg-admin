FROM golang:latest AS builder

LABEL stage=gobuilder

ENV CGO_ENABLED 0
ENV GOOS linux
ENV GOPROXY https://goproxy.cn,direct

WORKDIR /build/gg-admin
RUN echo $GOPATH
COPY . .
COPY rpc/authHub/etc /app/etc
RUN go build -C rpc/authHub --ldflags="-s -w" -o /app/authHub authHub.go


FROM alpine:latest

RUN echo -e http://mirrors.ustc.edu.cn/alpine/v3.13/main/ > /etc/apk/repositories
RUN cat /etc/apk/repositories
RUN apk update --no-cache
RUN apk add --no-cache ca-certificates
RUN apk add --no-cache tzdata
ENV TZ Asia/Shanghai
ENV CONFIG_FILE etc/authHub7030.yaml

WORKDIR /app
COPY --from=builder /app/authHub /app/authHub
COPY --from=builder /app/etc /app/etc

EXPOSE 7030
CMD ["sh", "-c", "./authHub -f ${CONFIG_FILE}"]
