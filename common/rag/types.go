package rag

import "strings"

const (
	ScopeKB      = "kb"
	ScopeSession = "session"
)

// Config 向量客户端配置（portal / system 共用）。
type Config struct {
	EmbeddingBaseURL string
	EmbeddingAPIKey  string
	EmbeddingModel   string
	Dimension        int

	MilvusAddress    string
	MilvusUsername   string
	MilvusPassword   string
	MilvusDBName     string
	MilvusCollection string
	TopK             int
	// MinScore COSINE 相似度下限；低于此分的命中丢弃，避免小库 TopK 乱引用。
	MinScore float64
}

// DefaultMinScore 默认召回分数阈值（实测：相关约 ≥0.62，噪声约 ≤0.48）。
const DefaultMinScore = 0.55

// IndexMeta 写入向量时的业务元数据。
type IndexMeta struct {
	Scope     string
	UserID    uint64
	SessionID uint64
	KbID      uint64
	DocID     uint64
	FileID    uint64
	MessageID uint64
	FileName  string
	KbName    string
}

// ChunkRow 向量库中的文本分块（管理端详情用）。
type ChunkRow struct {
	ID       string `json:"id"`
	Index    int    `json:"index"`
	Content  string `json:"content"`
	FileName string `json:"file_name"`
	KbID     string `json:"kb_id"`
	DocID    string `json:"doc_id"`
	FileID   string `json:"file_id"`
}

// Citation 检索命中，供 SSE / 落库 / 管理端展示。
type Citation struct {
	ID        string  `json:"id"`
	Ref       string  `json:"ref"`
	Scope     string  `json:"scope"`
	KbID      string  `json:"kb_id,omitempty"`
	KbName    string  `json:"kb_name,omitempty"`
	DocID     string  `json:"doc_id"`
	FileID    string  `json:"file_id"`
	FileName  string  `json:"file_name"`
	SessionID string  `json:"session_id,omitempty"`
	Snippet   string  `json:"snippet"`
	Score     float64 `json:"score"`
}

// FormatRetrievedContext 拼装带 [n] 编号的检索上下文。
func FormatRetrievedContext(cites []Citation) string {
	if len(cites) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("【知识库检索】\n")
	for _, c := range cites {
		label := "知识库"
		if c.Scope == ScopeSession {
			label = "本会话附件"
		}
		name := c.FileName
		if name == "" {
			name = "未知文件"
		}
		b.WriteString(c.Ref)
		b.WriteString(" ")
		b.WriteString(label)
		if c.KbName != "" && c.Scope == ScopeKB {
			b.WriteString(" · ")
			b.WriteString(c.KbName)
		}
		b.WriteString(" · ")
		b.WriteString(name)
		b.WriteByte('\n')
		b.WriteString(strings.TrimSpace(c.Snippet))
		b.WriteString("\n\n")
	}
	return strings.TrimSpace(b.String())
}
