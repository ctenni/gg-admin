docker tag 6b1e38763f40 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/kube-controllers:v3.27.4
docker tag dc6f84c32585 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/cni:v3.27.4
docker tag 72bfa61e35b3 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/pod2daemon-flexvol:v3.27.4
docker tag 3dd4390f2a85 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/node:v3.27.4
docker tag aa81987f764d 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/ks-console:v3.4.1
docker tag 2a2294b6c6af 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/ks-controller-manager:v3.4.1
docker tag c486abe6f1cc 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/ks-apiserver:v3.4.1
docker tag 9e179bacf43c 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/alpine:3.14
docker tag ff71cd4ea5ae 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/k8s-dns-node-cache:1.22.20
docker tag 62bc5d8258d6 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/kube-apiserver:v1.23.17
docker tag bc6794cb54ac 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/kube-scheduler:v1.23.17
docker tag f21c8d21558c 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/kube-proxy:v1.23.17
docker tag 1dab4fc7b6e0 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/kube-controller-manager:v1.23.17
docker tag 7558bc54e8a2 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/redis:5.0.14-alpine
docker tag e88cfb3a763b 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/linux-utils:3.3.0
docker tag 1dbe0e931976 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/node-exporter:v1.3.1
docker tag a4ca41631cc7 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/coredns:1.8.6
docker tag 6270bb605e12 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/pause:3.6
docker tag 29589495df8d 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/kube-rbac-proxy:v0.11.0


docker push 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/kube-controllers:v3.27.4
docker push 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/cni:v3.27.4
docker push 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/pod2daemon-flexvol:v3.27.4
docker push 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/node:v3.27.4
docker push 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/ks-console:v3.4.1
docker push 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/ks-controller-manager:v3.4.1
docker push 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/ks-apiserver:v3.4.1
docker push 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/alpine:3.14
docker push 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/k8s-dns-node-cache:1.22.20
docker push 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/kube-apiserver:v1.23.17
docker push 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/kube-scheduler:v1.23.17
docker push 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/kube-proxy:v1.23.17
docker push 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/kube-controller-manager:v1.23.17
docker push 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/redis:5.0.14-alpine
docker push 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/linux-utils:3.3.0
docker push 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/node-exporter:v1.3.1
docker push 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/coredns:1.8.6
docker push 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/pause:3.6
docker push 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/kube-rbac-proxy:v0.11.0

docker rmi 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/kube-controllers:v3.27.4
docker rmi 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/cni:v3.27.4
docker rmi 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/pod2daemon-flexvol:v3.27.4
docker rmi 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/node:v3.27.4
docker rmi 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/ks-console:v3.4.1
docker rmi 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/ks-controller-manager:v3.4.1
docker rmi 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/ks-apiserver:v3.4.1
docker rmi 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/alpine:3.14
docker rmi 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/k8s-dns-node-cache:1.22.20
docker rmi 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/kube-apiserver:v1.23.17
docker rmi 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/kube-scheduler:v1.23.17
docker rmi 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/kube-proxy:v1.23.17
docker rmi 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/kube-controller-manager:v1.23.17
docker rmi 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/redis:5.0.14-alpine
docker rmi 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/linux-utils:3.3.0
docker rmi 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/node-exporter:v1.3.1
docker rmi 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/coredns:1.8.6
docker rmi 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/pause:3.6
docker rmi 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/kube-rbac-proxy:v0.11.0


# worker 节点
docker tag 6b1e38763f40 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/kube-controllers:v3.27.4
docker tag dc6f84c32585 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/cni:v3.27.4
docker tag 72bfa61e35b3 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/pod2daemon-flexvol:v3.27.4
docker tag 3dd4390f2a85 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/node:v3.27.4
docker tag 52687313354f 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/haproxy:2.9.6-alpineine
docker tag 2c35ec9a2c18 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/notification-manager:v2.3.0
docker tag 9e179bacf43c 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/alpine:3.14
docker tag ff71cd4ea5ae 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/k8s-dns-node-cache:1.22.20
docker tag f21c8d21558c 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/kube-proxy:v1.23.17
docker tag 6b9895947e9e 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/prometheus:v2.39.1
docker tag ec6e2d871c54 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/kube-state-metrics:v2.6.0
docker tag e88cfb3a763b 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/linux-utils:3.3.0
docker tag 7c63de88523a 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/prometheus-config-reloader:v0.55.1
docker tag b30c215b787f 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/prometheus-operator:v0.55.1
docker tag 1dbe0e931976 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/node-exporter:v1.3.1
docker tag a4ca41631cc7 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/coredns:1.8.6
docker tag 4b47c43ec6ab 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/notification-tenant-sidecar:v3.2.0
docker tag 6270bb605e12 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/pause:3.6
docker tag ba2b418f427c 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/alertmanager:v0.23.0
docker tag 29589495df8d 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/kube-rbac-proxy:v0.11.0
docker tag f1d8a00ae690 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/snapshot-controller:v4.0.0
docker tag 846921f0fe0e 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/defaultbackend-amd64:1.4

docker push 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/kube-controllers:v3.27.4
docker push 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/cni:v3.27.4
docker push 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/pod2daemon-flexvol:v3.27.4
docker push 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/node:v3.27.4
docker push 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/haproxy:2.9.6-alpineine
docker push 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/notification-manager:v2.3.0
docker push 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/alpine:3.14
docker push 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/k8s-dns-node-cache:1.22.20
docker push 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/kube-proxy:v1.23.17
docker push 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/prometheus:v2.39.1
docker push 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/kube-state-metrics:v2.6.0
docker push 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/linux-utils:3.3.0
docker push 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/prometheus-config-reloader:v0.55.1
docker push 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/prometheus-operator:v0.55.1
docker push 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/node-exporter:v1.3.1
docker push 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/coredns:1.8.6
docker push 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/notification-tenant-sidecar:v3.2.0
docker push 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/pause:3.6
docker push 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/alertmanager:v0.23.0
docker push 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/kube-rbac-proxy:v0.11.0
docker push 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/snapshot-controller:v4.0.0
docker push 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/defaultbackend-amd64:1.4

docker rmi 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/kube-controllers:v3.27.4
docker rmi 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/cni:v3.27.4
docker rmi 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/pod2daemon-flexvol:v3.27.4
docker rmi 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/node:v3.27.4
docker rmi 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/haproxy:2.9.6-alpineine
docker rmi 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/notification-manager:v2.3.0
docker rmi 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/alpine:3.14
docker rmi 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/k8s-dns-node-cache:1.22.20
docker rmi 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/kube-proxy:v1.23.17
docker rmi 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/prometheus:v2.39.1
docker rmi 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/kube-state-metrics:v2.6.0
docker rmi 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/linux-utils:3.3.0
docker rmi 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/prometheus-config-reloader:v0.55.1
docker rmi 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/prometheus-operator:v0.55.1
docker rmi 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/node-exporter:v1.3.1
docker rmi 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/coredns:1.8.6
docker rmi 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/notification-tenant-sidecar:v3.2.0
docker rmi 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/pause:3.6
docker rmi 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/alertmanager:v0.23.0
docker rmi 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/kube-rbac-proxy:v0.11.0
docker rmi 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/snapshot-controller:v4.0.0
docker rmi 192.168.0.50:5443/registry.cn-beijing.aliyuncs.com/kubesphereio/defaultbackend-amd64:1.4