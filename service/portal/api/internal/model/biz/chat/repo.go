package chat

import (
	"context"
	"time"

	"github.com/jiangbyte/light-gozero/common/batchutil"
	"gorm.io/gorm"
)

// Repo 门户对话仓储。
type Repo struct {
	db *gorm.DB
}

func NewRepo(db *gorm.DB) *Repo { return &Repo{db: db} }

func (r *Repo) withCtx(ctx context.Context) *gorm.DB { return r.db.WithContext(ctx) }

func sessionSelect() []string {
	return []string{"id", "user_id", "title", "status", "created_at", "updated_at"}
}

func messageSelect() []string {
	return []string{"id", "session_id", "user_id", "role", "content", "citations", "created_at"}
}

func messageFileSelect() []string {
	return []string{
		"id", "message_id", "session_id", "file_id", "sort",
		"index_status", "index_error", "chunk_count", "created_at", "updated_at",
	}
}

// CreateSession 创建会话。
func (r *Repo) CreateSession(ctx context.Context, row *ChatSession) error {
	return r.withCtx(ctx).Create(row).Error
}

// FindSessionById 按主键查会话。
func (r *Repo) FindSessionById(ctx context.Context, id uint64) (*ChatSession, error) {
	var row ChatSession
	err := r.withCtx(ctx).Select(sessionSelect()).Where("id = ?", id).First(&row).Error
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// PageSessions 按用户分页列出会话（仅未删除）。
func (r *Repo) PageSessions(ctx context.Context, userId uint64, offset, limit int) ([]ChatSession, int64, error) {
	q := r.withCtx(ctx).Model(&ChatSession{}).Where("user_id = ? AND status = ?", userId, SessionStatusActive)
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []ChatSession
	err := q.Select(sessionSelect()).Order("updated_at DESC, id DESC").Offset(offset).Limit(limit).Find(&rows).Error
	return rows, total, err
}

// UpdateSessionTitle 更新标题并刷新 updated_at。
func (r *Repo) UpdateSessionTitle(ctx context.Context, id, userId uint64, title string) error {
	res := r.withCtx(ctx).Model(&ChatSession{}).
		Where("id = ? AND user_id = ? AND status = ?", id, userId, SessionStatusActive).
		Updates(map[string]any{"title": title, "updated_at": time.Now()})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// SoftDeleteSession 软删会话。
func (r *Repo) SoftDeleteSession(ctx context.Context, id, userId uint64) error {
	res := r.withCtx(ctx).Model(&ChatSession{}).
		Where("id = ? AND user_id = ? AND status = ?", id, userId, SessionStatusActive).
		Updates(map[string]any{"status": SessionStatusDeleted, "updated_at": time.Now()})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// TouchSession 刷新会话 updated_at。
func (r *Repo) TouchSession(ctx context.Context, id uint64) error {
	return r.withCtx(ctx).Model(&ChatSession{}).
		Where("id = ?", id).
		Update("updated_at", time.Now()).Error
}

// CreateMessage 写入一条消息。
func (r *Repo) CreateMessage(ctx context.Context, row *ChatMessage) error {
	return r.withCtx(ctx).Create(row).Error
}

// FindMessageById 按主键查消息。
func (r *Repo) FindMessageById(ctx context.Context, id uint64) (*ChatMessage, error) {
	var row ChatMessage
	err := r.withCtx(ctx).Select(messageSelect()).Where("id = ?", id).First(&row).Error
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// DeleteMessagesAfter 删除会话中 id 严格大于 fromId 的消息及其附件关联（重新生成时裁掉旧助手及后续轮次）。
func (r *Repo) DeleteMessagesAfter(ctx context.Context, sessionId, fromId uint64) error {
	// 1. 查出待删消息 ID（显式列，避免 SELECT *）
	var ids []uint64
	if err := r.withCtx(ctx).Model(&ChatMessage{}).
		Where("session_id = ? AND id > ?", sessionId, fromId).
		Pluck("id", &ids).Error; err != nil {
		return err
	}
	if len(ids) == 0 {
		return nil
	}
	// 2. 先删附件关联，再删消息本体
	for _, batch := range batchutil.Chunk(ids, batchutil.InSize) {
		if err := r.withCtx(ctx).Where("message_id IN ?", batch).Delete(&ChatMessageFile{}).Error; err != nil {
			return err
		}
		if err := r.withCtx(ctx).Where("id IN ?", batch).Delete(&ChatMessage{}).Error; err != nil {
			return err
		}
	}
	return nil
}

// PageMessages 按会话分页拉消息（时间正序）。
func (r *Repo) PageMessages(ctx context.Context, sessionId uint64, offset, limit int) ([]ChatMessage, int64, error) {
	q := r.withCtx(ctx).Model(&ChatMessage{}).Where("session_id = ?", sessionId)
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []ChatMessage
	err := q.Select(messageSelect()).Order("id ASC").Offset(offset).Limit(limit).Find(&rows).Error
	return rows, total, err
}

// ListRecentMessages 取最近 N 条（按 id 升序返回，便于拼上下文）。
func (r *Repo) ListRecentMessages(ctx context.Context, sessionId uint64, limit int) ([]ChatMessage, error) {
	if limit <= 0 {
		return nil, nil
	}
	var rows []ChatMessage
	err := r.withCtx(ctx).Select(messageSelect()).
		Where("session_id = ?", sessionId).
		Order("id DESC").Limit(limit).Find(&rows).Error
	if err != nil {
		return nil, err
	}
	// 反转为时间正序
	for i, j := 0, len(rows)-1; i < j; i, j = i+1, j-1 {
		rows[i], rows[j] = rows[j], rows[i]
	}
	return rows, nil
}

// CreateMessageFiles 批量写入消息附件关联。
func (r *Repo) CreateMessageFiles(ctx context.Context, rows []ChatMessageFile) error {
	if len(rows) == 0 {
		return nil
	}
	return r.withCtx(ctx).Create(&rows).Error
}

// ListMessageFilesByMessageIds 按消息 ID 批量查附件关联。
func (r *Repo) ListMessageFilesByMessageIds(ctx context.Context, messageIds []uint64) ([]ChatMessageFile, error) {
	if len(messageIds) == 0 {
		return nil, nil
	}
	var out []ChatMessageFile
	for _, batch := range batchutil.Chunk(messageIds, batchutil.InSize) {
		var rows []ChatMessageFile
		if err := r.withCtx(ctx).Select(messageFileSelect()).
			Where("message_id IN ?", batch).
			Order("sort ASC, id ASC").
			Find(&rows).Error; err != nil {
			return nil, err
		}
		out = append(out, rows...)
	}
	return out, nil
}

// ListMessageFilesBySession 列出会话下全部附件关联。
func (r *Repo) ListMessageFilesBySession(ctx context.Context, sessionId uint64) ([]ChatMessageFile, error) {
	var rows []ChatMessageFile
	err := r.withCtx(ctx).Select(messageFileSelect()).
		Where("session_id = ?", sessionId).
		Order("id ASC").Find(&rows).Error
	return rows, err
}

// UpdateMessageFileIndex 更新附件索引状态。
func (r *Repo) UpdateMessageFileIndex(ctx context.Context, id uint64, status int64, errMsg string, chunkCount int) error {
	return r.withCtx(ctx).Model(&ChatMessageFile{}).
		Where("id = ?", id).
		Updates(map[string]any{
			"index_status": status,
			"index_error":  errMsg,
			"chunk_count":  chunkCount,
			"updated_at":   time.Now(),
		}).Error
}

// DB 暴露底层库用于短事务。
func (r *Repo) DB() *gorm.DB { return r.db }
