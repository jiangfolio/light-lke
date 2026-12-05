-- 增量：门户对话会话 / 消息 / 附件关联；聊天环境默认对象存储改为 s3
USE light_gozero;

CREATE TABLE IF NOT EXISTS biz_chat_session (
    id          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    user_id     BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '门户用户ID',
    title       VARCHAR(128)    NOT NULL DEFAULT '' COMMENT '会话标题',
    status      TINYINT         NOT NULL DEFAULT 1 COMMENT '1正常 0已删除',
    created_at  DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    updated_at  DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
    PRIMARY KEY (id),
    KEY idx_biz_chat_session_user_updated (user_id, updated_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='门户对话会话';

CREATE TABLE IF NOT EXISTS biz_chat_message (
    id          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    session_id  BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '会话ID',
    user_id     BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '门户用户ID',
    role        VARCHAR(16)     NOT NULL DEFAULT '' COMMENT 'user/assistant/system',
    content     MEDIUMTEXT      NOT NULL COMMENT '消息文本',
    created_at  DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    PRIMARY KEY (id),
    KEY idx_biz_chat_message_session_id (session_id, id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='门户对话消息';

CREATE TABLE IF NOT EXISTS biz_chat_message_file (
    id           BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    message_id   BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '消息ID',
    session_id   BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '会话ID',
    file_id      BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT 'biz_file.id',
    sort         INT             NOT NULL DEFAULT 0 COMMENT '排序',
    index_status TINYINT         NOT NULL DEFAULT 0 COMMENT '0待处理 1成功 2失败',
    index_error  VARCHAR(512)    NOT NULL DEFAULT '' COMMENT '索引失败原因',
    chunk_count  INT             NOT NULL DEFAULT 0 COMMENT '向量分块数',
    created_at   DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    updated_at   DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
    PRIMARY KEY (id),
    UNIQUE KEY uk_biz_chat_msg_file (message_id, file_id),
    KEY idx_biz_chat_msg_file_message (message_id),
    KEY idx_biz_chat_msg_file_session (session_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='门户对话消息附件关联';

-- 聊天/RAG 联调默认走 S3（MinIO 兼容）；本地可改回 local
UPDATE sys_config
SET config_value = 's3',
    remark = '对象存储驱动：local|s3（聊天/RAG 默认 s3）',
    updated_at = CURRENT_TIMESTAMP(3)
WHERE config_key = 'storage.provider';
