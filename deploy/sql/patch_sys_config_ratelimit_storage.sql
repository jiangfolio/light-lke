-- RateLimit / Storage 迁入 sys_config（幂等）
SET NAMES utf8mb4;

-- 限流（安全分组）
INSERT INTO sys_config (config_key, config_value, value_type, group_name, remark, status, created_by, updated_by)
SELECT 'ratelimit.period_seconds', '60', 'int', 'ratelimit', '公开接口限流周期（秒）', 1, 0, 0
WHERE NOT EXISTS (SELECT 1 FROM sys_config WHERE config_key = 'ratelimit.period_seconds');

INSERT INTO sys_config (config_key, config_value, value_type, group_name, remark, status, created_by, updated_by)
SELECT 'ratelimit.b.login_quota', '20', 'int', 'ratelimit', 'B端登录/发码/找回周期配额', 1, 0, 0
WHERE NOT EXISTS (SELECT 1 FROM sys_config WHERE config_key = 'ratelimit.b.login_quota');

INSERT INTO sys_config (config_key, config_value, value_type, group_name, remark, status, created_by, updated_by)
SELECT 'ratelimit.b.captcha_quota', '60', 'int', 'ratelimit', 'B端图形验证码周期配额', 1, 0, 0
WHERE NOT EXISTS (SELECT 1 FROM sys_config WHERE config_key = 'ratelimit.b.captcha_quota');

INSERT INTO sys_config (config_key, config_value, value_type, group_name, remark, status, created_by, updated_by)
SELECT 'ratelimit.b.public_key_quota', '60', 'int', 'ratelimit', 'B端公钥周期配额', 1, 0, 0
WHERE NOT EXISTS (SELECT 1 FROM sys_config WHERE config_key = 'ratelimit.b.public_key_quota');

INSERT INTO sys_config (config_key, config_value, value_type, group_name, remark, status, created_by, updated_by)
SELECT 'ratelimit.c.login_quota', '20', 'int', 'ratelimit', 'C端登录/注册/发码/找回周期配额', 1, 0, 0
WHERE NOT EXISTS (SELECT 1 FROM sys_config WHERE config_key = 'ratelimit.c.login_quota');

INSERT INTO sys_config (config_key, config_value, value_type, group_name, remark, status, created_by, updated_by)
SELECT 'ratelimit.c.captcha_quota', '60', 'int', 'ratelimit', 'C端图形验证码周期配额', 1, 0, 0
WHERE NOT EXISTS (SELECT 1 FROM sys_config WHERE config_key = 'ratelimit.c.captcha_quota');

INSERT INTO sys_config (config_key, config_value, value_type, group_name, remark, status, created_by, updated_by)
SELECT 'ratelimit.c.public_key_quota', '60', 'int', 'ratelimit', 'C端公钥周期配额', 1, 0, 0
WHERE NOT EXISTS (SELECT 1 FROM sys_config WHERE config_key = 'ratelimit.c.public_key_quota');

-- 存储运营项（非安全分组；密钥仍在 yaml/env）
INSERT INTO sys_config (config_key, config_value, value_type, group_name, remark, status, created_by, updated_by)
SELECT 'storage.provider', 'local', 'string', 'storage', '对象存储驱动：local|s3', 1, 0, 0
WHERE NOT EXISTS (SELECT 1 FROM sys_config WHERE config_key = 'storage.provider');

INSERT INTO sys_config (config_key, config_value, value_type, group_name, remark, status, created_by, updated_by)
SELECT 'storage.access_mode', 'private', 'string', 'storage', '访问模式：private|public', 1, 0, 0
WHERE NOT EXISTS (SELECT 1 FROM sys_config WHERE config_key = 'storage.access_mode');

INSERT INTO sys_config (config_key, config_value, value_type, group_name, remark, status, created_by, updated_by)
SELECT 'storage.public_base_url', '', 'string', 'storage', '公开访问基址（AccessMode=public 时必填 https）', 1, 0, 0
WHERE NOT EXISTS (SELECT 1 FROM sys_config WHERE config_key = 'storage.public_base_url');

INSERT INTO sys_config (config_key, config_value, value_type, group_name, remark, status, created_by, updated_by)
SELECT 'storage.chunk_size_bytes', '8388608', 'int', 'storage', '分片大小（字节）', 1, 0, 0
WHERE NOT EXISTS (SELECT 1 FROM sys_config WHERE config_key = 'storage.chunk_size_bytes');

