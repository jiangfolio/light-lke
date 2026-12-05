package llm

import (
	"context"

	"github.com/jiangbyte/light-gozero/common/rag"
	"github.com/jiangbyte/light-gozero/service/portal/api/internal/config"
)

// ChatRAG 门户侧向量客户端薄封装。
type ChatRAG = rag.Client

// NewChatRAG 从 portal 配置初始化；Address 空则 nil。
func NewChatRAG(ctx context.Context, c config.Config) (*rag.Client, error) {
	embBase := c.Embedding.BaseURL
	if embBase == "" {
		embBase = c.LLM.BaseURL
	}
	embKey := c.Embedding.APIKey
	if embKey == "" {
		embKey = c.LLM.APIKey
	}
	return rag.New(ctx, rag.Config{
		EmbeddingBaseURL: embBase,
		EmbeddingAPIKey:  embKey,
		EmbeddingModel:   c.Embedding.Model,
		Dimension:        c.Embedding.Dimension,
		MilvusAddress:    c.Milvus.Address,
		MilvusUsername:   c.Milvus.Username,
		MilvusPassword:   c.Milvus.Password,
		MilvusDBName:     c.Milvus.DBName,
		MilvusCollection: c.Milvus.Collection,
		TopK:             c.Milvus.TopK,
	})
}
