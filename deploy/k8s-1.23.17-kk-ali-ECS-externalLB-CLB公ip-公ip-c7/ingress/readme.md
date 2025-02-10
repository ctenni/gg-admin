### 配合阿里的CLB使用
### 开启网关
1. kubesphere--集群设置--开启网关
2. 开启之后，项目网关选项--节点端口：http/https，目前在阿里的CLB中监听http端口也可
### 创建路由
1. kubesphere--应用负载--应用路由--创建
   1. 基本信息
      1. 名称：gg-admin-ingress
      2. 项目：gg-admin
   2. 路由规则
      1. 域名：gg-admin.com
      2. 协议：http
      3. 路径：
         1. /admin-api api-admin 8010 
         2. /admin-api/authHub api-admin8011 8011
      4. 可以使用ip，需要完成上边步骤之后，手动修改yaml文件：
         1. 