INSERT INTO sys_config (config_key, config_value, value_type, group_name, remark, status, created_by, updated_by)
SELECT 'storage.max_object_bytes', '34359738368', 'int', 'storage', '单对象大小上限（字节）', 1, 0, 0
WHERE NOT EXISTS (SELECT 1 FROM sys_config WHERE config_key = 'storage.max_object_bytes');

INSERT INTO sys_config (config_key, config_value, value_type, group_name, remark, status, created_by, updated_by)
SELECT 'storage.upload_expire_seconds', '86400', 'int', 'storage', '上传会话过期（秒）', 1, 0, 0
WHERE NOT EXISTS (SELECT 1 FROM sys_config WHERE config_key = 'storage.upload_expire_seconds');

INSERT INTO sys_config (config_key, config_value, value_type, group_name, remark, status, created_by, updated_by)
SELECT 'storage.integrity.full_content_hash', 'false', 'bool', 'storage', '是否计算整文件 content SHA-256', 1, 0, 0
WHERE NOT EXISTS (SELECT 1 FROM sys_config WHERE config_key = 'storage.integrity.full_content_hash');

INSERT INTO sys_config (config_key, config_value, value_type, group_name, remark, status, created_by, updated_by)
SELECT 'storage.s3.endpoint', '', 'string', 'storage', 'S3 兼容 Endpoint', 1, 0, 0
WHERE NOT EXISTS (SELECT 1 FROM sys_config WHERE config_key = 'storage.s3.endpoint');

INSERT INTO sys_config (config_key, config_value, value_type, group_name, remark, status, created_by, updated_by)
SELECT 'storage.s3.region', 'us-east-1', 'string', 'storage', 'S3 Region', 1, 0, 0
WHERE NOT EXISTS (SELECT 1 FROM sys_config WHERE config_key = 'storage.s3.region');

INSERT INTO sys_config (config_key, config_value, value_type, group_name, remark, status, created_by, updated_by)
SELECT 'storage.s3.bucket', 'light-gozero', 'string', 'storage', 'S3 Bucket', 1, 0, 0
WHERE NOT EXISTS (SELECT 1 FROM sys_config WHERE config_key = 'storage.s3.bucket');

INSERT INTO sys_config (config_key, config_value, value_type, group_name, remark, status, created_by, updated_by)
SELECT 'storage.s3.force_path_style', 'true', 'bool', 'storage', 'S3 是否强制 path-style', 1, 0, 0
WHERE NOT EXISTS (SELECT 1 FROM sys_config WHERE config_key = 'storage.s3.force_path_style');

INSERT INTO sys_config (config_key, config_value, value_type, group_name, remark, status, created_by, updated_by)
SELECT 'storage.s3.presign_expire_seconds', '900', 'int', 'storage', 'S3 预签名过期（秒）', 1, 0, 0
WHERE NOT EXISTS (SELECT 1 FROM sys_config WHERE config_key = 'storage.s3.presign_expire_seconds');

INSERT INTO sys_config (config_key, config_value, value_type, group_name, remark, status, created_by, updated_by)
SELECT 'storage.allowed_extensions',
       'jpg,jpeg,png,gif,webp,bmp,pdf,txt,md,csv,doc,docx,xls,xlsx,ppt,pptx,zip,7z,mp3,mp4',
       'string',
       'storage',
       '允许上传的文件扩展名（逗号分隔；* 表示不限制扩展名）',
       1,
       0,
       0
WHERE NOT EXISTS (SELECT 1 FROM sys_config WHERE config_key = 'storage.allowed_extensions');

-- 存储配置菜单（页面硬编码 KEY；按钮权复用 system:config:page|update）
INSERT INTO sys_resources (parent_id, name, type, perm_code, path, component_path, redirect, route_name, icon, hidden, keep_alive, affix, sort, status, created_by, updated_by)
SELECT p.id, '存储配置', 'menu', NULL, 'storage', 'config/storage/index', '', 'SystemStorageConfig', 'cloud-server', 0, 1, 0, 9, 1, 0, 0
FROM sys_resources p
WHERE p.path = '/system' AND p.type = 'directory'
  AND NOT EXISTS (SELECT 1 FROM sys_resources WHERE component_path = 'config/storage/index' AND type = 'menu')
LIMIT 1;

INSERT INTO rel_role_resources (role_id, resource_id, resource_type, created_by)
SELECT r.id, res.id, res.type, 0
FROM sys_role r
JOIN sys_resources res ON res.component_path = 'config/storage/index' AND res.type = 'menu'
WHERE r.code = 'super_admin'
  AND NOT EXISTS (
    SELECT 1 FROM rel_role_resources rr WHERE rr.role_id = r.id AND rr.resource_id = res.id
  );
