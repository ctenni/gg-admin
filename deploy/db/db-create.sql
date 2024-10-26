create database go_zero_bms DEFAULT CHARSET utf8mb4 COLLATE utf8mb4_general_ci;

grant all privileges on go_zero_bms.* to 'go_zero_bms'@'%';
grant all privileges on go_zero_bms.* to 'go_zero_bms'@'localhost';

create user 'go_zero_bms'@'%' identified with mysql_native_password by 'go_zero_bms';
create user 'go_zero_bms'@'localhost' identified with mysql_native_password by 'go_zero_bms';

flush privileges;