create table applications
(
    id              int auto_increment
        primary key,
    server_id       int                                   not null,
    customer_name   varchar(50)                           not null,
    contact         varchar(50)                           not null,
    usage_desc      text                                  null comment 'ç”¨é€”è¯´æ˜Ž',
    duration_months int         default 1                 not null,
    status          varchar(20) default 'Pending'         null comment 'å®¡æ ¸çŠ¶æ€',
    created_at      timestamp   default CURRENT_TIMESTAMP null,
    user_id         int                                   not null comment '申请人ID',
    assigned_info   text                                  null comment '审核通过后分配的IP和密码等信息'
);

create table servers
(
    id            int auto_increment
        primary key,
    name          varchar(100)   not null comment 'å•†å“åç§°',
    cpu           varchar(100)   not null comment 'CPUé…ç½®',
    gpu           varchar(100)   null comment 'GPUé…ç½®',
    memory        varchar(50)    not null comment 'å†…å­˜',
    bandwidth     varchar(50)    not null comment 'ç½‘ç»œå¸¦å®½',
    defense       varchar(50)    not null comment 'é˜²å¾¡èƒ½åŠ›',
    price_monthly decimal(10, 2) not null comment 'æœˆä»˜ä»·æ ¼'
);

create table settings
(
    id              int          default 1                                          not null
        primary key,
    platform_name   varchar(100) default '算力平台租赁系统'                         null,
    copyright       varchar(255) default '© 2026 某某科技网络有限公司 保留所有权利' null,
    bg_image        text                                                            null comment '登录背景图片URL',
    company_intro   text                                                            null,
    enterprise_desc text                                                            null,
    contact_info    text                                                            null
);

create table users
(
    id       int auto_increment
        primary key,
    username varchar(50)                not null,
    password varchar(100)               not null,
    role     varchar(20) default 'user' null comment '角色: admin 或 user',
    constraint username
        unique (username)
);

