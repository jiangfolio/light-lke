package llm

import (
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"time"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
	"github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/storage"
	"github.com/jiangbyte/light-gozero/service/portal/api/internal/config"
	bizchat "github.com/jiangbyte/light-gozero/service/portal/api/internal/model/biz/chat"
	bizfile "github.com/jiangbyte/light-gozero/service/portal/api/internal/model/biz/file"
)

// 内嵌进多模态请求的图片上限（base64 前）；过大易触发网关/模型限制。
const maxVisionInlineBytes = 5 << 20

// ChatService 封装 ChatModel + Prompt。
type ChatService struct {
	model  model.ToolCallingChatModel
	prompt *PromptStore
	cfg    config.Config
}

// NewChatService 创建 OpenAI 兼容 ChatModel；APIKey 为空时返回可用但 Stream 会报错的壳或直接错误。
func NewChatService(ctx context.Context, c config.Config, prompt *PromptStore) (*ChatService, error) {
	apiKey := strings.TrimSpace(c.LLM.APIKey)
	baseURL := strings.TrimSpace(c.LLM.BaseURL)
	modelName := strings.TrimSpace(c.LLM.Model)
	if modelName == "" {
		modelName = "deepseek-chat"
	}
	svc := &ChatService{prompt: prompt, cfg: c}
	if apiKey == "" {
		// 允许进程启动；真正对话时再报错
		return svc, nil
	}
	timeout := time.Duration(c.LLM.TimeoutSeconds) * time.Second
	if timeout <= 0 {
		timeout = 120 * time.Second
	}
	cm, err := openai.NewChatModel(ctx, &openai.ChatModelConfig{
		APIKey:  apiKey,
		BaseURL: baseURL,
		Model:   modelName,
		Timeout: timeout,
	})
	if err != nil {
		return nil, err
	}
	svc.model = cm
	return svc, nil
}

// EnsureReady 对话前检查模型与提示词。
func (s *ChatService) EnsureReady() error {
	if s == nil || s.model == nil {
		return errorx.New(500, "对话模型未配置（请设置 PORTAL_LLM_API_KEY）")
	}
	if s.prompt == nil {
		return errorx.New(500, "提示词未初始化")
	}
	return nil
}

// AllowedExtSet 解析附件扩展名白名单。
func (s *ChatService) AllowedExtSet() map[string]struct{} {
	raw := s.cfg.LLM.AllowedAttachmentExts
	if strings.TrimSpace(raw) == "" {
		raw = "jpg,jpeg,png,gif,webp,txt,md,pdf"
	}
	out := map[string]struct{}{}
	for _, p := range strings.Split(raw, ",") {
		p = strings.ToLower(strings.TrimSpace(p))
		if p != "" {
			out[p] = struct{}{}
		}
	}
	return out
}

// VisionEnabled 是否允许图片进模型。
func (s *ChatService) VisionEnabled() bool { return s.cfg.LLM.VisionEnabled }

// MaxAttachments 单次附件上限。
func (s *ChatService) MaxAttachments() int {
	n := s.cfg.LLM.MaxAttachments
	if n <= 0 {
		return 6
	}
	return n
}

// MaxAttachmentBytes 单文件大小上限。
func (s *ChatService) MaxAttachmentBytes() int64 {
	n := s.cfg.LLM.MaxAttachmentBytes
	if n <= 0 {
		return 10 << 20
	}
	return n
}

// HistoryLimit 上下文消息条数。
func (s *ChatService) HistoryLimit() int {
	n := s.cfg.LLM.HistoryLimit
	if n <= 0 {
		return 20
	}
	return n
}

// BuildMessages 组装 system + 检索 + 历史 + 本轮多模态用户消息。
func (s *ChatService) BuildMessages(
	ctx context.Context,
	systemExtra string,
	history []bizchat.ChatMessage,
	userText string,
	files []bizfile.BizFile,
	store storage.Store,
	presignTTL time.Duration,
) ([]*schema.Message, error) {
	sys, err := s.prompt.Get()
	if err != nil {
		return nil, err
	}
	if systemExtra != "" {
		sys = sys + "\n\n" + systemExtra
	}
	msgs := []*schema.Message{schema.SystemMessage(sys)}
	for _, h := range history {
		switch h.Role {
		case bizchat.RoleUser:
			msgs = append(msgs, schema.UserMessage(h.Content))
		case bizchat.RoleAssistant:
			msgs = append(msgs, schema.AssistantMessage(h.Content, nil))
		}
	}
	userMsg, err := buildUserMessage(ctx, userText, files, store, s.VisionEnabled(), presignTTL)
	if err != nil {
		return nil, err
	}
	msgs = append(msgs, userMsg)
	return msgs, nil
}

