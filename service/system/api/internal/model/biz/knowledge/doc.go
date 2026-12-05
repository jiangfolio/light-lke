package knowledge

import "time"

const (
	StatusEnabled  int64 = 1
	StatusDisabled int64 = 0

	IndexPending int64 = 0
	IndexOK      int64 = 1
	IndexFail    int64 = 2
)

// Doc 知识库文档（隶属于某个 Base）。
type Doc struct {
	Id          uint64    `gorm:"column:id;primaryKey;autoIncrement"`
	KbId        uint64    `gorm:"column:kb_id;not null;default:0"`
	Title       string    `gorm:"column:title;size:256;not null;default:''"`
	FileId      uint64    `gorm:"column:file_id;not null;default:0"`
	Status      int64     `gorm:"column:status;not null;default:1"`
	IndexStatus int64     `gorm:"column:index_status;not null;default:0"`
	IndexError  string    `gorm:"column:index_error;size:512;not null;default:''"`
	ChunkCount  int       `gorm:"column:chunk_count;not null;default:0"`
	CreatedBy   uint64    `gorm:"column:created_by;not null;default:0"`
	UpdatedBy   uint64    `gorm:"column:updated_by;not null;default:0"`
	CreatedAt   time.Time `gorm:"column:created_at"`
	UpdatedAt   time.Time `gorm:"column:updated_at"`
}

func (Doc) TableName() string { return "biz_knowledge_doc" }
