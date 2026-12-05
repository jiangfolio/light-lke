package chat

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jiangbyte/light-gozero/common/appcfg"
	"github.com/jiangbyte/light-gozero/common/authctx"
	"github.com/jiangbyte/light-gozero/common/batchutil"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/idconvert"
	"github.com/jiangbyte/light-gozero/common/storage"
	"github.com/jiangbyte/light-gozero/service/portal/api/internal/llm"
	bizchat "github.com/jiangbyte/light-gozero/service/portal/api/internal/model/biz/chat"
	bizfile "github.com/jiangbyte/light-gozero/service/portal/api/internal/model/biz/file"
	"github.com/jiangbyte/light-gozero/service/portal/api/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
)

func codeErrMsg(err error, fallback string) string {
	var ce *errorx.CodeError
	if errors.As(err, &ce) && ce != nil {
		return ce.Message
	}
	return fallback
}

// CompletionsReq SSE 对话请求体。
type CompletionsReq struct {
	SessionId string   `json:"session_id"`
	Message   string   `json:"message"`
	FileIds   []string `json:"file_ids"`
}

type ChatCompletionsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewChatCompletionsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ChatCompletionsLogic {
	return &ChatCompletionsLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

// StreamCompletions 写 SSE：落库用户消息、索引附件、检索、流式生成、落库助手回复。
func (l *ChatCompletionsLogic) StreamCompletions(w http.ResponseWriter, req *CompletionsReq) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	writeEvent := func(event string, payload any) {
		b, _ := json.Marshal(payload)
		_, _ = w.Write([]byte("event: " + event + "\n"))
		_, _ = w.Write([]byte("data: "))
		_, _ = w.Write(b)
		_, _ = w.Write([]byte("\n\n"))
		flusher.Flush()
	}
	writeErr := func(msg string) {
		writeEvent("error", map[string]string{"message": msg})
	}

	// 1. 鉴权与入参（模型可用性放到落库之后检查，保证失败也能留下会话历史）
	uid, _ := idconvert.ParseID(authctx.UserId(l.ctx))
	if uid == 0 {
		writeErr("未登录或登录已失效")
		return
	}
	if l.svcCtx.ChatService == nil {
		writeErr("对话服务未初始化")
		return
	}

	msg := strings.TrimSpace(req.Message)
	fileIds, err := normalizeFileIDs(req.FileIds)
	if err != nil {
		writeErr(err.Error())
		return
	}
	if msg == "" && len(fileIds) == 0 {
		writeErr("消息与附件不能同时为空")
		return
	}
	if utf8.RuneCountInString(msg) > 8000 {
		writeErr("消息过长")
		return
	}
	chatSvc := l.svcCtx.ChatService
	if len(fileIds) > chatSvc.MaxAttachments() {
		writeErr("附件数量超出上限")
		return
	}

	// 2. 校验文件归属与类型
	files, err := l.loadAndValidateFiles(uid, fileIds)
	if err != nil {
		writeErr(codeErrMsg(err, "附件校验失败"))
		return
	}

	store, err := l.svcCtx.FileStore.Get(l.ctx)
	if err != nil {
		writeErr("存储不可用")
		return
	}
	if store.Provider() != storage.ProviderS3 {
		l.Infof("chat storage provider=%s (建议使用 s3)", store.Provider())
	}

	// 3. 解析或创建会话 + 短事务写用户消息（先落库，侧栏才有历史）
	sid, userMsgId, err := l.persistUserTurn(uid, req.SessionId, msg, files)
	if err != nil {
		l.Errorf("persist user turn: %v", err)
		writeErr(codeErrMsg(err, "保存消息失败"))
		return
	}
	writeErrWithSession := func(m string) {
		writeEvent("error", map[string]string{
			"message":    m,
			"session_id": idconvert.FormatID(sid),
		})
	}

	// 4. 模型就绪检查（会话已存在，配置缺失时前端仍能拉到历史）
	if err := chatSvc.EnsureReady(); err != nil {
		writeErrWithSession(codeErrMsg(err, "对话服务不可用"))
		return
	}

	// 5. 事务外：索引可向量化附件
	l.indexAttachments(uid, sid, userMsgId, files, store)

	// 6. 检索 + 组装消息
	query := msg
	if query == "" && len(files) > 0 {
		query = files[0].OriginalName
	}
	var retrievedExtra string
	if l.svcCtx.ChatRAG != nil {
		docs, rErr := l.svcCtx.ChatRAG.Retrieve(l.ctx, uid, query)
		if rErr != nil {
			l.Errorf("milvus retrieve: %v", rErr)
		} else {
			retrievedExtra = llm.FormatRetrievedContext(docs)
		}
	}
	history, err := l.svcCtx.BizChat.ListRecentMessages(l.ctx, sid, chatSvc.HistoryLimit())
	if err != nil {
		writeErrWithSession("加载历史失败")
		return
	}
	// 去掉刚写入的本轮用户消息，避免重复
	if len(history) > 0 && history[len(history)-1].Id == userMsgId {
		history = history[:len(history)-1]
	}
	presignSec := l.svcCtx.AppConfig.GetInt(l.ctx, appcfg.KeyStorageS3PresignExpireSeconds, appcfg.DefaultStorageS3PresignExpireSec)
	msgs, err := chatSvc.BuildMessages(l.ctx, retrievedExtra, history, msg, files, store, time.Duration(presignSec)*time.Second)
	if err != nil {
		writeErrWithSession(codeErrMsg(err, "组装对话失败"))
		return
	}

	// 7. 流式生成
	full, err := chatSvc.Stream(l.ctx, msgs, func(delta string) error {
		select {
		case <-l.ctx.Done():
			return l.ctx.Err()
		default:
		}
		writeEvent("delta", map[string]string{"content": delta})
		return nil
	})
	if err != nil {
		if full != "" {
			_, _ = l.saveAssistant(uid, sid, full)
		}
		if errors.Is(err, context.Canceled) || errors.Is(err, io.EOF) {
			writeErrWithSession("请求已取消")
		} else {
			l.Errorf("stream chat: %v", err)
			writeErrWithSession(codeErrMsg(err, "生成失败"))
		}
		return
	}

	// 8. 落库助手消息
	aid, err := l.saveAssistant(uid, sid, full)
	if err != nil {
		l.Errorf("save assistant: %v", err)
		writeErrWithSession("保存回复失败")
		return
	}
	writeEvent("done", map[string]string{
		"session_id":  idconvert.FormatID(sid),
		"message_id":  idconvert.FormatID(aid),
		"user_msg_id": idconvert.FormatID(userMsgId),
	})
}

