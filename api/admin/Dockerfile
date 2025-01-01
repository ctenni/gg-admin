FROM 192.168.0.50:5443/base/alpine

RUN echo '开始构建...'

RUN echo -e http://mirrors.ustc.edu.cn/alpine/v3.13/main/ > /etc/apk/repositories
RUN cat /etc/apk/repositories
RUN apk update --no-cache
# 更新包索引并安装所需的软件包
RUN apk update && \
    apk add --no-cache curl vim wget busybox-extras
RUN apk add --no-cache ca-certificates
RUN apk add --no-cache tzdata
ENV TZ Asia/Shanghai
ENV CONFIG_FILE etc/api-admin8010.yaml

WORKDIR /app
COPY api/admin/admin /app/admin
COPY api/admin/etc /app/etc
COPY api/admin/resource /app/resource

EXPOSE 8010
CMD ["sh", "-c", "./admin -f ${CONFIG_FILE}"]

RUN echo '构建结束...'