CREATE DATABASE IF NOT EXISTS server_rental DEFAULT CHARSET utf8mb4;
USE server_rental;

CREATE TABLE `servers` (
  `id` INT AUTO_INCREMENT PRIMARY KEY,
  `name` VARCHAR(100) NOT NULL COMMENT '商品名称',
  `cpu` VARCHAR(100) NOT NULL COMMENT 'CPU配置',
  `gpu` VARCHAR(100) DEFAULT NULL COMMENT 'GPU配置',
  `memory` VARCHAR(50) NOT NULL COMMENT '内存',
  `bandwidth` VARCHAR(50) NOT NULL COMMENT '网络带宽',
  `defense` VARCHAR(50) NOT NULL COMMENT '防御能力',
  `price_monthly` DECIMAL(10, 2) NOT NULL COMMENT '月付价格'
);

CREATE TABLE `applications` (
  `id` INT AUTO_INCREMENT PRIMARY KEY,
  `server_id` INT NOT NULL,
  `customer_name` VARCHAR(50) NOT NULL,
  `contact` VARCHAR(50) NOT NULL,
  `usage_desc` TEXT COMMENT '用途说明',
  `duration_months` INT NOT NULL DEFAULT 1,
  `status` VARCHAR(20) DEFAULT 'Pending' COMMENT '审核状态',
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

INSERT INTO `servers` (`name`, `cpu`, `gpu`, `memory`, `bandwidth`, `defense`, `price_monthly`) VALUES 
('高性能计算节点(H200)', '双路 EPYC 9654 192核', '8x NVIDIA H200 141GB', '2TB', '400G InfiniBand', '100G', 59990.00),
('深度学习集群(RTX 5090)', 'Intel Xeon Platinum', '8x NVIDIA RTX 5090', '512GB', '100G 网络', '50G', 15990.00);
