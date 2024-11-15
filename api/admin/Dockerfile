FROM golang:latest AS builder

LABEL stage=gobuilder

ENV CGO_ENABLED 0
ENV GOOS linux
ENV GOPROXY https://goproxy.cn,direct

WORKDIR /build/gg-admin
RUN echo $GOPATH
COPY . .
RUN if [ ! -f api/admin/go.mod ]; then echo "api/admin/go.mod not found"; exit 1; fi
COPY api/admin/etc /app/etc

RUN go build -C api/admin --ldflags="-s -w" -o /app/admin admin.go


FROM alpine

RUN echo -e http://mirrors.ustc.edu.cn/alpine/v3.13/main/ > /etc/apk/repositories
RUN cat /etc/apk/repositories
RUN apk update --no-cache
RUN apk add --no-cache ca-certificates
RUN apk add --no-cache tzdata
ENV TZ Asia/Shanghai
ENV CONFIG_FILE etc/admin-api8010.yaml

WORKDIR /app
COPY --from=builder /app/admin /app/admin
COPY --from=builder /app/etc /app/etc

EXPOSE 8010
CMD ["sh", "-c", "./admin -f ${CONFIG_FILE}"]