func buildUserMessage(
	ctx context.Context,
	userText string,
	files []bizfile.BizFile,
	store storage.Store,
	vision bool,
	presignTTL time.Duration,
) (*schema.Message, error) {
	text := strings.TrimSpace(userText)
	var parts []schema.ChatMessagePart
	if text != "" {
		parts = append(parts, schema.ChatMessagePart{Type: schema.ChatMessagePartTypeText, Text: text})
	}
	for _, f := range files {
		ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(f.OriginalName), "."))
		if IsImageExt(ext) {
			if !vision {
				return nil, errorx.New(400, "当前模型未开启视觉能力，请勿上传图片或开启 VisionEnabled")
			}
			// 1. 优先 data URL：本地 MinIO/内网预签名对云端 VL 不可达
			url, err := resolveVisionImageURL(ctx, store, f, presignTTL)
			if err != nil {
				return nil, err
			}
			parts = append(parts, schema.ChatMessagePart{
				Type: schema.ChatMessagePartTypeImageURL,
				ImageURL: &schema.ChatMessageImageURL{
					URL: url,
				},
			})
			continue
		}
		if IsIndexableExt(ext) {
			note := "用户上传了文件：" + f.OriginalName
			parts = append(parts, schema.ChatMessagePart{Type: schema.ChatMessagePartTypeText, Text: note})
		}
	}
	if len(parts) == 0 {
		return nil, errorx.New(400, "消息与附件不能同时为空")
	}
	if len(parts) == 1 && parts[0].Type == schema.ChatMessagePartTypeText {
		return schema.UserMessage(parts[0].Text), nil
	}
	return &schema.Message{Role: schema.User, MultiContent: parts}, nil
}

/**
 * 解析多模态图片地址：内嵌 base64，失败再回落预签名/公网 URL。
 */
func resolveVisionImageURL(ctx context.Context, store storage.Store, f bizfile.BizFile, presignTTL time.Duration) (string, error) {
	// 1. 从对象存储读入并编成 data URL（云端模型可直接消费）
	if store != nil {
		if dataURL, err := imageDataURL(ctx, store, f); err == nil && dataURL != "" {
			return dataURL, nil
		}
	}
	// 2. 回落：私有桶预签名或公网直链（需模型侧能访问该 URL）
	if store != nil && store.Capabilities().PresignGet {
		u, err := store.PresignGet(ctx, f.ObjectKey, presignTTL)
		if err != nil {
			return "", errorx.New(500, "生成图片访问地址失败")
		}
		if u != "" {
			return u, nil
		}
	}
	if store != nil && store.AccessMode() == storage.AccessPublic {
		u := storage.AssemblePublicURL(store, f.ObjectKey)
		if u != "" {
			return u, nil
		}
	}
	return "", errorx.New(500, "无法获取图片内容，请检查对象存储")
}

/**
 * 将图片读成 data:<mime>;base64,...，供 OpenAI 兼容多模态接口使用。
 */
func imageDataURL(ctx context.Context, store storage.Store, f bizfile.BizFile) (string, error) {
	// 1. 打开对象并限制读入体积
	rc, _, err := store.Open(ctx, f.ObjectKey)
	if err != nil {
		return "", err
	}
	defer rc.Close()
	limit := int64(maxVisionInlineBytes)
	if f.SizeBytes > 0 && int64(f.SizeBytes) < limit {
		limit = int64(f.SizeBytes) + 1
	}
	data, err := io.ReadAll(io.LimitReader(rc, limit+1))
	if err != nil {
		return "", err
	}
	if int64(len(data)) > int64(maxVisionInlineBytes) {
		return "", errorx.New(400, "图片过大，无法送入视觉模型（请压缩至 5MB 以内）")
	}
	// 2. 推断 MIME，组装 data URL
	mime := strings.ToLower(strings.TrimSpace(strings.Split(f.ContentType, ";")[0]))
	if mime == "" || mime == "application/octet-stream" {
		ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(f.OriginalName), "."))
		mime = storage.ContentTypeFromImageExt(ext)
	}
	if !strings.HasPrefix(mime, "image/") {
		mime = "image/jpeg"
	}
	return fmt.Sprintf("data:%s;base64,%s", mime, base64.StdEncoding.EncodeToString(data)), nil
}

func truncateErrDetail(err error, max int) string {
	if err == nil {
		return ""
	}
	return TruncateRunes(err.Error(), max)
}

// Stream 调用模型流式输出，逐块回调；返回完整文本。
func (s *ChatService) Stream(ctx context.Context, msgs []*schema.Message, onDelta func(string) error) (string, error) {
	if err := s.EnsureReady(); err != nil {
		return "", err
	}
	sr, err := s.model.Stream(ctx, msgs)
	if err != nil {
		return "", errorx.New(502, "模型请求失败: "+truncateErrDetail(err, 200))
	}
	defer sr.Close()

	var b strings.Builder
	for {
		chunk, err := sr.Recv()
		if err != nil {
			if err == io.EOF {
				break
			}
			return b.String(), errorx.New(502, "模型流式读取失败: "+truncateErrDetail(err, 200))
		}
		if chunk == nil {
			continue
		}
		if chunk.Content != "" {
			b.WriteString(chunk.Content)
			if onDelta != nil {
				if e := onDelta(chunk.Content); e != nil {
					return b.String(), e
				}
			}
		}
	}
	return b.String(), nil
}
