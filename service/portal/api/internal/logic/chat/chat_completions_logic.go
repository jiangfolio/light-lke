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
	"github.com/jiangbyte/light-gozero/common/rag"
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
	SessionId      string   `json:"session_id"`
	Message        string   `json:"message"`
	FileIds        []string `json:"file_ids"`
	ReuseUserMsgId string   `json:"reuse_user_msg_id"` // 重新生成：复用该用户消息，删除其后所有消息
}

type ChatCompletionsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewChatCompletionsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ChatCompletionsLogic {
	return &ChatCompletionsLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

// StreamCompletions 写 SSE：落库或复用用户消息、索引附件、检索、流式生成、落库助手回复。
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

	reuseUserMsgId := strings.TrimSpace(req.ReuseUserMsgId)
	msg := strings.TrimSpace(req.Message)
	fileIds, err := normalizeFileIDs(req.FileIds)
	if err != nil {
		writeErr(err.Error())
		return
	}
	chatSvc := l.svcCtx.ChatService

	// 普通发送：消息/附件至少一项；重新生成时正文与附件以库中用户消息为准
	if reuseUserMsgId == "" {
		if msg == "" && len(fileIds) == 0 {
			writeErr("消息与附件不能同时为空")
			return
		}
		if utf8.RuneCountInString(msg) > 8000 {
			writeErr("消息过长")
			return
		}
		if len(fileIds) > chatSvc.MaxAttachments() {
			writeErr("附件数量超出上限")
			return
		}
	}

	store, err := l.svcCtx.FileStore.Get(l.ctx)
	if err != nil {
		writeErr("存储不可用")
		return
	}
	if store.Provider() != storage.ProviderS3 {
		l.Infof("chat storage provider=%s (建议使用 s3)", store.Provider())
	}

	// 2. 准备用户轮次：新建落库，或复用已有用户消息并裁掉其后内容（重新生成）
	var sid, userMsgId uint64
	var files []bizfile.BizFile
	var skipIndex bool
	if reuseUserMsgId != "" {
		sid, userMsgId, msg, files, err = l.reuseUserTurn(uid, req.SessionId, reuseUserMsgId)
		skipIndex = true
	} else {
		files, err = l.loadAndValidateFiles(uid, fileIds)
		if err != nil {
			writeErr(codeErrMsg(err, "附件校验失败"))
			return
		}
		sid, userMsgId, err = l.persistUserTurn(uid, req.SessionId, msg, files)
	}
	if err != nil {
		l.Errorf("prepare user turn: %v", err)
		writeErr(codeErrMsg(err, "保存消息失败"))
		return
	}
	writeErrWithSession := func(m string) {
		writeEvent("error", map[string]string{
			"message":    m,
			"session_id": idconvert.FormatID(sid),
		})
	}

	// 3. 模型就绪检查（会话已存在，配置缺失时前端仍能拉到历史）
	if err := chatSvc.EnsureReady(); err != nil {
		writeErrWithSession(codeErrMsg(err, "对话服务不可用"))
		return
	}

	// 4. 事务外：索引可向量化附件（重新生成时附件已索引过，跳过）
	if !skipIndex {
		l.indexAttachments(uid, sid, userMsgId, files, store)
	}

	// 5. 检索（主库 + 本会话）+ 组装消息；识图短问跳过，避免乱引用
	var cites []rag.Citation
	var retrievedExtra string
	if l.svcCtx.ChatRAG != nil {
		if query, ok := retrieveQuery(msg, files); ok {
			var rErr error
			cites, rErr = l.svcCtx.ChatRAG.RetrieveMerged(l.ctx, sid, query)
			if rErr != nil {
				l.Errorf("milvus retrieve: %v", rErr)
				cites = nil
			} else if len(cites) > 0 {
				retrievedExtra = rag.FormatRetrievedContext(cites)
				writeEvent("sources", map[string]any{"items": cites})
			}
		}
	}
	history, err := l.svcCtx.BizChat.ListRecentMessages(l.ctx, sid, chatSvc.HistoryLimit())
	if err != nil {
		writeErrWithSession("加载历史失败")
		return
	}
	// 去掉本轮用户消息，避免与 BuildMessages 中当前轮重复
	if len(history) > 0 && history[len(history)-1].Id == userMsgId {
		history = history[:len(history)-1]
	}
	presignSec := l.svcCtx.AppConfig.GetInt(l.ctx, appcfg.KeyStorageS3PresignExpireSeconds, appcfg.DefaultStorageS3PresignExpireSec)
	msgs, err := chatSvc.BuildMessages(l.ctx, retrievedExtra, history, msg, files, store, time.Duration(presignSec)*time.Second)
	if err != nil {
		writeErrWithSession(codeErrMsg(err, "组装对话失败"))
		return
	}

	// 6. 流式生成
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
			_, _ = l.saveAssistant(uid, sid, full, cites)
		}
		if errors.Is(err, context.Canceled) || errors.Is(err, io.EOF) {
			writeErrWithSession("请求已取消")
		} else {
			l.Errorf("stream chat: %v", err)
			writeErrWithSession(codeErrMsg(err, "生成失败"))
		}
		return
	}

	// 7. 落库助手消息（含引用）
	aid, err := l.saveAssistant(uid, sid, full, cites)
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

/**
 * 重新生成：校验并复用已有用户消息，短事务删除其后消息/附件关联。
 */
