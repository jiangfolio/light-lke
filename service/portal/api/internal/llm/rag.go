package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/cloudwego/eino/schema"
	embopenai "github.com/cloudwego/eino-ext/components/embedding/openai"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/service/portal/api/internal/config"
	"github.com/zeromicro/go-zero/core/logx"
)

// ChatRAG 基于 Eino Embedder + Milvus REST 的向量索引与检索。
// 使用 REST 而非 milvus client/v2，避免与 go-zero 的 otelgrpc 依赖冲突。
type ChatRAG struct {
	embedder   *embopenai.Embedder
	http       *http.Client
	baseURL    string
	token      string
	dbName     string
	collection string
	topK       int
	dim        int
}

// NewChatRAG 初始化；Address 为空则跳过。
func NewChatRAG(ctx context.Context, c config.Config) (*ChatRAG, error) {
	addr := strings.TrimSpace(c.Milvus.Address)
	if addr == "" {
		logx.Info("Milvus.Address 为空，跳过 RAG 初始化")
		return nil, nil
	}
	collection := strings.TrimSpace(c.Milvus.Collection)
	if collection == "" {
		collection = "portal_chat_chunks"
	}
	topK := c.Milvus.TopK
	if topK <= 0 {
		topK = 5
	}
	dim := c.Embedding.Dimension
	if dim <= 0 {
		dim = 1536
	}

	embBase := strings.TrimSpace(c.Embedding.BaseURL)
	if embBase == "" {
		embBase = strings.TrimSpace(c.LLM.BaseURL)
	}
	embKey := strings.TrimSpace(c.Embedding.APIKey)
	if embKey == "" {
		embKey = strings.TrimSpace(c.LLM.APIKey)
	}
	embModel := strings.TrimSpace(c.Embedding.Model)
	if embModel == "" {
		embModel = "text-embedding-3-small"
	}
	if embKey == "" {
		return nil, errorx.New(500, "未配置 Embedding/LLM APIKey，无法初始化 RAG")
	}

	dimPtr := dim
	emb, err := embopenai.NewEmbedder(ctx, &embopenai.EmbeddingConfig{
		APIKey:     embKey,
		BaseURL:    embBase,
		Model:      embModel,
		Dimensions: &dimPtr,
	})
	if err != nil {
		return nil, fmt.Errorf("new embedder: %w", err)
	}

	base := normalizeMilvusBase(addr)
	r := &ChatRAG{
		embedder:   emb,
		http:       &http.Client{Timeout: 60 * time.Second},
		baseURL:    base,
		dbName:     firstNonEmpty(c.Milvus.DBName, "default"),
		collection: collection,
		topK:       topK,
		dim:        dim,
	}
	if c.Milvus.Username != "" {
		// Milvus REST 常用 Bearer；无鉴权时可空
		r.token = c.Milvus.Password
	}
	if err := r.ensureCollection(ctx); err != nil {
		return nil, err
	}
	return r, nil
}

func normalizeMilvusBase(addr string) string {
	addr = strings.TrimSpace(addr)
	if strings.HasPrefix(addr, "http://") || strings.HasPrefix(addr, "https://") {
		return strings.TrimRight(addr, "/")
	}
	// 默认 REST 端口 19530 旁常见 9091；若只给 host:19530 则尝试 http://host:19530
	return "http://" + strings.TrimRight(addr, "/")
}

func firstNonEmpty(a, b string) string {
	if strings.TrimSpace(a) != "" {
		return strings.TrimSpace(a)
	}
	return b
}

type milvusResp struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

func (r *ChatRAG) doJSON(ctx context.Context, path string, body any, out *milvusResp) error {
	raw, _ := json.Marshal(body)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, r.baseURL+path, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if r.token != "" {
		req.Header.Set("Authorization", "Bearer "+r.token)
	}
	resp, err := r.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return err
	}
	if out == nil {
		out = &milvusResp{}
	}
	if err := json.Unmarshal(data, out); err != nil {
		return fmt.Errorf("milvus decode: %w body=%s", err, TruncateRunes(string(data), 200))
	}
	if out.Code != 0 && out.Code != 200 {
		return fmt.Errorf("milvus code=%d msg=%s", out.Code, out.Message)
	}
	return nil
}

func (r *ChatRAG) ensureCollection(ctx context.Context) error {
	// 1. 已存在则直接 load
	var has milvusResp
	_ = r.doJSON(ctx, "/v2/vectordb/collections/has", map[string]any{
		"dbName":         r.dbName,
		"collectionName": r.collection,
	}, &has)
	exists := false
	if len(has.Data) > 0 {
		var d struct {
			Has bool `json:"has"`
		}
		_ = json.Unmarshal(has.Data, &d)
		exists = d.Has
	}
	if !exists {
		// 2. 创建集合：id/content/user_id/session_id/file_id/message_id/file_name/vector
		err := r.doJSON(ctx, "/v2/vectordb/collections/create", map[string]any{
			"dbName":         r.dbName,
			"collectionName": r.collection,
			"schema": map[string]any{
				"autoId": false,
				"fields": []map[string]any{
					{"fieldName": "id", "dataType": "VarChar", "isPrimary": true, "elementTypeParams": map[string]any{"max_length": 128}},
					{"fieldName": "content", "dataType": "VarChar", "elementTypeParams": map[string]any{"max_length": 65535}},
					{"fieldName": "user_id", "dataType": "Int64"},
					{"fieldName": "session_id", "dataType": "Int64"},
					{"fieldName": "file_id", "dataType": "Int64"},
					{"fieldName": "message_id", "dataType": "Int64"},
					{"fieldName": "file_name", "dataType": "VarChar", "elementTypeParams": map[string]any{"max_length": 512}},
					{"fieldName": "vector", "dataType": "FloatVector", "elementTypeParams": map[string]any{"dim": r.dim}},
				},
			},
			"indexParams": []map[string]any{
				{
					"fieldName":  "vector",
					"metricType": "COSINE",
					"indexName":  "vector_idx",
					"indexType":  "AUTOINDEX",
				},
			},
		}, nil)
		if err != nil && !strings.Contains(err.Error(), "already exist") {
			return fmt.Errorf("create collection: %w", err)
		}
	}
	_ = r.doJSON(ctx, "/v2/vectordb/collections/load", map[string]any{
		"dbName":         r.dbName,
		"collectionName": r.collection,
	}, nil)
	return nil
}

