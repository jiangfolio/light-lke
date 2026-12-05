-- 增量：多知识库（库 + 文档）
USE light_gozero;

CREATE TABLE IF NOT EXISTS biz_knowledge_base (
    id          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    name        VARCHAR(128)    NOT NULL DEFAULT '' COMMENT '知识库名称',
    description VARCHAR(512)    NOT NULL DEFAULT '' COMMENT '简介',
    status      TINYINT         NOT NULL DEFAULT 1 COMMENT '1启用 0停用',
    created_by  BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建人',
    updated_by  BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '更新人',
    created_at  DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    updated_at  DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
    PRIMARY KEY (id),
    KEY idx_biz_knowledge_base_status (status),
    KEY idx_biz_knowledge_base_updated (updated_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='门户知识库（库）';

-- 文档增加 kb_id
SET @col_exists := (
  SELECT COUNT(*) FROM information_schema.COLUMNS
  WHERE TABLE_SCHEMA = DATABASE()
    AND TABLE_NAME = 'biz_knowledge_doc'
    AND COLUMN_NAME = 'kb_id'
);
SET @sql := IF(@col_exists = 0,
  'ALTER TABLE biz_knowledge_doc ADD COLUMN kb_id BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT ''所属知识库ID'' AFTER id, ADD KEY idx_biz_knowledge_doc_kb (kb_id, status, index_status)',
  'SELECT 1');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- 默认库 + 回填旧文档
INSERT INTO biz_knowledge_base (name, description, status, created_by, updated_by)
SELECT '默认知识库', '系统迁移自动创建的默认库', 1, 0, 0
FROM DUAL
WHERE NOT EXISTS (SELECT 1 FROM biz_knowledge_base WHERE name = '默认知识库' LIMIT 1);

UPDATE biz_knowledge_doc d
JOIN (SELECT id FROM biz_knowledge_base WHERE name = '默认知识库' ORDER BY id ASC LIMIT 1) b
SET d.kb_id = b.id
WHERE d.kb_id = 0;

-- 隐藏菜单：库内文档
INSERT INTO sys_resources
(parent_id, name, type, perm_code, path, component_path, redirect, route_name, icon, hidden, keep_alive, affix, sort, status, created_by, updated_by)
SELECT d.id, '库内文档', 'menu', NULL, 'rag/docs', 'biz/rag/docs', '', 'BizRagDocs', 'file-text', 1, 1, 0, 2, 1, 0, 0
FROM sys_resources d
WHERE d.route_name = 'Biz' AND d.type = 'directory'
  AND NOT EXISTS (SELECT 1 FROM sys_resources WHERE route_name = 'BizRagDocs' AND type = 'menu')
LIMIT 1;

INSERT INTO rel_role_resources (role_id, resource_id, resource_type, created_by)
SELECT r.id, res.id, res.type, 0
FROM sys_role r
JOIN sys_resources res ON res.route_name = 'BizRagDocs'
WHERE r.code = 'super_admin'
  AND NOT EXISTS (
    SELECT 1 FROM rel_role_resources rr
    WHERE rr.role_id = r.id AND rr.resource_id = res.id
  );
