create database gg_admin DEFAULT CHARSET utf8mb4 COLLATE utf8mb4_general_ci;

create user 'gg_admin'@'%' identified with mysql_native_password by 'gg_admin';
create user 'gg_admin'@'localhost' identified with mysql_native_password by 'gg_admin';

grant all privileges on gg_admin.* to 'gg_admin'@'%';
grant all privileges on gg_admin.* to 'gg_admin'@'localhost';


flush privileges;