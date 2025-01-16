FROM 10.0.0.50:5443/base/alpine:latest

RUN echo '开始构建...'

RUN echo -e http://mirrors.ustc.edu.cn/alpine/v3.13/main/ > /etc/apk/repositories
RUN cat /etc/apk/repositories
RUN apk update --no-cache
RUN apk update && \
    apk add --no-cache curl vim wget busybox-extras
RUN apk add --no-cache ca-certificates
RUN apk add --no-cache tzdata
ENV TZ Asia/Shanghai
ENV CONFIG_FILE etc/k8sApi7040.yaml

WORKDIR /app
COPY rpc/k8sApi/k8sApi /app/k8sApi
COPY rpc/k8sApi/etc /app/etc

EXPOSE 7040
CMD ["sh", "-c", "./k8sApi -f ${CONFIG_FILE}"]

RUN echo '构建结束...'
