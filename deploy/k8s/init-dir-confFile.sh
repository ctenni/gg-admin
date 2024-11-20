#mysql
mkdir -p /home/minikube/gg-admin/mysql/data
chmod 777 -R /home/minikube/gg-admin/mysql/data
mkdir -p /home/minikube/gg-admin/mysql/logs
chmod 777 -R /home/minikube/gg-admin/mysql/logs
mkdir -p /home/minikube/gg-admin/mysql/mysql-files
chmod 777 -R /home/minikube/gg-admin/mysql/mysql-files
mkdir -p /home/minikube/gg-admin/mysql/init
chmod 777 -R /home/minikube/gg-admin/mysql/init
chmod 777 -R /home/minikube/gg-admin/mysql/
#redis
mkdir -p /home/minikube/gg-admin/redis/data
cp -a ./redis.conf /home/minikube/gg-admin/redis/
chmod 777 -R /home/minikube/gg-admin/redis/