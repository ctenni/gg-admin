echo '关闭和开启harbor容器，好像有顺序！顺序根据install.sh执行时查看得到的！'
docker stop registryctl harbor-jobservice nginx harbor-portal harbor-core harbor-db registry redis harbor-log
docker start harbor-log harbor-db registryctl registry harbor-portal redis harbor-core harbor-jobservice nginx
