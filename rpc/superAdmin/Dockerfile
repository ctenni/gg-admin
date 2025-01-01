FROM 192.168.0.50:5443/base/alpine:latest

RUN echo '开始构建...'

RUN echo -e http://mirrors.ustc.edu.cn/alpine/v3.13/main/ > /etc/apk/repositories
RUN cat /etc/apk/repositories
RUN apk update --no-cache
RUN apk update && \
    apk add --no-cache curl vim wget busybox-extras
RUN apk add --no-cache ca-certificates
RUN apk add --no-cache tzdata
ENV TZ Asia/Shanghai
ENV CONFIG_FILE etc/superAdmin7020.yaml

WORKDIR /app
COPY rpc/superAdmin/superAdmin /app/superAdmin
COPY rpc/superAdmin/etc /app/etc

EXPOSE 7020
CMD ["sh", "-c", "./superAdmin -f ${CONFIG_FILE}"]

RUN echo '构建结束...'
