package rag

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	embopenai "github.com/cloudwego/eino-ext/components/embedding/openai"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/ragdoc"
	"github.com/zeromicro/go-zero/core/logx"
)

// Client Milvus REST + OpenAI 兼容 Embedder。
type Client struct {
	embedder   *embopenai.Embedder
	http       *http.Client
	baseURL    string
	token      string
	dbName     string
	collection string
	topK       int
	minScore   float64
	dim        int
}

// New 初始化；Address 为空则返回 (nil, nil)。
func New(ctx context.Context, c Config) (*Client, error) {
	addr := strings.TrimSpace(c.MilvusAddress)
	if addr == "" {
		logx.Info("Milvus.Address 为空，跳过 RAG 初始化")
		return nil, nil
	}
	collection := strings.TrimSpace(c.MilvusCollection)
	if collection == "" {
		collection = "portal_rag_chunks"
	}
	topK := c.TopK
	if topK <= 0 {
		topK = 5
	}
	minScore := c.MinScore
	if minScore <= 0 {
		minScore = DefaultMinScore
	}
	dim := c.Dimension
	if dim <= 0 {
		dim = 1024
	}
	embBase := strings.TrimSpace(c.EmbeddingBaseURL)
	embKey := strings.TrimSpace(c.EmbeddingAPIKey)
	embModel := strings.TrimSpace(c.EmbeddingModel)
	if embModel == "" {
		embModel = "text-embedding-v3"
	}
	if embKey == "" {
		return nil, errorx.New(500, "未配置 Embedding APIKey，无法初始化 RAG")
	}
	if embBase == "" {
		return nil, errorx.New(500, "未配置 Embedding BaseURL，无法初始化 RAG")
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

	cli := &Client{
		embedder:   emb,
		http:       &http.Client{Timeout: 180 * time.Second},
		baseURL:    normalizeMilvusBase(addr),
		dbName:     firstNonEmpty(c.MilvusDBName, "default"),
		collection: collection,
		topK:       topK,
		minScore:   minScore,
		dim:        dim,
	}
	// Milvus REST：Authorization: Bearer <username>:<password>
	user := strings.TrimSpace(c.MilvusUsername)
	pass := strings.TrimSpace(c.MilvusPassword)
	if user != "" {
		cli.token = user + ":" + pass
	}
	if err := cli.ensureCollection(ctx); err != nil {
		return nil, err
	}
	return cli, nil
}

func normalizeMilvusBase(addr string) string {
	addr = strings.TrimSpace(addr)
	if strings.HasPrefix(addr, "http://") || strings.HasPrefix(addr, "https://") {
		return strings.TrimRight(addr, "/")
	}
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

func (c *Client) doJSON(ctx context.Context, path string, body any, out *milvusResp) error {
	raw, _ := json.Marshal(body)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	resp, err := c.http.Do(req)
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
		return fmt.Errorf("milvus decode: %w body=%s", err, ragdoc.TruncateRunes(string(data), 200))
	}
	if out.Code != 0 && out.Code != 200 {
		return fmt.Errorf("milvus code=%d msg=%s", out.Code, out.Message)
	}
	return nil
}

func (c *Client) ensureCollection(ctx context.Context) error {
	// 1. 已存在则 load
	var has milvusResp
	_ = c.doJSON(ctx, "/v2/vectordb/collections/has", map[string]any{
		"dbName":         c.dbName,
		"collectionName": c.collection,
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
		// 2. 创建含 scope/kb_id/doc_id 的集合
		err := c.doJSON(ctx, "/v2/vectordb/collections/create", map[string]any{
			"dbName":         c.dbName,
			"collectionName": c.collection,
			"schema": map[string]any{
				"autoId": false,
				"fields": []map[string]any{
					{"fieldName": "id", "dataType": "VarChar", "isPrimary": true, "elementTypeParams": map[string]any{"max_length": 128}},
					{"fieldName": "content", "dataType": "VarChar", "elementTypeParams": map[string]any{"max_length": 65535}},
					{"fieldName": "scope", "dataType": "VarChar", "elementTypeParams": map[string]any{"max_length": 16}},
					{"fieldName": "user_id", "dataType": "Int64"},
					{"fieldName": "session_id", "dataType": "Int64"},
					{"fieldName": "kb_id", "dataType": "Int64"},
					{"fieldName": "doc_id", "dataType": "Int64"},
					{"fieldName": "file_id", "dataType": "Int64"},
					{"fieldName": "message_id", "dataType": "Int64"},
					{"fieldName": "kb_name", "dataType": "VarChar", "elementTypeParams": map[string]any{"max_length": 256}},
					{"fieldName": "file_name", "dataType": "VarChar", "elementTypeParams": map[string]any{"max_length": 512}},
					{"fieldName": "vector", "dataType": "FloatVector", "elementTypeParams": map[string]any{"dim": c.dim}},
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
	_ = c.doJSON(ctx, "/v2/vectordb/collections/load", map[string]any{
		"dbName":         c.dbName,
		"collectionName": c.collection,
	}, nil)
	return nil
}

const embedBatchSize = 10 // 百炼 embedding 单次输入上限（v3/v4 常见为 10）

// IndexChunks 分块向量化并写入；按批 embed + upsert，避免超限与超时。
func (c *Client) IndexChunks(ctx context.Context, meta IndexMeta, chunks []string) error {
	if c == nil || c.embedder == nil {
		return errorx.New(500, "向量库未就绪")
	}
	if len(chunks) == 0 {
		// 会话图片等无可索引文本时由调用方跳过；知识库 reindex 会在上层拦截空分块
		return nil
	}
	scope := meta.Scope
	if scope == "" {
		scope = ScopeSession
	}
	for start := 0; start < len(chunks); start += embedBatchSize {
		end := start + embedBatchSize
		if end > len(chunks) {
			end = len(chunks)
		}
		part := chunks[start:end]
		// 1. 本批向量化
		vectors, err := c.embedder.EmbedStrings(ctx, part)
		if err != nil {
			return fmt.Errorf("embed batch[%d:%d]: %w", start, end, err)
		}
		if len(vectors) != len(part) {
			return fmt.Errorf("embed size mismatch batch[%d:%d]", start, end)
		}
		// 2. 组装行并 upsert
		rows := make([]map[string]any, 0, len(part))
		for i, chunk := range part {
			vec := make([]float32, len(vectors[i]))
			for j, v := range vectors[i] {
				vec[j] = float32(v)
			}
			idx := start + i
			id := fmt.Sprintf("%s_d%d_s%d_f%d_m%d_c%d", scope, meta.DocID, meta.SessionID, meta.FileID, meta.MessageID, idx)
			rows = append(rows, map[string]any{
				"id":         id,
				"content":    ragdoc.TruncateRunes(chunk, 60000),
				"scope":      scope,
				"user_id":    int64(meta.UserID),
				"session_id": int64(meta.SessionID),
				"kb_id":      int64(meta.KbID),
				"doc_id":     int64(meta.DocID),
				"file_id":    int64(meta.FileID),
				"message_id": int64(meta.MessageID),
				"kb_name":    ragdoc.TruncateRunes(meta.KbName, 200),
				"file_name":  ragdoc.TruncateRunes(meta.FileName, 500),
				"vector":     vec,
			})
		}
		if err := c.doJSON(ctx, "/v2/vectordb/entities/upsert", map[string]any{
			"dbName":         c.dbName,
			"collectionName": c.collection,
			"data":           rows,
		}, nil); err != nil {
			return fmt.Errorf("milvus upsert batch[%d:%d]: %w", start, end, err)
		}
	}
	return nil
}

// RetrieveKB 召回主知识库。
func (c *Client) RetrieveKB(ctx context.Context, query string) ([]Citation, error) {
	return c.search(ctx, query, fmt.Sprintf(`scope == "%s"`, ScopeKB))
}

// RetrieveSession 召回本会话附件向量。
func (c *Client) RetrieveSession(ctx context.Context, sessionID uint64, query string) ([]Citation, error) {
	if sessionID == 0 {
		return nil, nil
	}
	filter := fmt.Sprintf(`scope == "%s" && session_id == %d`, ScopeSession, sessionID)
	return c.search(ctx, query, filter)
}

// RetrieveMerged 主库 + 会话，按 score 合并去重，丢弃低于 MinScore 的命中后再取 TopK。
func (c *Client) RetrieveMerged(ctx context.Context, sessionID uint64, query string) ([]Citation, error) {
	kb, err := c.RetrieveKB(ctx, query)
	if err != nil {
		return nil, err
	}
	sess, err := c.RetrieveSession(ctx, sessionID, query)
	if err != nil {
		return nil, err
	}
	merged := append(kb, sess...)
	sort.Slice(merged, func(i, j int) bool { return merged[i].Score > merged[j].Score })
	minScore := DefaultMinScore
	if c != nil && c.minScore > 0 {
		minScore = c.minScore
	}
	seen := map[string]struct{}{}
	out := make([]Citation, 0, c.topK)
	for _, hit := range merged {
		// 1. 分数门槛：小库时 TopK 也会灌入弱相关噪声
		if hit.Score < minScore {
			continue
		}
		if _, ok := seen[hit.ID]; ok {
			continue
		}
		seen[hit.ID] = struct{}{}
		out = append(out, hit)
		if len(out) >= c.topK {
			break
		}
	}
	for i := range out {
		out[i].Ref = fmt.Sprintf("[%d]", i+1)
	}
	return out, nil
}

func (c *Client) search(ctx context.Context, query, filter string) ([]Citation, error) {
	if c == nil || c.embedder == nil {
		return nil, nil
	}
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, nil
	}
	vecs, err := c.embedder.EmbedStrings(ctx, []string{query})
	if err != nil || len(vecs) == 0 {
		return nil, err
	}
	qvec := make([]float32, len(vecs[0]))
	for i, v := range vecs[0] {
		qvec[i] = float32(v)
	}
	var resp milvusResp
	err = c.doJSON(ctx, "/v2/vectordb/entities/search", map[string]any{
		"dbName":         c.dbName,
		"collectionName": c.collection,
		"data":           []any{qvec},
		"annsField":      "vector",
		"limit":          c.topK,
		"outputFields":   []string{"id", "content", "file_name", "kb_name", "scope", "user_id", "session_id", "file_id", "doc_id", "kb_id"},
		"filter":         filter,
		"searchParams":   map[string]any{"metricType": "COSINE"},
	}, &resp)
	if err != nil {
		return nil, err
	}
	hits := parseHits(resp.Data)
	out := make([]Citation, 0, len(hits))
	for _, h := range hits {
		id, _ := h["id"].(string)
		content, _ := h["content"].(string)
		name, _ := h["file_name"].(string)
		kbName, _ := h["kb_name"].(string)
		scope, _ := h["scope"].(string)
		score := asFloat(h["distance"])
		if score == 0 {
			score = asFloat(h["score"])
		}
		out = append(out, Citation{
			ID:        id,
			Scope:     scope,
			KbID:      formatUint(asUint64(h["kb_id"])),
			KbName:    kbName,
			DocID:     formatUint(asUint64(h["doc_id"])),
			FileID:    formatUint(asUint64(h["file_id"])),
			FileName:  name,
			SessionID: formatUint(asUint64(h["session_id"])),
			Snippet:   ragdoc.TruncateRunes(strings.TrimSpace(content), 800),
			Score:     score,
		})
	}
	return out, nil
}

func parseHits(raw json.RawMessage) []map[string]any {
	var hits []map[string]any
	if err := json.Unmarshal(raw, &hits); err == nil {
		return hits
	}
	var nested [][]map[string]any
	if err := json.Unmarshal(raw, &nested); err == nil && len(nested) > 0 {
		return nested[0]
	}
	return nil
}

func asFloat(v any) float64 {
	switch t := v.(type) {
	case float64:
		return t
	case float32:
		return float64(t)
	case json.Number:
		f, _ := t.Float64()
		return f
	case string:
		f, _ := strconv.ParseFloat(t, 64)
		return f
	default:
		return 0
	}
}

func asUint64(v any) uint64 {
	switch t := v.(type) {
	case float64:
		return uint64(t)
	case int64:
		return uint64(t)
	case json.Number:
		n, _ := t.Int64()
		return uint64(n)
	case string:
		n, _ := strconv.ParseUint(t, 10, 64)
		return n
	default:
		return 0
	}
}

func formatUint(n uint64) string {
	if n == 0 {
		return ""
	}
	return strconv.FormatUint(n, 10)
}

// ListByDoc 查询知识库文档在向量库中的分块文本（不含向量）。
func (c *Client) ListByDoc(ctx context.Context, docID uint64, limit int) ([]ChunkRow, error) {
	if c == nil || docID == 0 {
		return nil, nil
	}
	if limit <= 0 {
		limit = 100
	}
	if limit > 200 {
		limit = 200
	}
	var resp milvusResp
	err := c.doJSON(ctx, "/v2/vectordb/entities/query", map[string]any{
		"dbName":         c.dbName,
		"collectionName": c.collection,
		"filter":         fmt.Sprintf(`scope == "%s" && doc_id == %d`, ScopeKB, docID),
		"outputFields":   []string{"id", "content", "file_name", "kb_id", "doc_id", "file_id"},
		"limit":          limit,
	}, &resp)
	if err != nil {
		return nil, err
	}
	var rows []map[string]any
	if len(resp.Data) > 0 {
		_ = json.Unmarshal(resp.Data, &rows)
	}
	out := make([]ChunkRow, 0, len(rows))
	for _, row := range rows {
		id := asString(row["id"])
		idx := parseChunkIndex(id)
		out = append(out, ChunkRow{
			ID:       id,
			Index:    idx,
			Content:  asString(row["content"]),
			FileName: asString(row["file_name"]),
			KbID:     formatUint(asUint64(row["kb_id"])),
			DocID:    formatUint(asUint64(row["doc_id"])),
			FileID:   formatUint(asUint64(row["file_id"])),
		})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Index != out[j].Index {
			return out[i].Index < out[j].Index
		}
		return out[i].ID < out[j].ID
	})
	return out, nil
}

// parseChunkIndex 从 id 后缀 _cN 解析分块序号。
func parseChunkIndex(id string) int {
	i := strings.LastIndex(id, "_c")
	if i < 0 || i+2 >= len(id) {
		return 0
	}
	n, err := strconv.Atoi(id[i+2:])
	if err != nil {
		return 0
	}
	return n
}

func asString(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case float64:
		return strconv.FormatInt(int64(t), 10)
	case json.Number:
		return t.String()
	default:
		if v == nil {
			return ""
		}
		return fmt.Sprint(v)
	}
}

// DeleteBySession 删除会话附件向量。
func (c *Client) DeleteBySession(ctx context.Context, sessionID uint64) error {
	if c == nil || sessionID == 0 {
		return nil
	}
	return c.doJSON(ctx, "/v2/vectordb/entities/delete", map[string]any{
		"dbName":         c.dbName,
		"collectionName": c.collection,
		"filter":         fmt.Sprintf(`scope == "%s" && session_id == %d`, ScopeSession, sessionID),
	}, nil)
}

// DeleteByDoc 删除知识库文档向量。
func (c *Client) DeleteByDoc(ctx context.Context, docID uint64) error {
	if c == nil || docID == 0 {
		return nil
	}
	return c.doJSON(ctx, "/v2/vectordb/entities/delete", map[string]any{
		"dbName":         c.dbName,
		"collectionName": c.collection,
		"filter":         fmt.Sprintf(`scope == "%s" && doc_id == %d`, ScopeKB, docID),
	}, nil)
}

// DeleteByKb 删除某知识库下全部向量。
func (c *Client) DeleteByKb(ctx context.Context, kbID uint64) error {
	if c == nil || kbID == 0 {
		return nil
	}
	return c.doJSON(ctx, "/v2/vectordb/entities/delete", map[string]any{
		"dbName":         c.dbName,
		"collectionName": c.collection,
		"filter":         fmt.Sprintf(`scope == "%s" && kb_id == %d`, ScopeKB, kbID),
	}, nil)
}

// DeleteByFile 按文件删除指定 scope 向量。
func (c *Client) DeleteByFile(ctx context.Context, scope string, fileID uint64) error {
	if c == nil || fileID == 0 {
		return nil
	}
	if scope == "" {
		scope = ScopeSession
	}
	return c.doJSON(ctx, "/v2/vectordb/entities/delete", map[string]any{
		"dbName":         c.dbName,
		"collectionName": c.collection,
		"filter":         fmt.Sprintf(`scope == "%s" && file_id == %d`, scope, fileID),
	}, nil)
}

// Close 无长连接需关闭。
func (c *Client) Close(ctx context.Context) {}

// TopK 返回配置的召回条数。
func (c *Client) TopK() int {
	if c == nil || c.topK <= 0 {
		return 5
	}
	return c.topK
}
