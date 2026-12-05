package chat

import "time"

const (
	SessionStatusActive  int64 = 1
	SessionStatusDeleted int64 = 0

	RoleUser      = "user"
	RoleAssistant = "assistant"
	RoleSystem    = "system"

	IndexPending int64 = 0
	IndexOK      int64 = 1
	IndexFail    int64 = 2
)

// ChatSession 门户对话会话。
type ChatSession struct {
	Id        uint64    `gorm:"column:id;primaryKey;autoIncrement"`
	UserId    uint64    `gorm:"column:user_id;not null;default:0"`
	Title     string    `gorm:"column:title;size:128;not null;default:''"`
	Status    int64     `gorm:"column:status;not null;default:1"`
	CreatedAt time.Time `gorm:"column:created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at"`
}

func (ChatSession) TableName() string { return "biz_chat_session" }

// ChatMessage 门户对话消息。
type ChatMessage struct {
	Id        uint64    `gorm:"column:id;primaryKey;autoIncrement"`
	SessionId uint64    `gorm:"column:session_id;not null;default:0"`
	UserId    uint64    `gorm:"column:user_id;not null;default:0"`
	Role      string    `gorm:"column:role;size:16;not null;default:''"`
	Content   string    `gorm:"column:content;type:mediumtext;not null"`
	// Citations 为 JSON 列：无引用时必须为 nil（写 NULL），禁止空字符串
	Citations *string   `gorm:"column:citations;type:json" json:"citations"`
	CreatedAt time.Time `gorm:"column:created_at"`
}

func (ChatMessage) TableName() string { return "biz_chat_message" }

// ChatMessageFile 消息与 biz_file 关联及索引状态。
type ChatMessageFile struct {
	Id          uint64    `gorm:"column:id;primaryKey;autoIncrement"`
	MessageId   uint64    `gorm:"column:message_id;not null;default:0"`
	SessionId   uint64    `gorm:"column:session_id;not null;default:0"`
	FileId      uint64    `gorm:"column:file_id;not null;default:0"`
	Sort        int       `gorm:"column:sort;not null;default:0"`
	IndexStatus int64     `gorm:"column:index_status;not null;default:0"`
	IndexError  string    `gorm:"column:index_error;size:512;not null;default:''"`
	ChunkCount  int       `gorm:"column:chunk_count;not null;default:0"`
	CreatedAt   time.Time `gorm:"column:created_at"`
	UpdatedAt   time.Time `gorm:"column:updated_at"`
}

func (ChatMessageFile) TableName() string { return "biz_chat_message_file" }
