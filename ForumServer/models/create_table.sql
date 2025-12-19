DROP TABLE IF EXISTS `user`;
CREATE TABLE `user`
(
    `id`          bigint(20) NOT NULL AUTO_INCREMENT,
    `user_id`     bigint(20) NOT NULL,
    `username`    varchar(64)  NOT NULL,
    `password`    varchar(64) NOT NULL,
    `email`       varchar(64) ,
    `gender`      tinyint(4) NOT NULL DEFAULT '0',
    `create_time` timestamp DEFAULT CURRENT_TIMESTAMP,
    `update_time` timestamp  DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    UNIQUE KEY `idx_username` (`username`) USING BTREE,
    UNIQUE KEY `idx_user_id` (`user_id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

DROP TABLE IF EXISTS `community`;
CREATE TABLE `community` (
    `id` int(11) NOT NULL AUTO_INCREMENT,
    `community_id`int(10) unsigned NOT NULL,
    `community_name`varchar(128) not null ,
    `introduction` varchar(256)not null,
    `create_time`timestamp not null default current_timestamp,
    `update_time`timestamp not null default current_timestamp on update current_timestamp,
     PRIMARY KEY (`id`),
    UNIQUE KEY `idx_community_id`(`community_id`),
    unique key `idx_community_name`(`community_name`)
)ENGINE =InnoDB DEFAULT CHARSET=utf8mb4 COLLATE= utf8mb4_general_ci;

INSERT INTO `community`(`id`, `community_id`, `community_name`, `introduction`) VALUES ('1', '1', 'Go', 'Golang');

insert into `community`(`id`,`community_id`,`community_name`,`introduction`) values('2','2','leetcode','');
insert into `community`(`id`,`community_id`,`community_name`,`introduction`) values('3','3','LOL','goodgame');
insert into `community`(`id`,`community_id`,`community_name`,`introduction`) values('4','4','CSGO','mom');



DROP TABLE IF EXISTS `post`;
create table `post`(
    `id` bigint(20) not null auto_increment,
    `post_id`bigint(20)not null comment"帖子id",
    `title`varchar(128)not null comment "标题",
    `content`varchar(8192)not null comment "内容",
    `author_id`bigint(20)not null comment "创建者id",
    `community_id`bigint(20)not null comment"所属社区id",
    `status`tinyint(4)not null default 1 comment "帖子状态",
    `create_time`timestamp default current_timestamp,
    `update_time`timestamp default  current_timestamp on update  current_timestamp,
    primary key (`id`),
    unique key `idx_post_id`(`post_id`),
    key `idx_author_id`(`author_id`),
    key `idx_community_id`(`community_id`)


)engine=innodb default charset =utf8mb4 collate =utf8mb4_general_ci;