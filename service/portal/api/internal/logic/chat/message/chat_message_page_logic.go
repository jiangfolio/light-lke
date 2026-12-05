package message

import (
	"context"
	"encoding/json"
	"time"

	"github.com/jiangbyte/light-gozero/common/appcfg"
	"github.com/jiangbyte/light-gozero/common/authctx"
	"github.com/jiangbyte/light-gozero/common/convert"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/idconvert"
	"github.com/jiangbyte/light-gozero/common/pageutil"
	"github.com/jiangbyte/light-gozero/common/rag"
	"github.com/jiangbyte/light-gozero/common/storage"
	bizchat "github.com/jiangbyte/light-gozero/service/portal/api/internal/model/biz/chat"
	bizfile "github.com/jiangbyte/light-gozero/service/portal/api/internal/model/biz/file"
	"github.com/jiangbyte/light-gozero/service/portal/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/portal/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
)

type ChatMessagePageLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewChatMessagePageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ChatMessagePageLogic {
	return &ChatMessagePageLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// ChatMessagePage 分页拉取会话消息（含附件元数据）。
func (l *ChatMessagePageLogic) ChatMessagePage(req *types.ChatMessagePageReq) (resp *types.ChatMessagePageResp, err error) {
	// 1. 鉴权、分页与会话归属
	uid, _ := idconvert.ParseID(authctx.UserId(l.ctx))
	if uid == 0 {
		return nil, errorx.New(401, "未登录或登录已失效")
	}
	sid, err := idconvert.ParseID(req.SessionId)
	if err != nil || sid == 0 {
		return nil, errorx.New(400, "会话 ID 无效")
	}
	page, pageSize, err := pageutil.Parse(req.Page, req.PageSize)
	if err != nil {
		return nil, err
	}
	sess, err := l.svcCtx.BizChat.FindSessionById(l.ctx, sid)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errorx.New(404, "会话不存在")
		}
		return nil, errorx.New(500, "查询会话失败")
	}
	if sess.UserId != uid || sess.Status != bizchat.SessionStatusActive {
		return nil, errorx.New(404, "会话不存在")
	}

	// 2. 分页消息
	msgs, total, err := l.svcCtx.BizChat.PageMessages(l.ctx, sid, pageutil.Offset(page, pageSize), pageSize)
	if err != nil {
		l.Errorf("page chat messages: %v", err)
		return nil, errorx.New(500, "查询消息失败")
	}

	// 3. 批量挂附件
	msgIds := make([]uint64, 0, len(msgs))
	for _, m := range msgs {
		msgIds = append(msgIds, m.Id)
	}
	links, err := l.svcCtx.BizChat.ListMessageFilesByMessageIds(l.ctx, msgIds)
	if err != nil {
		l.Errorf("list message files: %v", err)
		return nil, errorx.New(500, "查询附件失败")
	}
	fileIds := make([]uint64, 0, len(links))
	linkByMsg := map[uint64][]bizchat.ChatMessageFile{}
	for _, lk := range links {
		linkByMsg[lk.MessageId] = append(linkByMsg[lk.MessageId], lk)
		fileIds = append(fileIds, lk.FileId)
	}
	files, err := l.svcCtx.BizFile.ListByIds(l.ctx, fileIds)
	if err != nil {
		return nil, errorx.New(500, "查询文件失败")
	}
	fileMap := map[uint64]bizfile.BizFile{}
	for _, f := range files {
		fileMap[f.Id] = f
	}

	store, _ := l.svcCtx.FileStore.Get(l.ctx)
	presignSec := l.svcCtx.AppConfig.GetInt(l.ctx, appcfg.KeyStorageS3PresignExpireSeconds, appcfg.DefaultStorageS3PresignExpireSec)

	items := make([]types.ChatMessageItem, 0, len(msgs))
	for _, m := range msgs {
		atts := make([]types.ChatAttachmentItem, 0)
		for _, lk := range linkByMsg[m.Id] {
			f, ok := fileMap[lk.FileId]
			if !ok {
				continue
			}
			item := types.ChatAttachmentItem{
				FileId:      idconvert.FormatID(f.Id),
				Name:        f.OriginalName,
				ContentType: f.ContentType,
				Size:        convert.Int64ToString(int64(f.SizeBytes)),
				IndexStatus: convert.Int64ToString(lk.IndexStatus),
			}
			if store != nil {
				item.Url = resolveFileURL(l.ctx, store, f.ObjectKey, time.Duration(presignSec)*time.Second)
			}
			atts = append(atts, item)
		}
		items = append(items, types.ChatMessageItem{
			Id:          idconvert.FormatID(m.Id),
			SessionId:   idconvert.FormatID(m.SessionId),
			Role:        m.Role,
			Content:     m.Content,
			CreatedAt:   convert.TimeToString(m.CreatedAt),
			Citations:   parseCitations(derefCitations(m.Citations)),
			Attachments: atts,
		})
	}
	return &types.ChatMessagePageResp{
		Items:    items,
		Page:     convert.IntToString(page),
		PageSize: convert.IntToString(pageSize),
		Total:    convert.Int64ToString(total),
	}, nil
}

func derefCitations(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func parseCitations(raw string) []types.ChatCitationItem {
	if raw == "" || raw == "null" {
		return []types.ChatCitationItem{}
	}
	var cites []rag.Citation
	if err := json.Unmarshal([]byte(raw), &cites); err != nil {
		return []types.ChatCitationItem{}
	}
	out := make([]types.ChatCitationItem, 0, len(cites))
	for _, c := range cites {
		out = append(out, types.ChatCitationItem{
			Id:        c.ID,
			Ref:       c.Ref,
			Scope:     c.Scope,
			KbId:      c.KbID,
			KbName:    c.KbName,
			DocId:     c.DocID,
			FileId:    c.FileID,
			FileName:  c.FileName,
			SessionId: c.SessionID,
			Snippet:   c.Snippet,
			Score:     c.Score,
		})
	}
	return out
}

func resolveFileURL(ctx context.Context, store storage.Store, objectKey string, expire time.Duration) string {
	if store == nil || objectKey == "" {
		return ""
	}
	if store.AccessMode() == storage.AccessPublic {
		return storage.AssemblePublicURL(store, objectKey)
	}
	if store.Capabilities().PresignGet {
		u, err := store.PresignGet(ctx, objectKey, expire)
		if err != nil {
			return ""
		}
		return u
	}
	return ""
}
