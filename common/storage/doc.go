// Package storage 提供可切换的对象存储抽象：local 分片网盘与 S3 兼容预签名直传。
//
// # 配置切换
//
// 运营项与密钥（Provider/AccessMode/Local.Root/S3 AK·SK 等）均来自 sys_config，经 Manager 热更新；
// yaml 仅保留 AllowInsecurePublicURL 本地调试开关。
// 默认 AccessMode=private。AccessMode=public 时必须配置 https 的 PublicBaseURL
// （可用 AllowInsecurePublicURL 仅供本地调试）。
// local 预签名密钥 SignSecret / APIPrefix 由进程注入（如 Auth/JWT secret），不进运营配置。
//
// # 上传语义（Store 同形）
//
//	Initiate → PreparePart →（客户端 PUT UploadURL）→ ListParts → Complete / Abort
//
// HTTP 对前端统一为：init → part_url → PUT upload_url（无登录态）→ complete(parts 含 etag)。
// local：PreparePart 返回同域 HMAC 签名 PUT；服务端 PutPart 收流校验 SHA-256，响应 ETag=sha256。
// s3：PreparePart 返回 AWS 预签名 URL；PutPart 返回 ErrDirectUploadOnly；complete 需各 part etag。
// 业务层禁止按 ServerPutPart / provider==local 分支 URL；只按 AccessMode 读、按 PreparePart 写。
//
// # AccessMode 四象限（读 / 写分片）
//
//	private + local：PresignGet（HMAC GET）/ PreparePart（HMAC PUT）
//	private + s3：PresignGet（AWS 预签名 GET）/ PreparePart（AWS UploadPart 预签名）
//	public + local：PublicURL 稳定直链（/file/public?key=）/ PreparePart（HMAC PUT）
//	public + s3：PublicURL（CDN/桶公网域）/ PreparePart；Initiate 带对象 ACL public-read
//	  （BucketOwnerEnforced 时需改用桶策略，不能依赖 ACL）
//
// public 读永不走预签名；private 读永不返回无签名永久链接。
//
// # 完整性
//
// 分片强制 SHA-256；整文件 Merkle = SHA256(canonical(chunkSize, count, leaves))。
// FullContentHash 默认关闭；开启时仅 local 合并流顺便计算 content SHA-256。
//
// # 后续 file 模块契约（本包不实现 HTTP）
//
// API：
//
//	POST /file/upload/init
//	GET  /file/upload/parts
//	POST /file/upload/part/url
//	PUT  /file/upload/part          // 验签后收流；MaxBytes=ChunkSize+margin
//	POST /file/upload/complete
//	POST /file/upload/abort
//	GET  /file/download/url         // 需登录；返回 PresignGet 或 PublicURL
//	GET  /file/download             // 验签后流式；无 Auth
//	GET  /file/public               // 稳定公开直链入口，无 TTL 参数
//
// 表草案：file_object（owner, merkle, visibility, ...）、file_upload、file_upload_part。
// 会话须绑定 created_by；Part/Complete/Abort 校验所有者；按 user/IP 限流。
//
// # 运维检查清单
//
//   - S3 private：Block Public Access；IAM 最小权限。
//   - S3 public：建议仅 public/* 前缀匿名 Get；写仍鉴权；ACL 或桶策略二选一。
//   - local：Root 目录 0700/文件 0600；禁止静态 alias 到 Root。
//   - 预签名 URL 与 Secret 禁止打 info 日志。
//   - GCExpired 由调用方定时触发，本包不自启 goroutine。
package storage