func (l *ChatCompletionsLogic) loadAndValidateFiles(uid uint64, fileIds []uint64) ([]bizfile.BizFile, error) {
	if len(fileIds) == 0 {
		return nil, nil
	}
	rows, err := l.svcCtx.BizFile.ListByIds(l.ctx, fileIds)
	if err != nil {
		return nil, err
	}
	byId := map[uint64]bizfile.BizFile{}
	for _, r := range rows {
		byId[r.Id] = r
	}
	allowed := l.svcCtx.ChatService.AllowedExtSet()
	maxBytes := l.svcCtx.ChatService.MaxAttachmentBytes()
	out := make([]bizfile.BizFile, 0, len(fileIds))
	for _, id := range fileIds {
		f, ok := byId[id]
		if !ok {
			return nil, errorx.New(404, "附件不存在")
		}
		if f.CreatedBy != uid {
			return nil, errorx.New(403, "无权使用该附件")
		}
		ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(f.OriginalName), "."))
		if _, ok := allowed[ext]; !ok {
			return nil, errorx.New(400, "不支持的附件类型："+ext)
		}
		if int64(f.SizeBytes) > maxBytes {
			return nil, errorx.New(400, "附件过大")
		}
		if llm.IsImageExt(ext) && !l.svcCtx.ChatService.VisionEnabled() {
			return nil, errorx.New(400, "当前未开启视觉能力，请勿上传图片")
		}
		out = append(out, f)
	}
	return out, nil
}

func (l *ChatCompletionsLogic) persistUserTurn(uid uint64, sessionIdStr, msg string, files []bizfile.BizFile) (sid, userMsgId uint64, err error) {
	// 1. 解析或创建会话
	if strings.TrimSpace(sessionIdStr) != "" {
		sid, err = idconvert.ParseID(sessionIdStr)
		if err != nil || sid == 0 {
			return 0, 0, errorx.New(400, "会话 ID 无效")
		}
		sess, e := l.svcCtx.BizChat.FindSessionById(l.ctx, sid)
		if e != nil {
			if e == gorm.ErrRecordNotFound {
				return 0, 0, errorx.New(404, "会话不存在")
			}
			return 0, 0, e
		}
		if sess.UserId != uid || sess.Status != bizchat.SessionStatusActive {
			return 0, 0, errorx.New(404, "会话不存在")
		}
	} else {
		row := &bizchat.ChatSession{UserId: uid, Status: bizchat.SessionStatusActive}
		if e := l.svcCtx.BizChat.CreateSession(l.ctx, row); e != nil {
			return 0, 0, e
		}
		sid = row.Id
	}

	titleSeed := msg
	if titleSeed == "" && len(files) > 0 {
		titleSeed = files[0].OriginalName
	}

	// 2. 短事务：消息 + 附件关联 + 标题
	err = l.svcCtx.BizChat.DB().WithContext(l.ctx).Transaction(func(tx *gorm.DB) error {
		repo := bizchat.NewRepo(tx)
		m := &bizchat.ChatMessage{
			SessionId: sid,
			UserId:    uid,
			Role:      bizchat.RoleUser,
			Content:   msg,
		}
		if e := repo.CreateMessage(l.ctx, m); e != nil {
			return e
		}
		userMsgId = m.Id
		if len(files) > 0 {
			links := make([]bizchat.ChatMessageFile, 0, len(files))
			for i, f := range files {
				links = append(links, bizchat.ChatMessageFile{
					MessageId:   m.Id,
					SessionId:   sid,
					FileId:      f.Id,
					Sort:        i,
					IndexStatus: bizchat.IndexPending,
				})
			}
			if e := repo.CreateMessageFiles(l.ctx, links); e != nil {
				return e
			}
		}
		sess, e := repo.FindSessionById(l.ctx, sid)
		if e != nil {
			return e
		}
		if sess.Title == "" {
			_ = repo.UpdateSessionTitle(l.ctx, sid, uid, TruncateTitle(titleSeed, 40))
		} else {
			_ = repo.TouchSession(l.ctx, sid)
		}
		return nil
	})
	if err != nil {
		return 0, 0, err
	}
	for _, f := range files {
		_ = l.svcCtx.BizFile.UpdateBizId(l.ctx, f.Id, sid)
	}
	return sid, userMsgId, nil
}

