CREATE DATABASE IF NOT EXISTS server_rental DEFAULT CHARSET utf8mb4 COLLATE utf8mb4_general_ci;
USE server_rental;

-- --------------------------------------------------------
-- Table 1: 用户角色认证表 (users)
-- --------------------------------------------------------
CREATE TABLE IF NOT EXISTS `users` (
  `id` INT AUTO_INCREMENT PRIMARY KEY,
  `username` VARCHAR(50) UNIQUE NOT NULL COMMENT '登录账号',
  `password` VARCHAR(100) NOT NULL COMMENT '明文密码/哈希密文',
  `role` VARCHAR(20) DEFAULT 'user' COMMENT '角色权限: admin(管理员) 或 user(普通用户)'
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='系统账户表';

-- 预置核心管理员默认凭证 (admin / admin123)
INSERT IGNORE INTO `users` (`id`, `username`, `password`, `role`) VALUES (1, 'admin', 'admin123', 'admin');


-- --------------------------------------------------------
-- Table 2: 算力商品节点库表 (servers)
-- --------------------------------------------------------
CREATE TABLE IF NOT EXISTS `servers` (
  `id` INT AUTO_INCREMENT PRIMARY KEY,
  `name` VARCHAR(100) NOT NULL COMMENT '算力商品/集群显示名称',
  `cpu` VARCHAR(100) NOT NULL COMMENT 'CPU核心及硬件型号',
  `gpu` VARCHAR(100) DEFAULT NULL COMMENT 'GPU多卡型号（可为空，完美兼容纯CPU计算节点）',
  `memory` VARCHAR(50) NOT NULL COMMENT '系统高速内存配置',
  `bandwidth` VARCHAR(50) NOT NULL COMMENT '骨干网带宽/专线能力',
  `defense` VARCHAR(50) NOT NULL COMMENT 'DDoS/流量清洗防护值',
  `price_monthly` DECIMAL(10, 2) NOT NULL COMMENT '月租金价格(元)'
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='算力节点库存商品表';


-- --------------------------------------------------------
-- Table 3: 客户租赁调度申请工单表 (applications)
-- --------------------------------------------------------
CREATE TABLE IF NOT EXISTS `applications` (
  `id` INT AUTO_INCREMENT PRIMARY KEY,
  `server_id` INT NOT NULL COMMENT '关联的算力商品ID',
  `user_id` INT NOT NULL COMMENT '申请人账户用户ID',
  `customer_name` VARCHAR(50) NOT NULL COMMENT '真实姓名/项目团队名称',
  `contact` VARCHAR(50) NOT NULL COMMENT '手机号/通信联系方式',
  `usage_desc` TEXT COMMENT '具体研究方向/环境依赖技术用途说明',
  `duration_months` INT NOT NULL DEFAULT 1 COMMENT '意向租赁周期时长(月)',
  `status` VARCHAR(20) DEFAULT 'Pending' COMMENT '工单生命周期状态: Pending(待审批), Approved(开通交付), Rejected(驳回)',
  `assigned_info` TEXT COMMENT '审批通过开通后，管理员分配下发的IP、SSH账号及初始化密码凭证',
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '工单发起时间',
  CONSTRAINT `fk_app_user` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='资源调度租赁工单表';


-- --------------------------------------------------------
-- Table 4: 官网门户与平台客制化白标配置表 (settings)
-- --------------------------------------------------------
CREATE TABLE IF NOT EXISTS `settings` (
  `id` INT PRIMARY KEY DEFAULT 1,
  `platform_name` VARCHAR(100) DEFAULT '算力平台租赁系统' COMMENT '系统动态标题/Logo名称',
  `copyright` VARCHAR(255) DEFAULT '© 2026 算力平台网络中心 保留所有权利' COMMENT '底部全局公司商标与版权声明',
  `bg_image` TEXT COMMENT '预留外观扩展字段',
  `company_intro` TEXT COMMENT '官网门户落地页：公司/数据中心全局介绍',
  `enterprise_desc` TEXT COMMENT '官网门户落地页：核心技术/网络互联优势',
  `contact_info` TEXT COMMENT '官网门户落地页：联系电话/邮箱/机房地址通道说明'
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='平台客制化外观与门户内容配置表';

-- 预置首条初始化系统全局外观设置
INSERT IGNORE INTO `settings` (`id`, `platform_name`, `copyright`, `company_intro`, `enterprise_desc`, `contact_info`) 
VALUES (1, '算力平台租赁系统', '© 2026 算力平台网络中心 保留所有权利', NULL, NULL, NULL);
