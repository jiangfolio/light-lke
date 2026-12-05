-- 增量：知识库文档表、消息引用列、菜单权限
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

CREATE TABLE IF NOT EXISTS biz_knowledge_doc (
    id           BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    kb_id        BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '所属知识库ID',
    title        VARCHAR(256)    NOT NULL DEFAULT '' COMMENT '文档标题',
    file_id      BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT 'biz_file.id',
    status       TINYINT         NOT NULL DEFAULT 1 COMMENT '1启用 0停用',
    index_status TINYINT         NOT NULL DEFAULT 0 COMMENT '0待处理 1成功 2失败',
    index_error  VARCHAR(512)    NOT NULL DEFAULT '' COMMENT '索引失败原因',
    chunk_count  INT             NOT NULL DEFAULT 0 COMMENT '向量分块数',
    created_by   BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建人（sys_user）',
    updated_by   BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '更新人',
    created_at   DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    updated_at   DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
    PRIMARY KEY (id),
    KEY idx_biz_knowledge_doc_kb (kb_id, status, index_status),
    KEY idx_biz_knowledge_doc_status (status, index_status),
    KEY idx_biz_knowledge_doc_file (file_id),
    KEY idx_biz_knowledge_doc_updated (updated_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='门户知识库文档';

-- 助手消息引用 JSON
SET @col_exists := (
  SELECT COUNT(*) FROM information_schema.COLUMNS
  WHERE TABLE_SCHEMA = DATABASE()
    AND TABLE_NAME = 'biz_chat_message'
    AND COLUMN_NAME = 'citations'
);
SET @sql := IF(@col_exists = 0,
  'ALTER TABLE biz_chat_message ADD COLUMN citations JSON NULL COMMENT ''检索引用 JSON'' AFTER content',
  'SELECT 1');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- 顶级目录「知识库」（不挂在系统管理下）
INSERT INTO sys_resources
(parent_id, name, type, perm_code, path, component_path, redirect, route_name, icon, hidden, keep_alive, affix, sort, status, created_by, updated_by)
SELECT 0, '知识库', 'directory', NULL, '/biz', '', '/biz/rag', 'Biz', 'book-open', 0, 0, 0, 3, 1, 0, 0
FROM DUAL
WHERE NOT EXISTS (SELECT 1 FROM sys_resources WHERE route_name = 'Biz' AND type = 'directory');

-- 菜单与按钮（id 自增；按 route_name / perm_code 幂等）
INSERT INTO sys_resources
(parent_id, name, type, perm_code, path, component_path, redirect, route_name, icon, hidden, keep_alive, affix, sort, status, created_by, updated_by)
SELECT d.id, '知识库管理', 'menu', NULL, 'rag', 'biz/rag/index', '', 'BizRag', 'book-open', 0, 1, 0, 1, 1, 0, 0
FROM sys_resources d
WHERE d.route_name = 'Biz' AND d.type = 'directory'
  AND NOT EXISTS (SELECT 1 FROM sys_resources WHERE route_name = 'BizRag' AND type = 'menu')
LIMIT 1;

-- 已挂在系统管理下的旧菜单迁到知识库目录
UPDATE sys_resources m
JOIN sys_resources d ON d.route_name = 'Biz' AND d.type = 'directory'
SET m.parent_id = d.id,
    m.path = 'rag',
    m.sort = 1,
    m.updated_at = CURRENT_TIMESTAMP(3)
WHERE m.route_name = 'BizRag' AND m.type = 'menu'
  AND m.parent_id <> d.id;

INSERT INTO sys_resources
(parent_id, name, type, perm_code, path, component_path, redirect, route_name, icon, hidden, keep_alive, affix, sort, status, created_by, updated_by)
SELECT m.id, '知识库分页', 'button', 'biz:rag:page', '', '', '', '', '', 1, 0, 0, 1, 1, 0, 0
FROM sys_resources m
WHERE m.route_name = 'BizRag' AND m.type = 'menu'
  AND NOT EXISTS (SELECT 1 FROM sys_resources WHERE perm_code = 'biz:rag:page')
LIMIT 1;

INSERT INTO sys_resources
(parent_id, name, type, perm_code, path, component_path, redirect, route_name, icon, hidden, keep_alive, affix, sort, status, created_by, updated_by)
SELECT m.id, '知识库详情', 'button', 'biz:rag:detail', '', '', '', '', '', 1, 0, 0, 2, 1, 0, 0
FROM sys_resources m
WHERE m.route_name = 'BizRag' AND m.type = 'menu'
  AND NOT EXISTS (SELECT 1 FROM sys_resources WHERE perm_code = 'biz:rag:detail')
LIMIT 1;

INSERT INTO sys_resources
(parent_id, name, type, perm_code, path, component_path, redirect, route_name, icon, hidden, keep_alive, affix, sort, status, created_by, updated_by)
SELECT m.id, '知识库创建', 'button', 'biz:rag:create', '', '', '', '', '', 1, 0, 0, 3, 1, 0, 0
FROM sys_resources m
WHERE m.route_name = 'BizRag' AND m.type = 'menu'
  AND NOT EXISTS (SELECT 1 FROM sys_resources WHERE perm_code = 'biz:rag:create')
LIMIT 1;

INSERT INTO sys_resources
(parent_id, name, type, perm_code, path, component_path, redirect, route_name, icon, hidden, keep_alive, affix, sort, status, created_by, updated_by)
SELECT m.id, '知识库更新', 'button', 'biz:rag:update', '', '', '', '', '', 1, 0, 0, 4, 1, 0, 0
FROM sys_resources m
WHERE m.route_name = 'BizRag' AND m.type = 'menu'
  AND NOT EXISTS (SELECT 1 FROM sys_resources WHERE perm_code = 'biz:rag:update')
LIMIT 1;

INSERT INTO sys_resources
(parent_id, name, type, perm_code, path, component_path, redirect, route_name, icon, hidden, keep_alive, affix, sort, status, created_by, updated_by)
SELECT m.id, '知识库删除', 'button', 'biz:rag:delete', '', '', '', '', '', 1, 0, 0, 5, 1, 0, 0
FROM sys_resources m
WHERE m.route_name = 'BizRag' AND m.type = 'menu'
  AND NOT EXISTS (SELECT 1 FROM sys_resources WHERE perm_code = 'biz:rag:delete')
LIMIT 1;

INSERT INTO sys_resources
(parent_id, name, type, perm_code, path, component_path, redirect, route_name, icon, hidden, keep_alive, affix, sort, status, created_by, updated_by)
SELECT m.id, '知识库重建索引', 'button', 'biz:rag:reindex', '', '', '', '', '', 1, 0, 0, 6, 1, 0, 0
FROM sys_resources m
WHERE m.route_name = 'BizRag' AND m.type = 'menu'
  AND NOT EXISTS (SELECT 1 FROM sys_resources WHERE perm_code = 'biz:rag:reindex')
LIMIT 1;

INSERT INTO rel_role_resources (role_id, resource_id, resource_type, created_by)
SELECT r.id, res.id, res.type, 0
FROM sys_role r
JOIN sys_resources res ON (
    res.route_name IN ('Biz', 'BizRag')
    OR res.perm_code IN (
      'biz:rag:page', 'biz:rag:detail', 'biz:rag:create',
      'biz:rag:update', 'biz:rag:delete', 'biz:rag:reindex'
    )
  )
WHERE r.code = 'super_admin'
  AND NOT EXISTS (
    SELECT 1 FROM rel_role_resources rr
    WHERE rr.role_id = r.id AND rr.resource_id = res.id
  );