func (l *ChatCompletionsLogic) indexAttachments(uid, sid, msgId uint64, files []bizfile.BizFile, store storage.Store) {
	if len(files) == 0 || l.svcCtx.ChatRAG == nil {
		return
	}
	links, err := l.svcCtx.BizChat.ListMessageFilesByMessageIds(l.ctx, []uint64{msgId})
	if err != nil {
		l.Errorf("list links for index: %v", err)
		return
	}
	linkByFile := map[uint64]bizchat.ChatMessageFile{}
	for _, lk := range links {
		linkByFile[lk.FileId] = lk
	}
	for _, f := range files {
		lk, ok := linkByFile[f.Id]
		if !ok {
			continue
		}
		ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(f.OriginalName), "."))
		if !llm.IsIndexableExt(ext) {
			_ = l.svcCtx.BizChat.UpdateMessageFileIndex(l.ctx, lk.Id, bizchat.IndexOK, "", 0)
			continue
		}
		rc, _, err := store.Open(l.ctx, f.ObjectKey)
		if err != nil {
			_ = l.svcCtx.BizChat.UpdateMessageFileIndex(l.ctx, lk.Id, bizchat.IndexFail, "读取对象失败", 0)
			continue
		}
		text, err := llm.ExtractText(f.OriginalName, f.ContentType, rc, 0)
		_ = rc.Close()
		if err != nil {
			_ = l.svcCtx.BizChat.UpdateMessageFileIndex(l.ctx, lk.Id, bizchat.IndexFail, TruncateTitle(err.Error(), 200), 0)
			continue
		}
		chunks := llm.ChunkText(text)
		if err := l.svcCtx.ChatRAG.IndexChunks(l.ctx, uid, sid, f.Id, msgId, f.OriginalName, chunks); err != nil {
			l.Errorf("index chunks file=%d: %v", f.Id, err)
			_ = l.svcCtx.BizChat.UpdateMessageFileIndex(l.ctx, lk.Id, bizchat.IndexFail, "向量入库失败", 0)
			continue
		}
		_ = l.svcCtx.BizChat.UpdateMessageFileIndex(l.ctx, lk.Id, bizchat.IndexOK, "", len(chunks))
	}
}

func (l *ChatCompletionsLogic) saveAssistant(uid, sid uint64, content string) (uint64, error) {
	m := &bizchat.ChatMessage{
		SessionId: sid,
		UserId:    uid,
		Role:      bizchat.RoleAssistant,
		Content:   content,
	}
	if err := l.svcCtx.BizChat.CreateMessage(l.ctx, m); err != nil {
		return 0, err
	}
	_ = l.svcCtx.BizChat.TouchSession(l.ctx, sid)
	return m.Id, nil
}

func normalizeFileIDs(raw []string) ([]uint64, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	capped, err := batchutil.CapRequestIDs(raw)
	if err != nil {
		return nil, err
	}
	ids, err := idconvert.ParseIDs(capped)
	if err != nil {
		return nil, errorx.New(400, "附件 ID 无效")
	}
	// 去重保序
	seen := map[uint64]struct{}{}
	out := make([]uint64, 0, len(ids))
	for _, id := range ids {
		if id == 0 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out, nil
}

// TruncateTitle 从文本生成会话标题。
func TruncateTitle(s string, maxRunes int) string {
	s = trimSpaceRunes(s)
	if s == "" {
		return "新对话"
	}
	if maxRunes <= 0 {
		maxRunes = 40
	}
	if utf8.RuneCountInString(s) <= maxRunes {
		return s
	}
	runes := []rune(s)
	return string(runes[:maxRunes]) + "…"
}

func trimSpaceRunes(s string) string {
	start, end := 0, len(s)
	for start < end {
		r, size := utf8.DecodeRuneInString(s[start:])
		if r != ' ' && r != '\t' && r != '\n' && r != '\r' {
			break
		}
		start += size
	}
	for end > start {
		r, size := utf8.DecodeLastRuneInString(s[:end])
		if r != ' ' && r != '\t' && r != '\n' && r != '\r' {
			break
		}
		end -= size
	}
	return s[start:end]
}