func (l *ChatCompletionsLogic) reuseUserTurn(uid uint64, sessionIdStr, reuseUserMsgIdStr string) (sid, userMsgId uint64, msg string, files []bizfile.BizFile, err error) {
	// 1. 解析用户消息 ID 并校验归属、角色
	userMsgId, err = idconvert.ParseID(reuseUserMsgIdStr)
	if err != nil || userMsgId == 0 {
		return 0, 0, "", nil, errorx.New(400, "用户消息 ID 无效")
	}
	um, e := l.svcCtx.BizChat.FindMessageById(l.ctx, userMsgId)
	if e != nil {
		if e == gorm.ErrRecordNotFound {
			return 0, 0, "", nil, errorx.New(404, "用户消息不存在")
		}
		return 0, 0, "", nil, e
	}
	if um.UserId != uid || um.Role != bizchat.RoleUser {
		return 0, 0, "", nil, errorx.New(404, "用户消息不存在")
	}
	sid = um.SessionId

	// 2. 会话须与请求一致且仍属当前用户
	if strings.TrimSpace(sessionIdStr) != "" {
		reqSid, pe := idconvert.ParseID(sessionIdStr)
		if pe != nil || reqSid == 0 || reqSid != sid {
			return 0, 0, "", nil, errorx.New(400, "会话与消息不匹配")
		}
	}
	sess, e := l.svcCtx.BizChat.FindSessionById(l.ctx, sid)
	if e != nil {
		if e == gorm.ErrRecordNotFound {
			return 0, 0, "", nil, errorx.New(404, "会话不存在")
		}
		return 0, 0, "", nil, e
	}
	if sess.UserId != uid || sess.Status != bizchat.SessionStatusActive {
		return 0, 0, "", nil, errorx.New(404, "会话不存在")
	}

	// 3. 短事务：删除该用户消息之后的全部消息与附件关联，并刷新会话时间
	err = l.svcCtx.BizChat.DB().WithContext(l.ctx).Transaction(func(tx *gorm.DB) error {
		repo := bizchat.NewRepo(tx)
		if e := repo.DeleteMessagesAfter(l.ctx, sid, userMsgId); e != nil {
			return e
		}
		return repo.TouchSession(l.ctx, sid)
	})
	if err != nil {
		return 0, 0, "", nil, err
	}

	// 4. 加载原用户消息正文与附件（供检索/组装）
	msg = um.Content
	links, e := l.svcCtx.BizChat.ListMessageFilesByMessageIds(l.ctx, []uint64{userMsgId})
	if e != nil {
		return 0, 0, "", nil, e
	}
	if len(links) == 0 {
		return sid, userMsgId, msg, nil, nil
	}
	fids := make([]uint64, 0, len(links))
	for _, lk := range links {
		fids = append(fids, lk.FileId)
	}
	files, err = l.loadAndValidateFiles(uid, fids)
	if err != nil {
		return 0, 0, "", nil, err
	}
	return sid, userMsgId, msg, files, nil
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
		// 图片走多模态视觉，不入文本向量，避免【图片】占位块污染召回
		if llm.IsImageExt(ext) || !llm.IsIndexableExt(ext) {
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
		// 会话附件只写入 scope=session，不进主知识库
		err = l.svcCtx.ChatRAG.IndexChunks(l.ctx, rag.IndexMeta{
			Scope:     rag.ScopeSession,
			UserID:    uid,
			SessionID: sid,
			FileID:    f.Id,
			MessageID: msgId,
			FileName:  f.OriginalName,
		}, chunks)
		if err != nil {
			l.Errorf("index chunks file=%d: %v", f.Id, err)
			_ = l.svcCtx.BizChat.UpdateMessageFileIndex(l.ctx, lk.Id, bizchat.IndexFail, "向量入库失败", 0)
			continue
		}
		_ = l.svcCtx.BizChat.UpdateMessageFileIndex(l.ctx, lk.Id, bizchat.IndexOK, "", len(chunks))
	}
}

func (l *ChatCompletionsLogic) saveAssistant(uid, sid uint64, content string, cites []rag.Citation) (uint64, error) {
	var citePtr *string
	if len(cites) > 0 {
		b, err := json.Marshal(cites)
		if err != nil {
			return 0, err
		}
		s := string(b)
		citePtr = &s
	}
	m := &bizchat.ChatMessage{
		SessionId: sid,
		UserId:    uid,
		Role:      bizchat.RoleAssistant,
		Content:   content,
		Citations: citePtr,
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

/**
 * retrieveQuery 决定是否走向量召回：识图短问不检索；禁止用文件名冒充查询。
 */
func retrieveQuery(msg string, files []bizfile.BizFile) (string, bool) {
	// 1. 是否本轮带图（视觉优先）
	hasImage := false
	for _, f := range files {
		ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(f.OriginalName), "."))
		if llm.IsImageExt(ext) {
			hasImage = true
			break
		}
	}
	q := strings.TrimSpace(msg)
	// 2. 带图且无实质检索意图：跳过召回，避免乱挂知识库来源
	if hasImage && (q == "" || isWeakVisualQuery(q)) {
		return "", false
	}
	if q == "" {
		return "", false
	}
	return q, true
}

/**
 * isWeakVisualQuery 判断是否为「看图说话」类短问。
 */
func isWeakVisualQuery(q string) bool {
	n := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(q), " ", ""))
	n = strings.ReplaceAll(n, "　", "")
	if n == "" {
		return true
	}
	probes := []string{
		"这是什么", "这是啥", "啥东西", "什么东西", "看看", "看下", "看一下",
		"描述一下", "介绍一下这", "什么图", "这图", "图里", "图片里", "帮我看看",
		"whatisthis", "what'sthis", "whatsthis", "describe", "describeit",
	}
	for _, p := range probes {
		if n == p || (strings.HasPrefix(n, p) && utf8.RuneCountInString(n) <= 16) {
			return true
		}
	}
	return utf8.RuneCountInString(n) <= 4
}
