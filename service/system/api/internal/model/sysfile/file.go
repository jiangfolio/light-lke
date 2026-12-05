package sysfile

import "time"

// SysFile 系统文件元数据（存 object_key，不存 URL）。
type SysFile struct {
	Id           uint64    `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	ObjectKey    string    `gorm:"column:object_key;size:512;not null;default:''" json:"object_key"`
	OriginalName string    `gorm:"column:original_name;size:255;not null;default:''" json:"original_name"`
	ContentType  string    `gorm:"column:content_type;size:128;not null;default:''" json:"content_type"`
	SizeBytes    uint64    `gorm:"column:size_bytes;not null;default:0" json:"size_bytes"`
	MerkleSha256 string    `gorm:"column:merkle_sha256;size:64;not null;default:''" json:"merkle_sha256"`
	ChunkCount   int       `gorm:"column:chunk_count;not null;default:0" json:"chunk_count"`
	Provider     string    `gorm:"column:provider;size:16;not null;default:''" json:"provider"`
	AccessMode   string    `gorm:"column:access_mode;size:16;not null;default:'private'" json:"access_mode"`
	BizType      string    `gorm:"column:biz_type;size:64;not null;default:''" json:"biz_type"`
	BizId        uint64    `gorm:"column:biz_id;not null;default:0" json:"biz_id"`
	CreatedBy    uint64    `gorm:"column:created_by;not null;default:0" json:"created_by"`
	UpdatedBy    uint64    `gorm:"column:updated_by;not null;default:0" json:"updated_by"`
	CreatedAt    time.Time `gorm:"column:created_at" json:"created_at"`
	UpdatedAt    time.Time `gorm:"column:updated_at" json:"updated_at"`
}

func (SysFile) TableName() string { return "sys_file" }

// 上传会话状态。
const (
	UploadStatusUploading int64 = 0
	UploadStatusCompleted int64 = 1
	UploadStatusAborted   int64 = 2
)

// SysFileUpload 系统文件上传会话（绑定所有者）。
type SysFileUpload struct {
	Id           uint64    `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	UploadId     string    `gorm:"column:upload_id;size:255;not null;default:''" json:"upload_id"`
	ObjectKey    string    `gorm:"column:object_key;size:512;not null;default:''" json:"object_key"`
	OriginalName string    `gorm:"column:original_name;size:255;not null;default:''" json:"original_name"`
	ContentType  string    `gorm:"column:content_type;size:128;not null;default:''" json:"content_type"`
	BizType      string    `gorm:"column:biz_type;size:64;not null;default:''" json:"biz_type"`
	BizId        uint64    `gorm:"column:biz_id;not null;default:0" json:"biz_id"`
	Status       int64     `gorm:"column:status;not null;default:0" json:"status"`
	ExpireAt     time.Time `gorm:"column:expire_at" json:"expire_at"`
	CreatedBy    uint64    `gorm:"column:created_by;not null;default:0" json:"created_by"`
	CreatedAt    time.Time `gorm:"column:created_at" json:"created_at"`
	UpdatedAt    time.Time `gorm:"column:updated_at" json:"updated_at"`
}

func (SysFileUpload) TableName() string { return "sys_file_upload" }
