package appcfg

// 配置键与默认值（库无行或停用时回退）。
const (
	KeyTokenTTLSeconds           = "auth.token_ttl_seconds"
	KeyIdleTimeoutSeconds        = "auth.idle_timeout_seconds"
	KeyMaxConcurrentSessions     = "auth.max_concurrent_sessions"
	KeyMaxFailAttempts           = "auth.max_fail_attempts"
	KeyLockMinutes               = "auth.lock_minutes"
	KeyPasswordMinLen            = "auth.password_min_len"
	KeyPasswordComplexityEnabled = "auth.password_complexity_enabled"
	KeyPasswordExpireDays        = "auth.password_expire_days"
	KeyPasswordHistoryCount      = "auth.password_history_count"
	KeySessionBindIP             = "auth.session_bind_ip"
	KeySessionBindUA             = "auth.session_bind_ua"
	KeyCaptchaTTLSeconds         = "captcha.ttl_seconds"
	KeyCaptchaLength             = "captcha.length"
	KeyOtpEmailTTLSeconds        = "otp.email_ttl_seconds"
	KeyOtpEmailLength            = "otp.email_length"
	KeyOtpSendIntervalSeconds    = "otp.send_interval_seconds"
	KeyAuditReadEnabled          = "audit.read_enabled"

	KeyRateLimitPeriodSeconds   = "ratelimit.period_seconds"
	KeyRateLimitBLoginQuota     = "ratelimit.b.login_quota"
	KeyRateLimitBCaptchaQuota   = "ratelimit.b.captcha_quota"
	KeyRateLimitBPublicKeyQuota = "ratelimit.b.public_key_quota"
	KeyRateLimitCLoginQuota     = "ratelimit.c.login_quota"
	KeyRateLimitCCaptchaQuota   = "ratelimit.c.captcha_quota"
	KeyRateLimitCPublicKeyQuota = "ratelimit.c.public_key_quota"

	KeyStorageProvider               = "storage.provider"
	KeyStorageAccessMode             = "storage.access_mode"
	KeyStoragePublicBaseURL          = "storage.public_base_url"
	KeyStorageChunkSizeBytes         = "storage.chunk_size_bytes"
	KeyStorageMaxObjectBytes         = "storage.max_object_bytes"
	KeyStorageUploadExpireSeconds    = "storage.upload_expire_seconds"
	KeyStorageIntegrityFullHash      = "storage.integrity.full_content_hash"
	KeyStorageLocalRoot              = "storage.local.root"
	KeyStorageS3Endpoint             = "storage.s3.endpoint"
	KeyStorageS3Region               = "storage.s3.region"
	KeyStorageS3Bucket               = "storage.s3.bucket"
	KeyStorageS3AccessKey            = "storage.s3.access_key"
	KeyStorageS3SecretKey            = "storage.s3.secret_key"
	KeyStorageS3ForcePathStyle       = "storage.s3.force_path_style"
	KeyStorageS3PresignExpireSeconds = "storage.s3.presign_expire_seconds"
	// 允许上传的扩展名，逗号分隔；空则回退默认白名单；* 表示不限制扩展名
	KeyStorageAllowedExtensions = "storage.allowed_extensions"
)

const (
	DefaultTokenTTLSeconds           = 86400
	DefaultIdleTimeoutSeconds        = 1800
	DefaultMaxConcurrentSessions     = 5
	DefaultMaxFailAttempts           = 5
	DefaultLockMinutes               = 30
	DefaultPasswordMinLen            = 8
	DefaultPasswordComplexityEnabled = true
	DefaultPasswordExpireDays        = 90
	DefaultPasswordHistoryCount      = 5
	DefaultSessionBindIP             = true
	DefaultSessionBindUA             = false
	DefaultCaptchaTTLSeconds         = 120
	DefaultCaptchaLength             = 4
	DefaultOtpEmailTTLSeconds        = 300
	DefaultOtpEmailLength            = 6
	DefaultOtpSendIntervalSeconds    = 60
	DefaultAuditReadEnabled          = true

	DefaultRateLimitPeriodSeconds  = 60
	DefaultRateLimitLoginQuota     = 20
	DefaultRateLimitCaptchaQuota   = 60
	DefaultRateLimitPublicKeyQuota = 60

	DefaultStorageProvider            = "local"
	DefaultStorageAccessMode          = "private"
	DefaultStorageChunkSizeBytes      = 8388608
	DefaultStorageMaxObjectBytes      = 34359738368
	DefaultStorageUploadExpireSeconds = 86400
	DefaultStorageIntegrityFullHash   = false
	DefaultStorageLocalRoot           = "./data/storage"
	DefaultStorageS3Region            = "us-east-1"
	DefaultStorageS3Bucket            = "light-gozero"
	DefaultStorageS3ForcePathStyle    = true
	DefaultStorageS3PresignExpireSec  = 900
	DefaultStorageAllowedExtensions   = "jpg,jpeg,png,gif,webp,bmp,pdf,txt,md,csv,doc,docx,xls,xlsx,ppt,pptx,zip,7z,mp3,mp4"
)

// PublicKeys 前端公开接口允许返回的配置键（硬编码白名单）。
var PublicKeys = []string{
	KeyPasswordMinLen,
	KeyPasswordComplexityEnabled,
	KeyPasswordExpireDays,
	KeyCaptchaLength,
	KeyIdleTimeoutSeconds,
	KeyOtpEmailLength,
}