// IndexChunks 分块向量化并写入 Milvus。
func (r *ChatRAG) IndexChunks(ctx context.Context, userId, sessionId, fileId, messageId uint64, fileName string, chunks []string) error {
	if r == nil || r.embedder == nil {
		return errorx.New(500, "向量库未就绪")
	}
	if len(chunks) == 0 {
		return nil
	}
	vectors, err := r.embedder.EmbedStrings(ctx, chunks)
	if err != nil {
		return fmt.Errorf("embed: %w", err)
	}
	if len(vectors) != len(chunks) {
		return fmt.Errorf("embed size mismatch")
	}
	rows := make([]map[string]any, 0, len(chunks))
	for i, chunk := range chunks {
		vec := make([]float32, len(vectors[i]))
		for j, v := range vectors[i] {
			vec[j] = float32(v)
		}
		rows = append(rows, map[string]any{
			"id":         fmt.Sprintf("u%d_s%d_f%d_m%d_c%d", userId, sessionId, fileId, messageId, i),
			"content":    TruncateRunes(chunk, 60000),
			"user_id":    int64(userId),
			"session_id": int64(sessionId),
			"file_id":    int64(fileId),
			"message_id": int64(messageId),
			"file_name":  TruncateRunes(fileName, 500),
			"vector":     vec,
		})
	}
	return r.doJSON(ctx, "/v2/vectordb/entities/upsert", map[string]any{
		"dbName":         r.dbName,
		"collectionName": r.collection,
		"data":           rows,
	}, nil)
}

// Retrieve 按 user_id 过滤召回。
func (r *ChatRAG) Retrieve(ctx context.Context, userId uint64, query string) ([]*schema.Document, error) {
	if r == nil || r.embedder == nil {
		return nil, nil
	}
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, nil
	}
	vecs, err := r.embedder.EmbedStrings(ctx, []string{query})
	if err != nil || len(vecs) == 0 {
		return nil, err
	}
	qvec := make([]float32, len(vecs[0]))
	for i, v := range vecs[0] {
		qvec[i] = float32(v)
	}
	var resp milvusResp
	err = r.doJSON(ctx, "/v2/vectordb/entities/search", map[string]any{
		"dbName":         r.dbName,
		"collectionName": r.collection,
		"data":           []any{qvec},
		"annsField":      "vector",
		"limit":          r.topK,
		"outputFields":   []string{"id", "content", "file_name", "user_id", "session_id", "file_id"},
		"filter":         fmt.Sprintf("user_id == %d", userId),
		"searchParams":   map[string]any{"metricType": "COSINE"},
	}, &resp)
	if err != nil {
		return nil, err
	}
	var hits []map[string]any
	if err := json.Unmarshal(resp.Data, &hits); err != nil {
		// 部分版本 data 为嵌套数组
		var nested [][]map[string]any
		if e2 := json.Unmarshal(resp.Data, &nested); e2 != nil {
			return nil, nil
		}
		if len(nested) > 0 {
			hits = nested[0]
		}
	}
	docs := make([]*schema.Document, 0, len(hits))
	for _, h := range hits {
		id, _ := h["id"].(string)
		content, _ := h["content"].(string)
		name, _ := h["file_name"].(string)
		docs = append(docs, &schema.Document{
			ID:      id,
			Content: content,
			MetaData: map[string]any{
				"file_name": name,
			},
		})
	}
	return docs, nil
}

// DeleteBySession 删除会话下全部向量点。
func (r *ChatRAG) DeleteBySession(ctx context.Context, userId, sessionId uint64) error {
	if r == nil {
		return nil
	}
	return r.doJSON(ctx, "/v2/vectordb/entities/delete", map[string]any{
		"dbName":         r.dbName,
		"collectionName": r.collection,
		"filter":         fmt.Sprintf("user_id == %d && session_id == %d", userId, sessionId),
	}, nil)
}

// Close 无长连接需关闭。
func (r *ChatRAG) Close(ctx context.Context) {}

// FormatRetrievedContext 拼装检索片段。
func FormatRetrievedContext(docs []*schema.Document) string {
	if len(docs) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("【知识库检索】\n")
	for i, d := range docs {
		name, _ := d.MetaData["file_name"].(string)
		if name == "" {
			name = "未知文件"
		}
		b.WriteString(fmt.Sprintf("%d. 来源：%s\n%s\n\n", i+1, name, strings.TrimSpace(d.Content)))
	}
	return strings.TrimSpace(b.String())
}
