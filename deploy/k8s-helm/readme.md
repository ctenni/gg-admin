### k8s v1.23.6 部署文件升级笔记
1. k8s 版本 v1.23.6
2. redis etcd mysql 使用helm部署 
2. 使用nfs作为共享资源服务器
### 测试
1. login之后，请求api提示403
   1. 解决
      1. 项目启动之后，插入了casbin的数据。这个时候，api中的CasbinRuleService.CheckRbac，使用的之前加载的缓存数据
   2. 优化
      1. 修改casbin_rule表的数据是需要重启 rpc-auth-hub的deploy
      2. 因为在rpc-auth-hub的svc中再启动的时候调用initCasbinRBAC方法，初始化RBAC策略。
      3. 解决思路：
         1. 每次rbac的CRUD操作，都调用initCasbinRBAC方法(将其改为导出的函数)