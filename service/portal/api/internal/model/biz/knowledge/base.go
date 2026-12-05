package knowledge

import "time"

// Base 知识库（库）；portal 侧只读。
type Base struct {
	Id          uint64    `gorm:"column:id;primaryKey;autoIncrement"`
	Name        string    `gorm:"column:name;size:128;not null;default:''"`
	Description string    `gorm:"column:description;size:512;not null;default:''"`
	Status      int64     `gorm:"column:status;not null;default:1"`
	CreatedBy   uint64    `gorm:"column:created_by;not null;default:0"`
	UpdatedBy   uint64    `gorm:"column:updated_by;not null;default:0"`
	CreatedAt   time.Time `gorm:"column:created_at"`
	UpdatedAt   time.Time `gorm:"column:updated_at"`
}

func (Base) TableName() string { return "biz_knowledge_base" }
