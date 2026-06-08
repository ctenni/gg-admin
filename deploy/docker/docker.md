###
每个服务使用docker容器化部署，之间通过服务名称通信，网络使用docker创建的桥接网络 gg-admin-network
镜像使用1层构建的镜像。镜像仓库地址请替换为实际使用的仓库：
your-registry.example.com/gg-admin: