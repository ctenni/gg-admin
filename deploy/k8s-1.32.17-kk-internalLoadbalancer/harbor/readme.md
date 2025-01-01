### 离线安装包
- 可以从123盘中下载（study-harbor）
### 生成ca、私钥、csr、公钥
openssl genrsa -out ca.key 4096

openssl req -x509 -new -nodes -sha512 -days 3650 \
-subj "/C=CN/ST=Beijing/L=Beijing/O=example/OU=Personal/CN=MyPersonal Root CA" \
-key ca.key \
-out ca.crt

openssl genrsa -out 192.168.0.50.key 4096

openssl req -sha512 -new \
-subj "/C=CN/ST=Beijing/L=Beijing/O=example/OU=Personal/CN=192.168.0.50" \
-key 192.168.0.50.key \
-out 192.168.0.50.csr


cat > v3.ext <<-EOF
authorityKeyIdentifier=keyid,issuer
basicConstraints=CA:FALSE
keyUsage = digitalSignature, nonRepudiation, keyEncipherment, dataEncipherment
extendedKeyUsage = serverAuth
subjectAltName = @alt_names

[alt_names]
DNS.1=192.168.0.50
DNS.2=yourdomain
DNS.3=k8s-harbor-50
EOF


openssl x509 -req -sha512 -days 3650 \
-extfile v3.ext \
-CA ca.crt -CAkey ca.key -CAcreateserial \
-in 192.168.0.50.csr \
-out 192.168.0.50.crt

### 下边的步骤，配置harbor服务端的https访问
mkdir -p /harbor/cert

cp 192.168.0.50.crt /harbor/cert/
cp 192.168.0.50.key /harbor/cert/

### 下边步骤，配置docker客户端访问
openssl x509 -inform PEM -in 192.168.0.50.crt -out 192.168.0.50.cert
#### 打包
zip -r 192.168.0.50-harbor-ca.zip 192.168.0.50.cert 192.168.0.50.key ca.crt
#### 修改docker资源库配置
```json
{
  "log-opts": {
    "max-size": "5m",
    "max-file":"3"
  },
  "insecure-registries":["192.168.0.50:5443"],
  "exec-opts": ["native.cgroupdriver=systemd"]
}
```
##### 上传到docker客户端
mkdir -p /etc/docker/certs.d/192.168.0.50:5443
cd /etc/docker/certs.d/192.168.0.50:5443
rz
unzip 192.168.0.50-harbor-ca.zip
systemctl restart docker
docker login -u admin -p HarborAbc@123456 192.168.0.50:5443

### 安装最新版docker-compose
```shell
curl -SL https://github.com/docker/compose/releases/download/v2.32.0/docker-compose-linux-x86_64 -o /usr/local/bin/docker-compose
chmod +x /usr/local/bin/docker-compose
```