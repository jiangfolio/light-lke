-- S3/MinIO 分片 uploadId 常超过 64 字符，加宽避免 Error 1406
ALTER TABLE sys_file_upload
  MODIFY COLUMN upload_id VARCHAR(255) NOT NULL DEFAULT '' COMMENT '存储层上传会话ID';

ALTER TABLE biz_file_upload
  MODIFY COLUMN upload_id VARCHAR(255) NOT NULL DEFAULT '' COMMENT '存储层上传会话ID';
